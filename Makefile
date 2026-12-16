.PHONY: build start

build:
	go build -o bin/dcash ./cmd/dcash

start:
	docker compose up --build -d