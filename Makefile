.PHONY: run test vet migrate-list migrate-status migrate-up migrate-up-to migrate-down migrate-down-to migrate-new

run:
	go run ./cmd/api

vet:
	go vet ./...

test:
	go test -race -v ./...

# Usage: make migrate-list  OR  make migrate-list Q=pgcrypto
migrate-list:
	go run ./cmd/migrate -action=list -search="$(Q)"

migrate-status:
	go run ./cmd/migrate -action=status

migrate-up:
	go run ./cmd/migrate -action=up

# Usage: make migrate-up-to V=1
migrate-up-to:
	go run ./cmd/migrate -action=up-to -target=$(V)

migrate-down:
	go run ./cmd/migrate -action=down

# Usage: make migrate-down-to V=0
migrate-down-to:
	go run ./cmd/migrate -action=down-to -target=$(V)

# Usage: make migrate-new NAME=create_users
migrate-new:
	go run ./cmd/migrate -action=new -name="$(NAME)"
