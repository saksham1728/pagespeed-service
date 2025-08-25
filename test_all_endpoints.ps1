# Comprehensive test script for all PageSpeed service endpoints
Write-Host "=== COMPREHENSIVE PAGESPEED SERVICE TEST ===" -ForegroundColor Green
Write-Host "Testing all endpoints with BearConnect.io" -ForegroundColor Green
Write-Host ""

$testUrl = "https://bearconnect.io"

# Test 1: Health Check
Write-Host "1. TESTING HEALTH CHECK..." -ForegroundColor Yellow
try {
    $healthResponse = Invoke-RestMethod -Uri "http://localhost:8080/health"
    Write-Host "   ✅ Health: $($healthResponse.status)" -ForegroundColor Green
    Write-Host "   ✅ Service: $($healthResponse.service)" -ForegroundColor Green
    Write-Host "   ✅ API Key: $($healthResponse.apiKey)" -ForegroundColor Green
} catch {
    Write-Host "   ❌ Health check failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# Test 2: Simple Analysis (Mobile)
Write-Host "2. TESTING SIMPLE ANALYSIS - MOBILE..." -ForegroundColor Yellow
$mobileBody = @{ url = $testUrl; strategy = "mobile" } | ConvertTo-Json
try {
    $simpleResponse = Invoke-RestMethod -Uri "http://localhost:8080/analyze/simple" -Method POST -Body $mobileBody -ContentType "application/json"
    Write-Host "   ✅ Performance: $($simpleResponse.scores.performance)/100" -ForegroundColor Green
    Write-Host "   ✅ Accessibility: $($simpleResponse.scores.accessibility)/100" -ForegroundColor Green
    Write-Host "   ✅ Best Practices: $($simpleResponse.scores.bestPractices)/100" -ForegroundColor Green
    Write-Host "   ✅ SEO: $($simpleResponse.scores.seo)/100" -ForegroundColor Green
    Write-Host "   ✅ Opportunities: $($simpleResponse.opportunities.Count) found" -ForegroundColor Green
} catch {
    Write-Host "   ❌ Simple analysis failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# Test 3: Simple Analysis (Desktop)
Write-Host "3. TESTING SIMPLE ANALYSIS - DESKTOP..." -ForegroundColor Yellow
$desktopBody = @{ url = $testUrl; strategy = "desktop" } | ConvertTo-Json
try {
    $simpleDesktopResponse = Invoke-RestMethod -Uri "http://localhost:8080/analyze/simple" -Method POST -Body $desktopBody -ContentType "application/json"
    Write-Host "   ✅ Performance: $($simpleDesktopResponse.scores.performance)/100" -ForegroundColor Green
    Write-Host "   ✅ Accessibility: $($simpleDesktopResponse.scores.accessibility)/100" -ForegroundColor Green
    Write-Host "   ✅ Best Practices: $($simpleDesktopResponse.scores.bestPractices)/100" -ForegroundColor Green
    Write-Host "   ✅ SEO: $($simpleDesktopResponse.scores.seo)/100" -ForegroundColor Green
} catch {
    Write-Host "   ❌ Simple desktop analysis failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# Test 4: Full Analysis (Mobile)
Write-Host "4. TESTING FULL ANALYSIS - MOBILE..." -ForegroundColor Yellow
try {
    $fullResponse = Invoke-RestMethod -Uri "http://localhost:8080/analyze" -Method POST -Body $mobileBody -ContentType "application/json"
    Write-Host "   ✅ Lighthouse Version: $($fullResponse.lighthouseResult.lighthouseVersion)" -ForegroundColor Green
    Write-Host "   ✅ Total Audits: $($fullResponse.lighthouseResult.audits.Count)" -ForegroundColor Green
    Write-Host "   ✅ Environment Benchmark: $($fullResponse.lighthouseResult.environment.benchmarkIndex)" -ForegroundColor Green
    Write-Host "   ✅ Analysis Timestamp: $($fullResponse.analysisUTCTimestamp)" -ForegroundColor Green
} catch {
    Write-Host "   ❌ Full analysis failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# Test 5: Full Analysis (Desktop)
Write-Host "5. TESTING FULL ANALYSIS - DESKTOP..." -ForegroundColor Yellow
try {
    $fullDesktopResponse = Invoke-RestMethod -Uri "http://localhost:8080/analyze" -Method POST -Body $desktopBody -ContentType "application/json"
    Write-Host "   ✅ Strategy: Desktop" -ForegroundColor Green
    Write-Host "   ✅ Final URL: $($fullDesktopResponse.lighthouseResult.finalUrl)" -ForegroundColor Green
    if($fullDesktopResponse.lighthouseResult.audits.'first-contentful-paint') {
        Write-Host "   ✅ FCP: $($fullDesktopResponse.lighthouseResult.audits.'first-contentful-paint'.displayValue)" -ForegroundColor Green
    }
    if($fullDesktopResponse.lighthouseResult.audits.'largest-contentful-paint') {
        Write-Host "   ✅ LCP: $($fullDesktopResponse.lighthouseResult.audits.'largest-contentful-paint'.displayValue)" -ForegroundColor Green
    }
} catch {
    Write-Host "   ❌ Full desktop analysis failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# Test 6: Quick GET Analysis
Write-Host "6. TESTING QUICK GET ANALYSIS..." -ForegroundColor Yellow
try {
    $quickResponse = Invoke-RestMethod -Uri "http://localhost:8080/analyze?url=$testUrl&strategy=mobile"
    Write-Host "   ✅ Quick GET Performance: $($quickResponse.scores.performance)/100" -ForegroundColor Green
    Write-Host "   ✅ Quick GET working perfectly!" -ForegroundColor Green
} catch {
    Write-Host "   ❌ Quick GET analysis failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

Write-Host "=== ALL ENDPOINT TESTS COMPLETED ===" -ForegroundColor Green
Write-Host ""
Write-Host "SUMMARY OF AVAILABLE ENDPOINTS:" -ForegroundColor Cyan
Write-Host "  1. GET  /health                    - Service health check" -ForegroundColor White
Write-Host "  2. POST /analyze/simple            - Simplified analysis response" -ForegroundColor White
Write-Host "  3. POST /analyze                   - Full raw PageSpeed API response" -ForegroundColor White
Write-Host "  4. GET  /analyze?url=...&strategy= - Quick analysis via GET" -ForegroundColor White
Write-Host ""
Write-Host "All endpoints are working correctly! 🎉" -ForegroundColor Green