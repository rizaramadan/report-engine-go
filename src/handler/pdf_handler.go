package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"report-engine-go/src/model"
	"report-engine-go/src/service"

	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel/trace"
)

type PDFHandler struct {
	pdfService *service.PDFService
	s3Service  *service.S3Service
	tracer     trace.Tracer
}

func NewPDFHandler(pdfService *service.PDFService, s3Service *service.S3Service, tracer trace.Tracer) *PDFHandler {
	return &PDFHandler{
		pdfService: pdfService,
		s3Service:  s3Service,
		tracer:     tracer,
	}
}

// GeneratePDFFromURLV4 handles PDF generation from URL
func (h *PDFHandler) GeneratePDFFromURLV4(c echo.Context) error {
	ctx, span := h.tracer.Start(c.Request().Context(), "GeneratePDFFromURLV4")
	defer span.End()

	traceID := span.SpanContext().TraceID().String()

	// Parse request
	req := new(model.GeneratePDFRequest)
	if err := c.Bind(req); err != nil {
		slog.ErrorContext(ctx, "Invalid request", slog.String("trace_id", traceID), slog.String("error", err.Error()))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	// Set defaults
	if req.ResponseType == "" {
		req.ResponseType = "link"
	}

	slog.InfoContext(ctx, "Processing PDF request", slog.String("trace_id", traceID), slog.String("name", req.Name), slog.String("response_type", req.ResponseType))

	// Generate PDF
	pdfBuffer, err := h.pdfService.GeneratePDF(ctx, req.URL, req.Name)
	if err != nil {
		slog.ErrorContext(ctx, "PDF generation failed", slog.String("trace_id", traceID), slog.String("error", err.Error()))
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	// Handle response types
	if req.ResponseType == "link" {
		// Upload to S3
		filename := req.Name + ".pdf"
		location, err := h.s3Service.Upload(ctx, pdfBuffer, filename)
		if err != nil {
			slog.ErrorContext(ctx, "S3 upload failed", slog.String("trace_id", traceID), slog.String("error", err.Error()))
			return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
		}

		// Handle presigned URL if requested
		if req.PresignedURL {
			presignedURL, err := h.s3Service.GetPresignedURL(ctx, filename)
			if err != nil {
				slog.ErrorContext(ctx, "Presigned URL generation failed", slog.String("trace_id", traceID), slog.String("error", err.Error()))
				return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
			}
			location = presignedURL
		}

		response := model.GeneratePDFResponse{
			Payload: map[string]interface{}{
				"location": location,
			},
			Timestamp: time.Now().UnixMilli(),
		}
		return c.JSON(http.StatusOK, response)
	} else if req.ResponseType == "file" {
		// Return PDF as file download
		c.Response().Header().Set("Content-Type", "application/pdf")
		c.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.pdf", req.Name))
		c.Response().Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBuffer)))
		c.Response().Header().Set("X-Trace-ID", traceID)

		return c.Blob(http.StatusOK, "application/pdf", pdfBuffer)
	}

	return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid responseType"})
}

// Health returns the health status of the service
func (h *PDFHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
