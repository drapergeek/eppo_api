.PHONY: generate test lint clean examples

# Generate client from OpenAPI spec
generate:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen \
		-config oapi-codegen.yaml \
		eppo-api-swagger.json

# Run tests
test:
	go test -v -race -coverprofile=coverage.txt ./...

# Run linter
lint:
	go vet ./...
	go fmt ./...

# Build all examples
examples:
	@echo "Building examples..."
	@for dir in examples/*/; do \
		echo "Building $$dir..."; \
		(cd $$dir && go build -o main .) || exit 1; \
	done

# Clean generated files and build artifacts
clean:
	rm -f coverage.txt coverage.html
	find examples -name "main" -type f -delete
