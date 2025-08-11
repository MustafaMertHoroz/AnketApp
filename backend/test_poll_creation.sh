#!/bin/bash

# Test poll creation endpoint
echo "Testing poll creation endpoint..."

# Test with minimal valid data
curl -X POST http://localhost:8080/api/v1/polls \
  -H "Content-Type: application/json" \
  -H "X-Username: asd" \
  -d '{
    "question": "Test poll question?",
    "options": ["Option 1", "Option 2"],
    "is_private": false
  }' \
  -w "\nHTTP Status: %{http_code}\n" \
  -v

echo -e "\n\nTesting with image_url..."

# Test with image URL
curl -X POST http://localhost:8080/api/v1/polls \
  -H "Content-Type: application/json" \
  -H "X-Username: asd" \
  -d '{
    "question": "Test poll with image?",
    "options": ["Yes", "No"],
    "image_url": "/uploads/polls/test.jpg",
    "is_private": false
  }' \
  -w "\nHTTP Status: %{http_code}\n" \
  -v