# go install github.com/swaggo/swag/cmd/swag@latest
generate:
	swag init -g ./main.go

# go install github.com/4meepo/tagalign/cmd/tagalign@latest
format:
	tagalign -fix ./pkgs/domains

start:
	ENVIRONMENT=production \
	go run main.go

dev:
	swag init

	ENVIRONMENT=development \
	air main.go

build:
	CGO_ENABLED=0 \
  	GOOS=linux \
	go build -o ./dist/server

db-migrates:
	go run ./internal/cmd/db-migrates/main.go