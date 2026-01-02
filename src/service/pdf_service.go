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

	// Set a longer timeout for the entire operation (4 minutes like the JS version)
	timeoutCtx, timeoutCancel := context.WithTimeout(browserCtx, 240*time.Second)
	defer timeoutCancel()

	// Navigate to URL and wait for page to load
	var buf []byte
	err := chromedp.Run(timeoutCtx,
		// Set viewport to control rendering width (narrower viewport = more text wrapping = more pages)
		chromedp.EmulateViewport(600, 1200),
		// Navigate to URL
		chromedp.Navigate(url),
		// Wait for page to load completely
		chromedp.WaitReady("body", chromedp.ByQuery),
		// Wait for network idle (like puppeteer's networkidle0)
		chromedp.ActionFunc(func(ctx context.Context) error {
			slog.InfoContext(ctx, "Waiting for network idle", slog.String("trace_id", traceID))
			// Wait a bit for network requests to settle
			time.Sleep(2 * time.Second)
			return nil
		}),
		// Wait for document ready state to be complete
		chromedp.ActionFunc(func(ctx context.Context) error {
			var readyState string
			for i := 0; i < 50; i++ { // max 5 seconds
				if err := chromedp.Evaluate(`document.readyState`, &readyState).Do(ctx); err == nil {
					if readyState == "complete" {
						slog.InfoContext(ctx, "Document ready state complete", slog.String("trace_id", traceID))
						break
					}
				}
				time.Sleep(100 * time.Millisecond)
			}
			return nil
		}),
		// Wait for specific content elements to be visible (blog content indicators)
		chromedp.ActionFunc(func(ctx context.Context) error {
			slog.InfoContext(ctx, "Checking for main content", slog.String("trace_id", traceID))

			// Check for common blog content selectors
			var contentFound bool
			selectors := []string{
				"article", "main", ".content", ".post", ".entry-content",
				"[role='main']", "#content", "p", "h1, h2, h3",
			}

			for _, selector := range selectors {
				var elemCount int64
				if err := chromedp.Evaluate(fmt.Sprintf(`document.querySelectorAll('%s').length`, selector), &elemCount).Do(ctx); err == nil {
					if elemCount > 0 {
						slog.InfoContext(ctx, "Found content elements",
							slog.String("trace_id", traceID),
							slog.String("selector", selector),
							slog.Int64("count", elemCount))
						contentFound = true
						break
					}
				}
			}

			if !contentFound {
				slog.WarnContext(ctx, "No main content elements detected", slog.String("trace_id", traceID))
			}

			return nil
		}),
		// Wait for images to load
		chromedp.ActionFunc(func(ctx context.Context) error {
			var imageCount int64
			var loadedCount int64

			if err := chromedp.Evaluate(`document.images.length`, &imageCount).Do(ctx); err == nil {
				slog.InfoContext(ctx, "Waiting for images to load",
					slog.String("trace_id", traceID),
					slog.Int64("total_images", imageCount))

				for i := 0; i < 50; i++ { // max 5 seconds
					if err := chromedp.Evaluate(`
						Array.from(document.images).filter(img => img.complete && img.naturalHeight !== 0).length
					`, &loadedCount).Do(ctx); err == nil {
						if loadedCount >= imageCount {
							break
						}
					}
					time.Sleep(100 * time.Millisecond)
				}

				slog.InfoContext(ctx, "Images loaded",
					slog.String("trace_id", traceID),
					slog.Int64("loaded_images", loadedCount))
			}
			return nil
		}),
		// Scroll to trigger lazy-loaded content
		chromedp.ActionFunc(func(ctx context.Context) error {
			slog.InfoContext(ctx, "Scrolling to trigger lazy-loaded content", slog.String("trace_id", traceID))

			// Get page height
			var pageHeight int64
			chromedp.Evaluate(`document.body.scrollHeight`, &pageHeight).Do(ctx)

			// Scroll in steps to trigger all lazy-loaded content
			steps := 5
			for i := 1; i <= steps; i++ {
				scrollPos := (pageHeight * int64(i)) / int64(steps)
				chromedp.Evaluate(fmt.Sprintf(`window.scrollTo(0, %d)`, scrollPos), nil).Do(ctx)
				time.Sleep(500 * time.Millisecond)
			}

			// Scroll back to top
			chromedp.Evaluate(`window.scrollTo(0, 0)`, nil).Do(ctx)
			time.Sleep(500 * time.Millisecond)

			return nil
		}),
		// Final wait for everything to settle after scrolling
		chromedp.Sleep(2*time.Second),
		// Log final page info before printing
		chromedp.ActionFunc(func(ctx context.Context) error {
			var bodyText string
			var htmlLength int64
			var bodyHeight int64
			chromedp.Evaluate(`document.body.innerText.substring(0, 500)`, &bodyText).Do(ctx)
			chromedp.Evaluate(`document.body.innerHTML.length`, &htmlLength).Do(ctx)
			chromedp.Evaluate(`document.body.scrollHeight`, &bodyHeight).Do(ctx)

			slog.InfoContext(ctx, "Page ready for PDF generation",
				slog.String("trace_id", traceID),
				slog.String("preview", bodyText),
				slog.Int64("html_length", htmlLength),
				slog.Int64("body_height", bodyHeight))

			return nil
		}),
		// Print to PDF with proper settings
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			buf, _, err = page.PrintToPDF().
				WithPrintBackground(true).
				WithDisplayHeaderFooter(false).
				WithPreferCSSPageSize(false).
				WithPaperWidth(8.27).   // A4 width in inches
				WithPaperHeight(11.69). // A4 height in inches
				WithMarginTop(0.4).
				WithMarginBottom(0.4).
				WithMarginLeft(0.4).
				WithMarginRight(0.4).
				WithScale(1.4). // Increased scale to make content larger and span more pages
				Do(ctx)

			slog.InfoContext(ctx, "PDF buffer generated",
				slog.String("trace_id", traceID),
				slog.Int("size_bytes", len(buf)))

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
