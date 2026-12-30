package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"data-quality-analyzer-go/internal/model"
	analyzerv1 "data-quality-analyzer-go/proto/analyzer/v1"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ReportRepository interface {
	Save(ctx context.Context, report *model.Report) error
	GetByID(ctx context.Context, id string) (*model.Report, error)
	List(ctx context.Context, limit, offset int) ([]model.Report, error)
	Delete(ctx context.Context, id string) (bool, error)
}

type Handler struct {
	client     analyzerv1.AnalyzerServiceClient
	repository ReportRepository
}

func NewHandler(
	client analyzerv1.AnalyzerServiceClient,
	repository ReportRepository,
) *Handler {
	return &Handler{
		client:     client,
		repository: repository,
	}
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (h *Handler) AnalyzeHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 3<<20)

	file, header, err := r.FormFile("file")

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			http.Error(w, "File is too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Invalid file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	response, err := h.client.Analyze(
		ctx,
		&analyzerv1.AnalyzeRequest{
			CsvData: data,
		},
	)

	if err != nil {
		log.Printf("gRPC error: %v", err)

		switch status.Code(err) {
		case codes.InvalidArgument:
			http.Error(w, "Invalid CSV data", http.StatusBadRequest)

		case codes.DeadlineExceeded:
			http.Error(w, "Analysis timeout", http.StatusGatewayTimeout)

		case codes.Unavailable:
			http.Error(w, "Analyzer unavailable", http.StatusServiceUnavailable)

		default:
			http.Error(w, "Analysis failed", http.StatusInternalServerError)
		}
		return
	}

	report := &model.Report{
		Filename:   header.Filename,
		Rows:       response.GetRows(),
		Columns:    response.GetColumns(),
		Missing:    response.GetMissing(),
		Duplicates: response.GetDuplicates(),
		Outliers:   response.GetOutliers(),
	}

	if report.Missing == nil {
		report.Missing = make(map[string]int64)
	}

	if report.Outliers == nil {
		report.Outliers = make(map[string]int64)
	}

	dbCtx, dbCancel := context.WithTimeout(
		r.Context(),
		3*time.Second,
	)
	defer dbCancel()

	if err := h.repository.Save(dbCtx, report); err != nil {
		log.Printf("Failed to save report: %v", err)

		http.Error(
			w,
			"Failed to save report",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(report); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
func (h *Handler) GetReportHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "Invalid report ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	report, err := h.repository.GetByID(ctx, id)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Report not found", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("Failed to get report: %v", err)
		http.Error(w, "Failed to get report", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, report)
}

func (h *Handler) ListReportsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	limit := 20
	offset := 0

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)

		if err != nil || parsed < 1 || parsed > 100 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}

		limit = parsed
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)

		if err != nil || parsed < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}

		offset = parsed
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	reports, err := h.repository.List(ctx, limit, offset)
	if err != nil {
		log.Printf("Failed to list reports: %v", err)
		http.Error(w, "Failed to list reports", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, reports)
}

func (h *Handler) DeleteReportHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "Invalid report ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	deleted, err := h.repository.Delete(ctx, id)
	if err != nil {
		log.Printf("Failed to delete report: %v", err)
		http.Error(w, "Failed to delete report", http.StatusInternalServerError)
		return
	}

	if !deleted {
		http.Error(w, "Report not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
