.PHONY: run seed test integration

run:
	go run ./cmd/api

seed:
	go run ./cmd/api seed

test:
	go test ./...

integration:
	go test -tags integration ./tests/integration
