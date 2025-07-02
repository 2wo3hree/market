export DOCKER_BUILDKIT=1

ifeq ($(BINARY_PATH),)
BINARY_PATH := dist
endif

.DEFAULT_GOAL := help

.PHONY: help build format clean lint dep fmt swagger-gw

help: ## Display this help screen.
	@echo "Makefile available targets:"
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  * \033[36m%-15s\033[0m %s\n", $$1, $$2}'

# test: ## Test the application localy.
# 	@echo "Testing application:"
# 	@CGO_ENABLED=1 go test ./...

test: ## Run tests
	go test ./...

dep: ## Download the dependencies.
	@echo "Downloading dependencies..."
	@go mod download

# clean: ## Clean build directory.
# 	@echo "Cleaning build directory..."
# 	@rm -f ./${BINARY_PATH}/*
# 	@rmdir ./${BINARY_PATH}

clean: ## Clean up
	docker-compose down
	rm -f main

format: ## Format code.
	@go fmt ./...

lint: format ## Lint code.
	@go vet ./...


### build services
# build:cmd/api/*.go
# 	CGO_ENABLED=0 GO111MODULE=on go build -v ${LDFLAGS} -o ${BINARY_PATH}/cmd cmd/api/*.go
build: ## Build the client
	docker-compose build

# run:build
# 	${BINARY_PATH}/api

run: ## Build and run the http-api client
	docker-compose up --build

swagger-gw:
	swag init -o ./swagger -d internal/server,internal/dto,internal/server/handlers,internal,../tools/pkg/httptools -g server.go

sup:
	mkdir -p ./data/postgres
	sudo chown -R $$USER:$$USER ./data
	sudo chmod -R 755 ./data
	docker-compose down -v
	docker system prune -f
	docker network create market_network || true
	docker-compose up