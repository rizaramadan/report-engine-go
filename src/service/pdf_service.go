package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"go.opentelemetry.io/otel/trace"
)

type PDFService struct {
	chromeURL string
	tracer    trace.Tracer
}

func NewPDFService(chromeURL string, tracer trace.Tracer) *PDFService {
	return &PDFService{
		chromeURL: chromeURL,
		tracer:    tracer,
	}
}

// GeneratePDF generates a PDF from a given URL
func (ps *PDFService) GeneratePDF(ctx context.Context, url string, name string) ([]byte, error) {
	ctx, span := ps.tracer.Start(ctx, "GeneratePDF")
	defer span.End()

	traceID := span.SpanContext().TraceID().String()
	slog.InfoContext(ctx, "Starting PDF generation", slog.String("trace_id", traceID), slog.String("url", url), slog.String("name", name))

	// Create remote allocator
	allocCtx, allocCancel := chromedp.NewRemoteAllocator(context.Background(), ps.chromeURL)
	defer allocCancel()

	// Create context for the browser instance
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	slog.InfoContext(ctx, "Created incognito browser context", slog.String("trace_id", traceID))

	// Navigate to URL and wait for page to load
	var buf []byte
	err := chromedp.Run(browserCtx,
		// Navigate to URL
		chromedp.Navigate(url),
		// Wait for page to load and network to be idle
		chromedp.WaitReady("body"),
		chromedp.Sleep(500*time.Millisecond), // Additional wait for network idle
		// Print to PDF
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			buf, _, err = page.PrintToPDF().WithPrintBackground(true).Do(ctx)
			return err
		}),
	)

	if err != nil {
		slog.ErrorContext(ctx, "PDF generation failed", slog.String("trace_id", traceID), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	slog.InfoContext(ctx, "PDF generated successfully", slog.String("trace_id", traceID), slog.Int("size_bytes", len(buf)))

	return buf, nil
}

// PrintToPDF is a custom action that prints the current page to PDF with specific options
func PrintToPDF(ctx context.Context, options map[string]interface{}) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		_, _, err := page.PrintToPDF().WithPrintBackground(true).Do(ctx)
		return err
	})
}
