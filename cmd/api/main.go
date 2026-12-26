package main

import (
	"api/internal/modules/schedules"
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
		return fmt.Errorf("failed to open database connection: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(dbCtx); err != nil {
		return fmt.Errorf("failed to ping database: %v", err)
	}

	mux := http.NewServeMux()

	mountStudentModule(mux, pool)
	//mountPaymentModule(mux, conn)
	studentService := mountStudentModule(mux, pool)
	mountScheduleModule(mux, pool, studentService)

	return serve(mux, ":8080")
}

//	func mountPaymentModule(mux *http.ServeMux, conn *pgx.Conn) {
//		repository := paymentRepository.New(conn)
//		service := payments.NewService(repository)
//		handler := payments.NewHandler(service)
//
//		handler.RegisterRoutes(mux)
//	}
func mountStudentModule(mux *http.ServeMux, pool *pgxpool.Pool) students.Service {
	uowManager := database.NewUoWManager(pool)
	repository := students.NewRepository(pool)
	service := students.NewService(repository, uowManager)
	handler := students.NewHandler(service)

	handler.RegisterRoutes(mux)
	return service
}

func mountScheduleModule(mux *http.ServeMux, pool *pgxpool.Pool, studentService students.Service) {
	uowManager := database.NewUoWManager(pool)
	repository := schedules.NewRepository(pool)
	service := schedules.NewService(repository, uowManager, studentService)
	handler := schedules.NewHandler(service)

	handler.RegisterRoutes(mux)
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

	<-quit
	log.Println("Shutdown signal received, gracefully shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server forced to shutdown ungracefully: %v", err)
	}

	log.Println("Server exited properly")
	return nil
}
