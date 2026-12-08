.PHONY: test day bench lint fmt clean
.DEFAULT_GOAL := test

test:
	go test -v -bench -count=1 ./test/...

# Run golangci-lint
lint:
	golangci-lint run

# Format all Go files
fmt:
	gofmt -s -w .

# Clear Go test cache (useful when re-timing solutions)
clean:
	go clean -testcache
