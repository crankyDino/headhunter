.PHONY: test test-api test-web test-workers lint lint-api generate

test: test-api test-web test-workers

test-api:
	cd api && go test ./...

test-web:
	cd web && bun test

test-workers:
	cd workers && bun test

lint: lint-api
	cd web && bun run lint
	cd workers && bun run lint

lint-api:
	cd api && golangci-lint run ./...

generate:
	cd api && sqlc generate
