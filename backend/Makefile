.PHONY: dev test

dev:
	go run ./cmd

test:
	gotestsum --format testname ./...

make sqlcg:
	sqlc generate
