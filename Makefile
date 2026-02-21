all:
	@echo "db-up        : Start Docker database" 
	@echo "db-down      : Stop Docker database" 
	@echo "build        : Compile Go backend" 
	@echo "run          : Run compiled backend binary"
	@echo "migration    : Create backend migrations. Usage example: make migration add-user-table"
	@echo "migrate-up   : Run backend migration up"
	@echo "migrate-down : Run backend migration down"
	@echo "test         : Run Go backend tests"
	@echo "fclean       : Remove compiled backend binary"

db-up:
	docker compose up -d

db-down:
	docker compose down

build:
	cd src &&  go build -o ../bin/ecom ./cmd

# Usage example: make migration add-user-table
migration:
	cd src && ./migrate create -ext sql -dir ./cmd/migrate/migrations $(filter-out $@,$(MAKECMDGOALS))

migrate-up:
	cd src && go run cmd/migrate/main.go up

migrate-down:
	cd src && go run cmd/migrate/main.go down

run:
	./bin/ecom

test:
	cd src && go test -v ./...

fclean:
	rm ./bin/ecom
