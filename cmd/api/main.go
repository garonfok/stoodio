package main

import (
	"api/internal/modules/payments"
	"api/internal/modules/schedules"
	"api/internal/modules/settings"
	"api/internal/modules/students"
	"api/internal/platform/database"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	k := koanf.New(".")

	path := ".env"

	if err := k.Load(file.Provider(path), dotenv.Parser()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("error loading %s: %w", path, err)
	}

	if err := k.Load(env.Provider("", ".", func(s string) string { return s }), nil); err != nil {
		return fmt.Errorf("error loading env: %w", err)
	}

	dbCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	databaseUrl := k.String("DATABASE_URL")
	pool, err := pgxpool.New(dbCtx, databaseUrl)
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(dbCtx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	uow := database.NewUoWManager(pool)
	studentService := students.NewService(students.NewRepository(pool), uow)
	paymentService := payments.NewService(payments.NewRepository(pool), uow, studentService, time.Now)
	scheduleService := schedules.NewService(schedules.NewRepository(pool), uow, studentService, paymentService, time.Now)
	settingsService := settings.NewService(settings.NewRepository(pool), uow)
	studentService.OnLeave(scheduleService.CancelLessonsOnLeave)

	// Wait for a running job before the deferred pool.Close above
	jobsCtx, stopJobs := context.WithCancel(context.Background())
	var jobs sync.WaitGroup
	jobs.Go(func() {
		runEvery(jobsCtx, time.Minute, func(ctx context.Context) {
			completePastLessons(ctx, scheduleService)
		})
	})
	defer jobs.Wait()
	defer stopJobs()

	mux := http.NewServeMux()
	students.NewHandler(studentService).RegisterRoutes(mux)
	payments.NewHandler(paymentService).RegisterRoutes(mux)
	schedules.NewHandler(scheduleService).RegisterRoutes(mux)
	settings.NewHandler(settingsService).RegisterRoutes(mux)

	return serve(mux, ":8080")
}

func serve(handler http.Handler, addr string) error {
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Println("Starting server on port 8080...")
		serverErrors <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server stopped: %w", err)
	case <-quit:
		log.Println("Shutdown signal received, gracefully shutting down server...")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server forced to shutdown ungracefully: %w", err)
	}

	log.Println("Server exited properly")
	return nil
}
