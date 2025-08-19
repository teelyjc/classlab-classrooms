domains = assignments auth classrooms invitations lessons sessions submissions users

start:
	ENVIRONMENT=production \
	go run main.go

dev:
	# ~/go/bin/swag init

	ENVIRONMENT=development \
	~/go/bin/air main.go

build:
	CGO_ENABLED=0 \
  	GOOS=linux \
	go build -o ./dist/server

db-migrates:
	go run ./internal/cmd/db-migrates/main.go

# go install github.com/swaggo/swag/cmd/swag@latest
generate:
	swag init -g ./main.go

# go install github.com/4meepo/tagalign/cmd/tagalign@latest
format:
	tagalign -fix ./pkgs/domains

gen-mocks:
	for domain in $(domains); do \
		echo "Generating mock-up for $$domain"; \
		mockgen \
			-source=./pkgs/domains/$$domain.go \
			-destination=./tests/mocks/$$domain.go \
			-package=mocks; \
	done
