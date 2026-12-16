.PHONY: build start clean

build:
	go build -o bin/dcash ./cmd/dcash

start:
	docker compose up --build -d

clean:
	docker compose down
	docker system prune -f -a