# Docker Setup for Report Engine

This guide explains how to use Docker to run the Report Engine with all its dependencies (Chrome, S3, Jaeger) for local development and testing.

## Prerequisites

- Docker Desktop or Docker Engine installed
- Docker Compose installed (usually comes with Docker Desktop)

## What's Included

The Docker Compose setup provides:

1. **Chrome (Browserless)**: Headless Chrome instance for PDF generation
   - Accessible at: `http://localhost:21222`
   - Uses the browserless/chrome image for better performance

2. **LocalStack**: AWS S3 emulator for local development
   - Accessible at: `http://localhost:4566`
   - No real AWS credentials needed
   - Automatically creates the `report-engine-storage` bucket

3. **Jaeger**: Distributed tracing UI
   - UI accessible at: `http://localhost:16686`
   - View traces and performance metrics

4. **Report Engine App**: Your Go application
   - API accessible at: `http://localhost:8080`

## Quick Start

### 1. Start All Services

```bash
# Start all services in the background
docker-compose up -d

# View logs
docker-compose logs -f

# View logs for specific service
docker-compose logs -f app
```

### 2. Check Service Health

```bash
# Check if all services are running
docker-compose ps

# Test the health endpoint
curl http://localhost:8080/health
```

### 3. Generate a PDF

```bash
# Example: Generate PDF from a URL
curl -X POST http://localhost:8080/generatePDFFromURLV4 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "name": "test-report",
    "responseType": "link"
  }'

# Response will contain the S3 location
# {
#   "payload": {
#     "location": "http://localstack:4566/report-engine-storage/test-report.pdf"
#   },
#   "timestamp": 1234567890
# }
```

### 4. Download the Generated PDF

Since LocalStack runs inside Docker, you'll need to access it via localhost:

```bash
# The location URL will be like: http://localstack:4566/...
# Replace 'localstack' with 'localhost' to download from your host machine

# Example:
curl -o test-report.pdf http://localhost:4566/report-engine-storage/test-report.pdf
```

### 5. View Traces in Jaeger

1. Open your browser to `http://localhost:16686`
2. Select "report-engine" from the Service dropdown
3. Click "Find Traces" to see all requests
4. Click on a trace to see detailed timing information

## Service URLs

| Service | URL | Description |
|---------|-----|-------------|
| Report Engine API | http://localhost:8080 | Main application |
| Health Check | http://localhost:8080/health | Service health status |
| Chrome | http://localhost:21222 | Headless Chrome (internal) |
| LocalStack S3 | http://localhost:4566 | S3 emulator |
| Jaeger UI | http://localhost:16686 | Tracing dashboard |

## Managing Services

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (clean slate)
docker-compose down -v

# Rebuild the app after code changes
docker-compose up -d --build app

# Restart a specific service
docker-compose restart app

# View resource usage
docker-compose stats
```

## Development Workflow

### Making Code Changes

1. Make your code changes
2. Rebuild and restart the app:
   ```bash
   docker-compose up -d --build app
   ```
3. Test your changes
4. View logs: `docker-compose logs -f app`

### Running Without Docker

If you want to run the Go app locally but use Docker for dependencies:

```bash
# Start only the dependencies
docker-compose up -d chrome localstack jaeger localstack-init

# Set environment variables for local development
export PORT=8080
export CHROME_URL=ws://localhost:21222
export AWS_REGION=ap-southeast-1
export S3_BUCKET=report-engine-storage
export AWS_S3_ACCESS_KEY=test
export AWS_S3_KEY_SECRET=test
export S3_ENDPOINT=http://localhost:4566
export JAEGER_ENDPOINT=http://localhost:14268/api/traces

# Run the Go app locally
go run src/cmd/server/main.go
```

## Troubleshooting

### Chrome Connection Issues

If you see errors connecting to Chrome:

```bash
# Check Chrome logs
docker-compose logs chrome

# Restart Chrome
docker-compose restart chrome
```

### S3 Upload Issues

If PDFs aren't uploading to S3:

```bash
# Check LocalStack logs
docker-compose logs localstack

# Verify bucket exists
docker-compose exec localstack aws --endpoint-url=http://localhost:4566 s3 ls

# List files in bucket
docker-compose exec localstack aws --endpoint-url=http://localhost:4566 s3 ls s3://report-engine-storage/
```

### App Won't Start

```bash
# Check app logs
docker-compose logs app

# Common issues:
# 1. Port 8080 already in use - change PORT in docker-compose.yml
# 2. Dependencies not ready - wait a few seconds and check again
# 3. Build errors - check go.mod and source code
```

### Clean Start

If things are broken, start fresh:

```bash
# Stop everything and remove volumes
docker-compose down -v

# Remove any orphaned containers
docker-compose down --remove-orphans

# Rebuild and start
docker-compose up -d --build
```

## Production Deployment

For production, you'll want to:

1. Use real AWS S3 instead of LocalStack
2. Use a managed Chrome service (like browserless.io)
3. Use a proper Jaeger deployment or managed service
4. Update environment variables:

```yaml
environment:
  - CHROME_URL=wss://chrome.yourservice.com
  - S3_ENDPOINT=  # Empty for real AWS
  - AWS_S3_ACCESS_KEY=your-real-key
  - AWS_S3_KEY_SECRET=your-real-secret
  - JAEGER_ENDPOINT=https://your-jaeger-instance.com
```

## Testing with Different URLs

```bash
# Test with a simple HTML page
curl -X POST http://localhost:8080/generatePDFFromURLV4 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.google.com",
    "name": "google-homepage",
    "responseType": "link"
  }'

# Test with presigned URL
curl -X POST http://localhost:8080/generatePDFFromURLV4 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "name": "example-with-presigned",
    "responseType": "link",
    "presignedUrl": true
  }'

# Test with file response (download directly)
curl -X POST http://localhost:8080/generatePDFFromURLV4 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "name": "example-direct",
    "responseType": "file"
  }' --output example-direct.pdf
```

## Monitoring

### View Real-time Logs

```bash
# All services
docker-compose logs -f

# Just the app
docker-compose logs -f app

# Multiple services
docker-compose logs -f app chrome
```

### Check Resource Usage

```bash
# See CPU, memory usage
docker-compose stats

# See disk usage
docker system df
```

## Next Steps

1. Try generating a PDF with the example curl commands above
2. View the trace in Jaeger UI
3. Modify the code and rebuild to see changes
4. Integrate with your frontend application

## Support

If you encounter issues:
1. Check the logs: `docker-compose logs`
2. Verify all services are healthy: `docker-compose ps`
3. Try a clean restart: `docker-compose down -v && docker-compose up -d`

