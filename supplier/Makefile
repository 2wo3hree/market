.PHONY: sup

sup:
	docker-compose down -v
	# docker system prune -f
	docker network create market_network || true
	docker-compose up

migrate:
	@echo "Running migrations with direct TCP connection..."
	@docker-compose run --rm migrator goose -dir /migrations postgres "host=supplier_db user=postgres password=postgres dbname=supplier sslmode=disable" up

test-connection:
	@docker-compose run --rm migrator pg_isready -h supplier_db -p 5432	