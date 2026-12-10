.PHONY: fmt vet lint test examples race bench cover

fmt:
	gofmt -s -w .

vet:
	go vet ./...

lint:
	golangci-lint run ./...

test:
	go test ./...

examples:
	go test -run Example -v ./...

race:
	go test -race ./...

bench:
	go test -bench=. -benchmem ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out
