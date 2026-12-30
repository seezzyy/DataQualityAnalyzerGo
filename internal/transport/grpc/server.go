package grpc

import (
	"bytes"
	"context"

	"data-quality-analyzer-go/internal/analyzer"
	analyzerv1 "data-quality-analyzer-go/proto/analyzer/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	analyzerv1.UnimplementedAnalyzerServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Analyze(
	ctx context.Context,
	req *analyzerv1.AnalyzeRequest,
) (*analyzerv1.AnalyzeResponse, error) {

	if len(req.GetCsvData()) == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"CSV data is empty",
		)
	}

	reader := bytes.NewReader(req.GetCsvData())

	records, err := analyzer.ReadCSV(reader)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid CSV data",
		)
	}

	result := analyzer.Analyze(records)

	response := &analyzerv1.AnalyzeResponse{
		Rows:       int64(result.Rows),
		Columns:    int64(result.Columns),
		Duplicates: int64(result.Duplicates),
		Missing:    convertMap(result.Missing),
		Outliers:   convertMap(result.Outliers),
	}

	return response, nil
}

func convertMap(values map[string]int) map[string]int64 {
	result := make(map[string]int64, len(values))

	for key, value := range values {
		result[key] = int64(value)
	}

	return result
}
