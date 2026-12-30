package main

import (
	"log"
	"net"

	transport "data-quality-analyzer-go/internal/transport/grpc"
	analyzerv1 "data-quality-analyzer-go/proto/analyzer/v1"

	"google.golang.org/grpc"
)

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	analyzerv1.RegisterAnalyzerServiceServer(
		grpcServer,
		transport.NewServer(),
	)

	log.Println("gRPC server started on port 50051")

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
