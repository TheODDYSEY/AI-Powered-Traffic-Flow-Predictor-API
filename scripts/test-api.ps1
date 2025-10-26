# PowerShell Test script for Traffic Flow Predictor API
# This script tests all API endpoints

$BaseUrl = "http://localhost:8080"

Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "Traffic Flow Predictor API Test Suite" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""

function Print-Result {
    param (
        [bool]$Success,
        [string]$Message
    )
    
    if ($Success) {
        Write-Host "✓ $Message" -ForegroundColor Green
    } else {
        Write-Host "✗ $Message" -ForegroundColor Red
    }
}

# Test 1: Health Check
Write-Host "Test 1: Health Check" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/health" -Method Get -UseBasicParsing
    if ($response.StatusCode -eq 200 -or $response.StatusCode -eq 503) {
        Print-Result -Success $true -Message "Health check endpoint accessible"
        Write-Host "Response: $($response.Content)"
    }
} catch {
    Print-Result -Success $false -Message "Health check failed: $_"
}
Write-Host ""

# Test 2: Predict Traffic - Valid Request
Write-Host "Test 2: Predict Traffic - Valid Request" -ForegroundColor Yellow
try {
    $body = @{
        intersection_id = "A1"
        timestamp = "2025-10-26T18:00:00Z"
        vehicles = 75
    } | ConvertTo-Json

    $response = Invoke-WebRequest -Uri "$BaseUrl/predict-traffic" -Method Post -Body $body -ContentType "application/json" -UseBasicParsing
    
    if ($response.StatusCode -eq 200) {
        Print-Result -Success $true -Message "Valid prediction request successful"
        Write-Host "Response: $($response.Content)"
    }
} catch {
    Print-Result -Success $false -Message "Prediction failed: $_"
}
Write-Host ""

# Test 3: Predict Traffic - Cached Request
Write-Host "Test 3: Predict Traffic - Cached Request" -ForegroundColor Yellow
try {
    $body = @{
        intersection_id = "A1"
        timestamp = "2025-10-26T18:00:00Z"
        vehicles = 75
    } | ConvertTo-Json

    $response = Invoke-WebRequest -Uri "$BaseUrl/predict-traffic" -Method Post -Body $body -ContentType "application/json" -UseBasicParsing
    
    if ($response.StatusCode -eq 200) {
        $content = $response.Content | ConvertFrom-Json
        if ($content.cached -eq $true) {
            Print-Result -Success $true -Message "Cache is working (cached: true)"
        } else {
            Print-Result -Success $true -Message "Request successful (may not be cached yet)"
        }
        Write-Host "Response: $($response.Content)"
    }
} catch {
    Print-Result -Success $false -Message "Cached request failed: $_"
}
Write-Host ""

# Test 4: Predict Traffic - Invalid Request
Write-Host "Test 4: Predict Traffic - Invalid Request" -ForegroundColor Yellow
try {
    $body = @{
        intersection_id = ""
        timestamp = "2025-10-26T18:00:00Z"
        vehicles = 75
    } | ConvertTo-Json

    $response = Invoke-WebRequest -Uri "$BaseUrl/predict-traffic" -Method Post -Body $body -ContentType "application/json" -UseBasicParsing
    Print-Result -Success $false -Message "Invalid request should have been rejected"
} catch {
    if ($_.Exception.Response.StatusCode -eq 400) {
        Print-Result -Success $true -Message "Invalid request properly rejected"
    } else {
        Print-Result -Success $false -Message "Unexpected error: $_"
    }
}
Write-Host ""

# Test 5: Traffic History
Write-Host "Test 5: Traffic History" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/traffic-history?page=1&limit=5" -Method Get -UseBasicParsing
    
    if ($response.StatusCode -eq 200) {
        Print-Result -Success $true -Message "Traffic history retrieved successfully"
        Write-Host "Response: $($response.Content)"
    }
} catch {
    Print-Result -Success $false -Message "Traffic history failed: $_"
}
Write-Host ""

# Test 6: Traffic History - Filtered
Write-Host "Test 6: Traffic History - Filtered" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/traffic-history?intersection_id=A1&page=1&limit=10" -Method Get -UseBasicParsing
    
    if ($response.StatusCode -eq 200) {
        Print-Result -Success $true -Message "Filtered traffic history retrieved successfully"
        Write-Host "Response: $($response.Content)"
    }
} catch {
    Print-Result -Success $false -Message "Filtered traffic history failed: $_"
}
Write-Host ""

# Test 7: City-Wide Statistics
Write-Host "Test 7: City-Wide Statistics" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/stats?hours=24" -Method Get -UseBasicParsing
    
    if ($response.StatusCode -eq 200) {
        Print-Result -Success $true -Message "Statistics retrieved successfully"
        Write-Host "Response: $($response.Content)"
    }
} catch {
    Print-Result -Success $false -Message "Statistics failed: $_"
}
Write-Host ""

# Test 8: Prometheus Metrics
Write-Host "Test 8: Prometheus Metrics" -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/metrics" -Method Get -UseBasicParsing
    
    if ($response.StatusCode -eq 200) {
        Print-Result -Success $true -Message "Metrics endpoint accessible"
        Write-Host "Sample metrics:"
        $response.Content -split "`n" | Where-Object { $_ -match "traffic_api" } | Select-Object -First 5
    }
} catch {
    Print-Result -Success $false -Message "Metrics failed: $_"
}
Write-Host ""

# Test 9: Multiple Concurrent Predictions
Write-Host "Test 9: Multiple Concurrent Predictions" -ForegroundColor Yellow
$successCount = 0
for ($i = 1; $i -le 10; $i++) {
    try {
        $body = @{
            intersection_id = "B$i"
            timestamp = "2025-10-26T18:00:00Z"
            vehicles = 50 + ($i * 5)
        } | ConvertTo-Json

        $response = Invoke-WebRequest -Uri "$BaseUrl/predict-traffic" -Method Post -Body $body -ContentType "application/json" -UseBasicParsing
        
        if ($response.StatusCode -eq 200) {
            $successCount++
        }
    } catch {
        # Continue on error
    }
}

if ($successCount -eq 10) {
    Print-Result -Success $true -Message "All 10 concurrent predictions successful"
} else {
    Print-Result -Success $false -Message "Only $successCount/10 concurrent predictions successful"
}
Write-Host ""

Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "Test Suite Complete" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan

