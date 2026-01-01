#!/bin/bash

# Test script for PDF generation with Report Engine
# This script tests the PDF generation API with various scenarios

set -e

BASE_URL="http://localhost:8080"
OUTPUT_DIR="./test-outputs"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}=== Report Engine PDF Generation Test ===${NC}\n"

# Create output directory
mkdir -p "$OUTPUT_DIR"

# Function to check if service is ready
check_service() {
    echo -e "${YELLOW}Checking if Report Engine is ready...${NC}"
    for i in {1..30}; do
        if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
            echo -e "${GREEN}✓ Service is ready!${NC}\n"
            return 0
        fi
        echo -n "."
        sleep 1
    done
    echo -e "\n${RED}✗ Service is not responding. Please check if Docker containers are running.${NC}"
    echo "Run: docker-compose ps"
    exit 1
}

# Test 1: Generate PDF with link response
test_link_response() {
    echo -e "${YELLOW}Test 1: Generate PDF with link response${NC}"
    
    RESPONSE=$(curl -s -X POST "$BASE_URL/generatePDFFromURLV4" \
        -H "Content-Type: application/json" \
        -d '{
            "url": "https://example.com",
            "name": "test-example-com",
            "responseType": "link"
        }')
    
    echo "Response: $RESPONSE"
    
    # Extract location from response
    LOCATION=$(echo "$RESPONSE" | grep -o '"location":"[^"]*"' | cut -d'"' -f4)
    
    if [ -n "$LOCATION" ]; then
        echo -e "${GREEN}✓ PDF generated successfully!${NC}"
        echo "Location: $LOCATION"
        
        # Try to download the PDF
        DOWNLOAD_URL=$(echo "$LOCATION" | sed 's/localstack/localhost/')
        echo "Downloading from: $DOWNLOAD_URL"
        
        if curl -s -o "$OUTPUT_DIR/test-example-com.pdf" "$DOWNLOAD_URL"; then
            echo -e "${GREEN}✓ PDF downloaded successfully!${NC}"
            ls -lh "$OUTPUT_DIR/test-example-com.pdf"
        else
            echo -e "${RED}✗ Failed to download PDF${NC}"
        fi
    else
        echo -e "${RED}✗ Failed to generate PDF${NC}"
        exit 1
    fi
    echo ""
}

# Test 2: Generate PDF with file response (direct download)
test_file_response() {
    echo -e "${YELLOW}Test 2: Generate PDF with file response (direct download)${NC}"
    
    HTTP_CODE=$(curl -s -w "%{http_code}" -X POST "$BASE_URL/generatePDFFromURLV4" \
        -H "Content-Type: application/json" \
        -d '{
            "url": "https://www.google.com",
            "name": "test-google",
            "responseType": "file"
        }' \
        -o "$OUTPUT_DIR/test-google.pdf")
    
    if [ "$HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✓ PDF downloaded directly!${NC}"
        ls -lh "$OUTPUT_DIR/test-google.pdf"
    else
        echo -e "${RED}✗ Failed to download PDF (HTTP $HTTP_CODE)${NC}"
        exit 1
    fi
    echo ""
}

# Test 3: Generate PDF with presigned URL
test_presigned_url() {
    echo -e "${YELLOW}Test 3: Generate PDF with presigned URL${NC}"
    
    RESPONSE=$(curl -s -X POST "$BASE_URL/generatePDFFromURLV4" \
        -H "Content-Type: application/json" \
        -d '{
            "url": "https://github.com",
            "name": "test-github-presigned",
            "responseType": "link",
            "presignedUrl": true
        }')
    
    echo "Response: $RESPONSE"
    
    LOCATION=$(echo "$RESPONSE" | grep -o '"location":"[^"]*"' | cut -d'"' -f4)
    
    if [ -n "$LOCATION" ]; then
        echo -e "${GREEN}✓ PDF generated with presigned URL!${NC}"
        echo "Presigned URL: $LOCATION"
        
        # The presigned URL should work directly
        DOWNLOAD_URL=$(echo "$LOCATION" | sed 's/localstack/localhost/')
        
        if curl -s -o "$OUTPUT_DIR/test-github-presigned.pdf" "$DOWNLOAD_URL"; then
            echo -e "${GREEN}✓ PDF downloaded using presigned URL!${NC}"
            ls -lh "$OUTPUT_DIR/test-github-presigned.pdf"
        else
            echo -e "${RED}✗ Failed to download PDF using presigned URL${NC}"
        fi
    else
        echo -e "${RED}✗ Failed to generate PDF${NC}"
        exit 1
    fi
    echo ""
}

# Test 4: Test with custom HTML content
test_custom_html() {
    echo -e "${YELLOW}Test 4: Generate PDF from data URL (custom HTML)${NC}"
    
    # Create a simple HTML page
    HTML_CONTENT="data:text/html,<html><head><title>Test</title></head><body><h1>Hello from Report Engine!</h1><p>This is a test PDF generated from custom HTML.</p></body></html>"
    
    RESPONSE=$(curl -s -X POST "$BASE_URL/generatePDFFromURLV4" \
        -H "Content-Type: application/json" \
        -d "{
            \"url\": \"$HTML_CONTENT\",
            \"name\": \"test-custom-html\",
            \"responseType\": \"file\"
        }" \
        -o "$OUTPUT_DIR/test-custom-html.pdf")
    
    if [ -f "$OUTPUT_DIR/test-custom-html.pdf" ]; then
        echo -e "${GREEN}✓ Custom HTML PDF generated!${NC}"
        ls -lh "$OUTPUT_DIR/test-custom-html.pdf"
    else
        echo -e "${RED}✗ Failed to generate custom HTML PDF${NC}"
    fi
    echo ""
}

# Test 5: Check Jaeger traces
check_jaeger() {
    echo -e "${YELLOW}Test 5: Checking Jaeger traces${NC}"
    
    JAEGER_URL="http://localhost:16686"
    
    if curl -s "$JAEGER_URL" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ Jaeger UI is accessible at: $JAEGER_URL${NC}"
        echo "Open your browser to view traces and performance metrics"
    else
        echo -e "${YELLOW}⚠ Jaeger UI is not accessible${NC}"
    fi
    echo ""
}

# Main execution
main() {
    check_service
    test_link_response
    test_file_response
    test_presigned_url
    test_custom_html
    check_jaeger
    
    echo -e "${GREEN}=== All tests completed! ===${NC}"
    echo -e "\nGenerated PDFs are in: $OUTPUT_DIR/"
    ls -lh "$OUTPUT_DIR/"
    
    echo -e "\n${YELLOW}Next steps:${NC}"
    echo "1. Open the PDFs in $OUTPUT_DIR/ to verify they look correct"
    echo "2. Check Jaeger UI at http://localhost:16686 to view traces"
    echo "3. View LocalStack S3 contents:"
    echo "   docker-compose exec localstack aws --endpoint-url=http://localhost:4566 s3 ls s3://report-engine-storage/"
}

# Run main function
main

