#!/bin/bash

# Test private poll creation
echo "Testing private poll creation..."

curl -X POST http://localhost:8080/api/v1/polls \
  -H "Content-Type: application/json" \
  -H "X-Username: asd" \
  -d '{
    "question": "This is a private poll?",
    "options": ["Definitely", "Maybe", "No"],
    "is_private": true
  }' \
  -w "\nHTTP Status: %{http_code}\n" | python3 -m json.tool 2>/dev/null || cat