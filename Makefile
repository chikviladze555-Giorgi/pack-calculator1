APP_NAME := pack-calculator
DOCKER_IMAGE := pack-calculator

.PHONY: all build test run clean frontend docker-build docker-run docker-compose

all: build

frontend:
	cd frontend && npm ci && npm run build

build: frontend
	go build -o $(APP_NAME) ./cmd/server

test:
	go test ./internal/... -v

run: build
	./$(APP_NAME)

clean:
	rm -f $(APP_NAME)
	rm -rf web/dist

docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	docker run --rm -p 8080:8080 $(DOCKER_IMAGE)

docker-compose:
	docker-compose up --build
