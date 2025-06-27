.PHONY: sup

sup:
	docker-compose down -v
	docker system prune -f
	docker network create market_network || true
	docker-compose up