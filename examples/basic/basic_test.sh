#!/bin/bash
# Basic GET load test: 100 workers for 10 seconds
go-loadtest -url http://httpbin.org/get -concurrency 100 -duration 10s
