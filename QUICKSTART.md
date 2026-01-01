# Quick Start Guide

Get the Report Engine running with all dependencies in under 5 minutes!

## 🚀 Fast Track (3 steps)

```bash
# 1. Start everything
make dev-setup

# 2. Wait ~30 seconds for services to initialize, then test
make test-pdf

# 3. View your generated PDFs
open test-outputs/
```

That's it! Your PDFs are generated and saved in `test-outputs/`.

## 📊 What Just Happened?

The `make dev-setup` command started:
- ✅ **Chrome** (headless browser) - for PDF rendering
- ✅ **LocalStack** (S3 emulator) - for PDF storage
- ✅ **Jaeger** (tracing) - for observability
- ✅ **Report Engine** (your app) - the main service

## 🧪 Manual Testing

### Test 1: Generate and get S3 link

```bash
curl -X POST http://localhost:8080/generatePDFFromURLV4 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "name": "my-report",
    "responseType": "link"
  }'
```

### Test 2: Download PDF directly

```bash
curl -X POST http://localhost:8080/generatePDFFromURLV4 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.google.com",
    "name": "google-homepage",
    "responseType": "file"
  }' --output google.pdf
```

### Test 3: Generate with presigned URL (30-day expiry)

```bash
curl -X POST http://localhost:8080/generatePDFFromURLV4 \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://github.com",
    "name": "github-page",
    "responseType": "link",
    "presignedUrl": true
  }'
```

## 🔍 Monitoring & Debugging

### View Application Logs
```bash
make logs-app
# or
docker-compose logs -f app
```

### View All Service Logs
```bash
make logs
```

### Check Service Status
```bash
make status
```

### View Traces in Jaeger
Open your browser to: http://localhost:16686
- Select "report-engine" service
- Click "Find Traces"
- Explore request timing and spans

### Check S3 Storage
```bash
# List all files in S3
docker-compose exec localstack \
  aws --endpoint-url=http://localhost:4566 \
  s3 ls s3://report-engine-storage/

# Download a file from S3
docker-compose exec localstack \
  aws --endpoint-url=http://localhost:4566 \
  s3 cp s3://report-engine-storage/my-report.pdf /tmp/
```

## 🛠️ Development Workflow

### After Making Code Changes

```bash
# Rebuild and restart the app
make rebuild

# View logs to check if it started correctly
make logs-app
```

### Run App Locally (without Docker)

```bash
# Start only the dependencies
docker-compose up -d chrome localstack jaeger localstack-init

# Set environment variables
export PORT=8080
export CHROME_URL=ws://localhost:21222
export AWS_REGION=ap-southeast-1
export S3_BUCKET=report-engine-storage
export AWS_S3_ACCESS_KEY=test
export AWS_S3_KEY_SECRET=test
export S3_ENDPOINT=http://localhost:4566
export JAEGER_ENDPOINT=http://localhost:14268/api/traces

# Run the app
go run src/cmd/server/main.go
```

## 🧹 Cleanup

### Stop Services (keep data)
```bash
make down
```

### Stop Services and Remove All Data
```bash
make dev-teardown
```

## 📚 Service URLs

| Service | URL | Purpose |
|---------|-----|---------|
| API | http://localhost:8080 | Generate PDFs |
| Health Check | http://localhost:8080/health | Service status |
| Jaeger UI | http://localhost:16686 | View traces |
| LocalStack S3 | http://localhost:4566 | S3 storage |

## ⚡ Makefile Commands

```bash
make help              # Show all available commands
make dev-setup         # Start everything
make test-pdf          # Run PDF generation tests
make status            # Check service status
make logs              # View all logs
make logs-app          # View app logs only
make rebuild           # Rebuild app after code changes
make dev-teardown      # Stop and clean everything
```

## 🐛 Troubleshooting

### "Connection refused" errors
```bash
# Check if services are running
make status

# Restart everything
make down
make up
```

### Chrome not working
```bash
# Check Chrome logs
docker-compose logs chrome

# Restart Chrome
docker-compose restart chrome
```

### S3 upload fails
```bash
# Check LocalStack logs
docker-compose logs localstack

# Verify bucket exists
docker-compose exec localstack \
  aws --endpoint-url=http://localhost:4566 s3 ls
```

### Port already in use
```bash
# Find what's using port 8080
lsof -i :8080

# Either kill that process or change the port in docker-compose.yml
```

### Start fresh
```bash
# Nuclear option - clean everything and start over
make dev-teardown
make dev-setup
```

## 🎯 Next Steps

1. ✅ Generate your first PDF with the examples above
2. 📊 View traces in Jaeger to understand performance
3. 🔧 Modify the code and use `make rebuild` to test changes
4. 📖 Read [README.Docker.md](README.Docker.md) for detailed documentation
5. 🚀 Deploy to production (see README.Docker.md for production tips)

## 💡 Pro Tips

- Use `responseType: "file"` for direct downloads (no S3 needed)
- Use `responseType: "link"` to store in S3 and get a URL
- Set `presignedUrl: true` to get a temporary URL (30 days)
- Check Jaeger UI to see how long each step takes
- LocalStack S3 URLs use `localstack` hostname - replace with `localhost` to download from host

## 🆘 Need Help?

1. Check logs: `make logs`
2. Check status: `make status`
3. Try clean restart: `make dev-teardown && make dev-setup`
4. Read detailed docs: [README.Docker.md](README.Docker.md)

Happy PDF generating! 🎉

