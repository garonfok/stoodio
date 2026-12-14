package main

import (
	"api/internal/modules/students"
	"api/internal/platform/database"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func main() {
}

func run() error {
	k := koanf.NewWithConf(koanf.Conf{Delim: "."})

	log.Println()
	if err := k.Load(file.Provider("../../.env"), dotenv.Parser()); err != nil {
		return fmt.Errorf("error loading config: %v", err)
	}

	dbCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	databaseUrl := fmt.Sprintf("postgres://%s:%s@%s:5432/%s",
		k.String("POSTGRES_USER"),
		k.String("POSTGRES_PASSWORD"),
		k.String("POSTGRES_DB"),
		k.String("POSTGRES_HOSTNAME"),
	)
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
	//mountScheduleModule(mux, conn)

	return serve(mux, ":8080")
}

func mountStudentModule(mux *http.ServeMux, pool *pgxpool.Pool) {
	uowManager := database.NewUoWManager(pool)
	repository := students.NewRepository(pool)
	service := students.NewService(repository, uowManager)
	handler := students.NewHandler(service)

	handler.RegisterRoutes(mux)
}

//func mountPaymentModule(mux *http.ServeMux, conn *pgx.Conn) {
//	repository := paymentRepository.New(conn)
//	service := payments.NewService(repository)
//	handler := payments.NewHandler(service)
//
//	handler.RegisterRoutes(mux)
//}
//
//func mountScheduleModule(mux *http.ServeMux, conn *pgx.Conn) {
//	repository := scheduleRepository.New(conn)
//	service := schedules.NewService(repository)
//	handler := schedules.NewHandler(service)
//
//	handler.RegisterRoutes(mux)
//}

func serve(handler http.Handler, addr string) error {
	srv := &http.Server{
		Addr:         ":8080",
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
