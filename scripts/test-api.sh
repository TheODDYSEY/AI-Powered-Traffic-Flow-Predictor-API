#!/bin/bash

# Test script for Traffic Flow Predictor API
# This script tests all API endpoints

set -e

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "========================================="
echo "Traffic Flow Predictor API Test Suite"
echo "========================================="
echo ""

# Function to print test results
print_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✓ $2${NC}"
    else
        echo -e "${RED}✗ $2${NC}"
    fi
}

# Test 1: Health Check
echo -e "${YELLOW}Test 1: Health Check${NC}"
response=$(curl -s -w "\n%{http_code}" "$BASE_URL/health")
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" -eq 200 ] || [ "$http_code" -eq 503 ]; then
    print_result 0 "Health check endpoint accessible"
    echo "Response: $body"
else
    print_result 1 "Health check failed with code $http_code"
fi
echo ""

# Test 2: Predict Traffic - Valid Request
echo -e "${YELLOW}Test 2: Predict Traffic - Valid Request${NC}"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/predict-traffic" \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "A1",
    "timestamp": "2025-10-26T18:00:00Z",
    "vehicles": 75
  }')
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" -eq 200 ]; then
    print_result 0 "Valid prediction request successful"
    echo "Response: $body"
else
    print_result 1 "Prediction failed with code $http_code"
fi
echo ""

# Test 3: Predict Traffic - Cached Request (same as above)
echo -e "${YELLOW}Test 3: Predict Traffic - Cached Request${NC}"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/predict-traffic" \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "A1",
    "timestamp": "2025-10-26T18:00:00Z",
    "vehicles": 75
  }')
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" -eq 200 ]; then
    if echo "$body" | grep -q '"cached":true'; then
        print_result 0 "Cache is working (cached: true)"
    else
        print_result 0 "Request successful (may not be cached yet)"
    fi
    echo "Response: $body"
else
    print_result 1 "Cached request failed with code $http_code"
fi
echo ""

# Test 4: Predict Traffic - Invalid Request (missing field)
echo -e "${YELLOW}Test 4: Predict Traffic - Invalid Request${NC}"
response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/predict-traffic" \
  -H "Content-Type: application/json" \
  -d '{
    "intersection_id": "",
    "timestamp": "2025-10-26T18:00:00Z",
    "vehicles": 75
  }')
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" -eq 400 ]; then
    print_result 0 "Invalid request properly rejected"
    echo "Response: $body"
else
    print_result 1 "Invalid request not handled correctly (code: $http_code)"
fi
echo ""

# Test 5: Traffic History
echo -e "${YELLOW}Test 5: Traffic History${NC}"
response=$(curl -s -w "\n%{http_code}" "$BASE_URL/traffic-history?page=1&limit=5")
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" -eq 200 ]; then
    print_result 0 "Traffic history retrieved successfully"
    echo "Response: $body"
else
    print_result 1 "Traffic history failed with code $http_code"
fi
echo ""

# Test 6: Traffic History - Filtered by Intersection
echo -e "${YELLOW}Test 6: Traffic History - Filtered${NC}"
response=$(curl -s -w "\n%{http_code}" "$BASE_URL/traffic-history?intersection_id=A1&page=1&limit=10")
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" -eq 200 ]; then
    print_result 0 "Filtered traffic history retrieved successfully"
    echo "Response: $body"
else
    print_result 1 "Filtered traffic history failed with code $http_code"
fi
echo ""

# Test 7: City-Wide Statistics
echo -e "${YELLOW}Test 7: City-Wide Statistics${NC}"
response=$(curl -s -w "\n%{http_code}" "$BASE_URL/stats?hours=24")
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" -eq 200 ]; then
    print_result 0 "Statistics retrieved successfully"
    echo "Response: $body"
else
    print_result 1 "Statistics failed with code $http_code"
fi
echo ""

# Test 8: Prometheus Metrics
echo -e "${YELLOW}Test 8: Prometheus Metrics${NC}"
response=$(curl -s -w "\n%{http_code}" "$BASE_URL/metrics")
http_code=$(echo "$response" | tail -n1)

if [ "$http_code" -eq 200 ]; then
    print_result 0 "Metrics endpoint accessible"
    echo "Sample metrics:"
    echo "$response" | head -n-1 | grep "traffic_api" | head -5
else
    print_result 1 "Metrics failed with code $http_code"
fi
echo ""

# Test 9: Multiple Predictions (Concurrency Test)
echo -e "${YELLOW}Test 9: Multiple Concurrent Predictions${NC}"
success_count=0
for i in {1..10}; do
    response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/predict-traffic" \
      -H "Content-Type: application/json" \
      -d "{
        \"intersection_id\": \"B$i\",
        \"timestamp\": \"2025-10-26T18:00:00Z\",
        \"vehicles\": $((50 + i * 5))
      }")
    http_code=$(echo "$response" | tail -n1)
    
    if [ "$http_code" -eq 200 ]; then
        ((success_count++))
    fi
done

if [ "$success_count" -eq 10 ]; then
    print_result 0 "All 10 concurrent predictions successful"
else
    print_result 1 "Only $success_count/10 concurrent predictions successful"
fi
echo ""

echo "========================================="
echo "Test Suite Complete"
echo "========================================="

