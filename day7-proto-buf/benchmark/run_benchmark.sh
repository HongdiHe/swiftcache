#!/bin/bash

# GeeCache HTTP Benchmark Script
# This script runs various benchmark tests against the GeeCache HTTP API

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
URL="http://localhost:9999/api?key=Tom"
CONCURRENCY=10
REQUESTS=1000

# Function to print colored output
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# Function to check if server is running
check_server() {
    if ! curl -s "$URL" > /dev/null 2>&1; then
        print_error "Server is not running at $URL"
        print_info "Please start the server first:"
        print_info "  Terminal 1: go run main.go -port=8001"
        print_info "  Terminal 2: go run main.go -port=8002"
        print_info "  Terminal 3: go run main.go -port=8003 -api=1"
        exit 1
    fi
    print_info "Server is running"
}

# Function to run Go benchmark
run_go_benchmark() {
    print_info "Running Go HTTP benchmark..."
    go run http_benchmark.go -url="$URL" -c=$CONCURRENCY -n=$REQUESTS
}

# Function to run unit benchmarks
run_unit_benchmarks() {
    print_info "Running unit benchmarks..."
    cd ../geecache

    echo ""
    print_info "LRU Cache Benchmarks:"
    go test -bench=. -benchmem ./lru/

    echo ""
    print_info "GeeCache Group Benchmarks:"
    go test -bench=BenchmarkGet -benchmem -run=^$

    echo ""
    print_info "Concurrent Benchmarks:"
    go test -bench=BenchmarkConcurrent -benchmem -run=^$

    cd ../benchmark
}

# Function to run with different concurrency levels
run_concurrency_test() {
    print_info "Running concurrency test with different levels..."

    for c in 1 10 50 100 200; do
        echo ""
        print_info "Testing with concurrency: $c"
        go run http_benchmark.go -url="$URL" -c=$c -n=1000
        sleep 1
    done
}

# Function to run stress test
run_stress_test() {
    print_info "Running stress test (10000 requests, 100 concurrent)..."
    go run http_benchmark.go -url="$URL" -c=100 -n=10000
}

# Main menu
show_menu() {
    echo ""
    echo "========================================="
    echo "  GeeCache Benchmark Tool"
    echo "========================================="
    echo "1. Quick benchmark (default settings)"
    echo "2. Unit benchmarks (LRU, Group, Concurrent)"
    echo "3. Concurrency test (various levels)"
    echo "4. Stress test (10000 requests)"
    echo "5. Custom benchmark"
    echo "6. Run all benchmarks"
    echo "0. Exit"
    echo "========================================="
}

run_custom_benchmark() {
    read -p "Enter URL (default: $URL): " input_url
    if [ -n "$input_url" ]; then
        URL=$input_url
    fi

    read -p "Enter concurrency (default: $CONCURRENCY): " input_c
    if [ -n "$input_c" ]; then
        CONCURRENCY=$input_c
    fi

    read -p "Enter total requests (default: $REQUESTS): " input_n
    if [ -n "$input_n" ]; then
        REQUESTS=$input_n
    fi

    run_go_benchmark
}

run_all_benchmarks() {
    print_info "Running all benchmarks..."
    run_unit_benchmarks
    echo ""
    check_server
    run_go_benchmark
    run_concurrency_test
}

# Main script
main() {
    cd "$(dirname "$0")"

    if [ $# -eq 0 ]; then
        # Interactive mode
        while true; do
            show_menu
            read -p "Enter your choice: " choice

            case $choice in
                1)
                    check_server
                    run_go_benchmark
                    ;;
                2)
                    run_unit_benchmarks
                    ;;
                3)
                    check_server
                    run_concurrency_test
                    ;;
                4)
                    check_server
                    run_stress_test
                    ;;
                5)
                    run_custom_benchmark
                    ;;
                6)
                    run_all_benchmarks
                    ;;
                0)
                    print_info "Goodbye!"
                    exit 0
                    ;;
                *)
                    print_error "Invalid choice"
                    ;;
            esac
        done
    else
        # Command line mode
        case "$1" in
            quick)
                check_server
                run_go_benchmark
                ;;
            unit)
                run_unit_benchmarks
                ;;
            concurrency)
                check_server
                run_concurrency_test
                ;;
            stress)
                check_server
                run_stress_test
                ;;
            all)
                run_all_benchmarks
                ;;
            *)
                print_error "Unknown command: $1"
                echo "Usage: $0 [quick|unit|concurrency|stress|all]"
                exit 1
                ;;
        esac
    fi
}

main "$@"
