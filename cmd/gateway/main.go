package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"data-quality-analyzer-go/internal/repository/postgres"
	transport "data-quality-analyzer-go/internal/transport/http"
	analyzerv1 "data-quality-analyzer-go/proto/analyzer/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	pool, err := postgres.NewPool(ctx, dsn)
	cancel()

	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	log.Println("Connected to PostgreSQL")

	repository := postgres.NewReportRepository(pool)

	analyzerAddr := os.Getenv("ANALYZER_ADDR")
	if analyzerAddr == "" {
		analyzerAddr = "127.0.0.1:50051"
	}

	conn, err := grpc.NewClient(
		analyzerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	client := analyzerv1.NewAnalyzerServiceClient(conn)

	handler := transport.NewHandler(client, repository)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", transport.HealthHandler)

	mux.HandleFunc("POST /api/v1/analyze", handler.AnalyzeHandler)

	mux.HandleFunc("GET /api/v1/reports", handler.ListReportsHandler)

	mux.HandleFunc("GET /api/v1/reports/{id}", handler.GetReportHandler)

	mux.HandleFunc("DELETE /api/v1/reports/{id}", handler.DeleteReportHandler)

	log.Println("HTTP gateway started on port 8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
