.PHONY: dev test sqlcg

dev:
	go run ./cmd

test:
	go vet ./...
	go test -race -cover ./...

sqlcg:
	sqlc generate
