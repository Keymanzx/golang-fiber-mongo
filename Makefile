.PHONY: build run dev test clean

# Build the application
build:
	go build -o bin/app .

# Run the application
run: build
	./bin/app

# Run in development mode with hot reload (requires air)
dev:
	air

# Run tests
test:
	@mkdir -p src/result
	@echo "Running user API tests..." > src/result/test_output.txt
	@echo "=========================" >> src/result/test_output.txt
	@echo "Test execution started at: $$(date)" >> src/result/test_output.txt
	@echo "" >> src/result/test_output.txt
	go test -v ./src/tests/ 2>&1 | tee -a src/result/test_output.txt
	@echo "" >> src/result/test_output.txt
	@echo "Test execution completed at: $$(date)" >> src/result/test_output.txt
	@echo "=========================" >> src/result/test_output.txt
	@echo "✅ Test results saved to src/result/test_output.txt"

# Run user tests with detailed output
test-user:
	@echo "Running user module tests..." > src/result/test_output.txt
	@echo "================================" >> src/result/test_output.txt
	@echo "Test execution started at: $$(date)" >> src/result/test_output.txt
	@echo "" >> src/result/test_output.txt
	go test -v ./src/tests/ -run TestUser 2>&1 | tee -a src/result/test_output.txt
	@echo "" >> src/result/test_output.txt
	@echo "Test execution completed at: $$(date)" >> src/result/test_output.txt
	@echo "================================" >> src/result/test_output.txt

# Run user tests with coverage
test-user-coverage:
	@mkdir -p src/result
	go test -v -coverprofile=src/result/coverage.out ./src/tests/ -run TestUser
	go tool cover -html=src/result/coverage.out -o src/result/coverage.html
	@echo "Coverage report generated at src/result/coverage.html"

# Run user benchmarks
bench-user:
	@mkdir -p src/result
	@echo "Running user module benchmarks..." > src/result/benchmark_output.txt
	@echo "================================" >> src/result/benchmark_output.txt
	go test -bench=BenchmarkUser ./src/tests/ 2>&1 | tee -a src/result/benchmark_output.txt

# Clean build artifacts
clean:
	rm -rf bin/

# Install dependencies
deps:
	go mod tidy
	go mod download

# Format code
fmt:
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Create .env from example
env:
	cp .env.example .env

# Generate proto files
proto:
	@mkdir -p proto/user
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/user.proto
	@echo "✅ Proto files generated successfully"

# Test gRPC client
test-grpc:
	go run examples/grpc_client.go

# Install gRPC tools
install-grpc-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "✅ gRPC tools installed"