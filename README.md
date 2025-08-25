# PageSpeed Insights API Service

A Go service that provides comprehensive website performance analysis using Google's PageSpeed Insights API. Get the same detailed metrics as https://pagespeed.web.dev/ through simple REST API calls.

## 🚀 Quick Start

### Prerequisites
- Go 1.19+ installed
- Google PageSpeed Insights API key (recommended)

### 1. Clone and Setup
```bash
git clone <your-repo-url>
cd pagespeed-service
go mod tidy
```

### 2. Get API Key (Recommended)
1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create/select project → Enable PageSpeed Insights API → Create API Key
3. Set environment variable:
```bash
# Windows
set PAGESPEED_API_KEY=your_api_key_here

# Linux/Mac
export PAGESPEED_API_KEY=your_api_key_here
```

### 3. Build and Run
```bash
# Build
go build -o pagespeed-service.exe .

# Run (default port 8080)
./pagespeed-service.exe

# Custom port
set PORT=3000 && ./pagespeed-service.exe
```

### 4. Test It Works
```bash
# Health check
curl http://localhost:8080/health

# Quick analysis
curl "http://localhost:8080/analyze?url=https://google.com&strategy=mobile"
```

## 📋 API Endpoints

| Method | Endpoint | Description | Response Type |
|--------|----------|-------------|---------------|
| `GET` | `/health` | Service health check | Status info |
| `POST` | `/analyze/simple` | Clean, simplified analysis | Processed metrics |
| `POST` | `/analyze` | Complete raw analysis | Full API response |
| `GET` | `/analyze?url=...&strategy=...` | Quick analysis | Processed metrics |

## 🎯 Usage Examples

### Simple Analysis (Recommended)
```bash
curl -X POST http://localhost:8080/analyze/simple \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com",
    "strategy": "mobile"
  }'
```

**Response:**
```json
{
  "url": "https://example.com",
  "strategy": "mobile",
  "scores": {
    "performance": 95,
    "accessibility": 88,
    "bestPractices": 96,
    "seo": 92
  },
  "metrics": {
    "FCP": {"displayValue": "0.3 s", "numericValue": 300},
    "LCP": {"displayValue": "0.9 s", "numericValue": 900}
  },
  "opportunities": [
    {
      "title": "Eliminate render-blocking resources",
      "displayValue": "Potential savings of 150 ms"
    }
  ]
}
```

### Quick GET Analysis
```bash
curl "http://localhost:8080/analyze?url=https://example.com&strategy=desktop"
```

### Full Raw Analysis
```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com", "strategy": "mobile"}'
```

## 🧪 Testing

### Automated Tests
```bash
# Run comprehensive tests
./test_all_endpoints.ps1

# Test specific site
./test_bearconnect.ps1
```

### Postman Collection
Import `postman_collection.json` for ready-to-use API tests.

### Manual Testing
```bash
# Test different strategies
curl "http://localhost:8080/analyze?url=https://github.com&strategy=mobile"
curl "http://localhost:8080/analyze?url=https://github.com&strategy=desktop"
```

## 🔧 Configuration

### Environment Variables
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PAGESPEED_API_KEY` | Google API key for higher limits | None | No |
| `PORT` | Server port | 8080 | No |

### Rate Limits
- **With API Key**: 25,000 requests/day
- **Without API Key**: 100 requests/day

## 📊 Response Formats

### Simplified Response (`/analyze/simple`)
- Clean, processed data
- Easy to consume scores (0-100)
- Key performance metrics
- Optimization opportunities
- Diagnostic information

### Full Response (`/analyze`)
- Complete raw PageSpeed API response
- All Lighthouse audits
- Detailed technical data
- Full category breakdowns

## 🚨 Error Handling

| Status Code | Description |
|-------------|-------------|
| `200` | Success |
| `400` | Invalid URL or parameters |
| `500` | API error or service issue |

**Error Response:**
```json
{
  "error": "Failed to analyze URL",
  "details": "Invalid URL format"
}
```

## 🏗️ Architecture

- **Framework**: Gin (Go web framework)
- **API**: Google PageSpeed Insights v5
- **Response Parsing**: Flexible JSON handling
- **CORS**: Enabled for frontend integration
- **Logging**: Comprehensive request/response logging

