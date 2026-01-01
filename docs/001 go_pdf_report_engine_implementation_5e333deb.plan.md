---
name: Go PDF Report Engine Implementation
overview: Implement a Go-based PDF report engine using Echo, Chromedp, and S3, with OpenTelemetry for tracing.
todos:
  - id: init-project
    content: Initialize go.mod and project structure
    status: pending
  - id: setup-otel
    content: Implement OpenTelemetry middleware and tracing setup
    status: pending
  - id: implement-pdf-service
    content: Implement PDF service using chromedp
    status: pending
  - id: implement-s3-service
    content: Implement S3 service using AWS SDK v2
    status: pending
  - id: implement-handlers
    content: Implement Echo handlers and routing
    status: pending
  - id: setup-main
    content: Configure main server entry point
    status: pending
---

# Go PDF Report Engine Implementation

This plan outlines the steps to rewrite the JS PDF report engine to Go, using `echo` for the web framework, `chromedp` for PDF generation, and AWS SDK for S3 storage. OpenTelemetry will be used for full trace propagation.

## Proposed Architecture

```mermaid
graph TD
    Client["Client"] -->|"POST /generatePDF"| Echo["Echo Server (internal/handler)"]
    Echo -->|"Trace Context"| PDFService["PDF Service (internal/service)"]
    PDFService -->|"Navigate & Print"| Chrome["Chrome Instance (via chromedp)"]
    PDFService -->|"Upload PDF"| S3Service["S3 Service (internal/service)"]
    S3Service -->|"Store"| S3["AWS S3"]
    PDFService -->|"Return Result/File"| Echo
    Echo -->|"Response"| Client
```



## Implementation Steps

1. **Project Initialization**

    - Initialize `go.mod` in the root.
    - Setup directory structure: `cmd/server/`, `internal/handler/`, `internal/service/`, `internal/model/`, `internal/config/`.

2. **OpenTelemetry Setup**

    - Implement tracing initialization in `internal/middleware/otel.go`.
    - Use `otelecho` middleware to instrument Echo.
    - Ensure `context.Context` is passed through all service calls.

3. **Models & Config**

    - Define `GeneratePDFRequest` and `GeneratePDFResponse` in `internal/model/pdf.go`.
    - Setup `internal/config/config.go` to load environment variables (AWS credentials, Chrome URL, S3 Bucket).

4. **PDF Service (Chromedp)**

    - Implement `internal/service/pdf_service.go` using `chromedp`.
    - Use `chromedp.NewRemoteAllocator` to connect to the existing Chrome instance at `http://127.0.0.1:21222`.
    - Implement PDF generation logic: incognito context, navigation (waiting for `load` and `networkidle0`), and A4 printing.

5. **S3 Service**

    - Implement `internal/service/s3_service.go` using `aws-sdk-go-v2`.
    - Handle PDF upload and presigned URL generation (5 days expiry).

6. **Handler & Routing**

    - Implement `internal/handler/pdf_handler.go` to process the POST request.
    - Register routes in `cmd/server/main.go`.

7. **Main Entry Point**

    - Configure server, services, and tracing.
    - Start the Echo server.

## Key Files to Create

- [`go.mod`](go.mod)
- [`cmd/server/main.go`](cmd/server/main.go)
- [`internal/handler/pdf_handler.go`](internal/handler/pdf_handler.go)