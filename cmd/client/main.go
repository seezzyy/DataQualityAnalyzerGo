package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	analyzerv1 "data-quality-analyzer-go/proto/analyzer/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(
		"127.0.0.1:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := analyzerv1.NewAnalyzerServiceClient(conn)

	data, err := os.ReadFile("testdata/sample.csv")
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	response, err := client.Analyze(
		ctx,
		&analyzerv1.AnalyzeRequest{
			CsvData: data,
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Analysis result:")
	fmt.Println("Rows:", response.GetRows())
	fmt.Println("Columns:", response.GetColumns())
	fmt.Println("Missing:", response.GetMissing())
	fmt.Println("Duplicates:", response.GetDuplicates())
	fmt.Println("Outliers:", response.GetOutliers())
}
