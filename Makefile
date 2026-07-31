.PHONY: build run test clean docker-build docker-run migrate

build:
	go build -o bin/main ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t gta5-exchange .

docker-run:
	docker run -p 8080:8080 --env-file .env gta5-exchange

migrate:
	docker exec -i gta5_postgres psql -U gta5user -d gta5exchange < migrations/001_init.sql
	docker exec -i gta5_postgres psql -U gta5user -d gta5exchange < migrations/002_payments.sql