start: fmt
	go run ./cmd/api/main.go

fmt:
	go fmt ./...

di-gen: fmt
	wire ./...