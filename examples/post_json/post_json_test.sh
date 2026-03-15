#!/bin/bash
# POST JSON load test: 50 workers, 5000 total requests
go-loadtest \
  -url http://httpbin.org/post \
  -method POST \
  -body '{"username": "loadtest", "action": "benchmark"}' \
  -header "Content-Type: application/json" \
  -header "X-Request-ID: test-123" \
  -concurrency 50 \
  -requests 5000
