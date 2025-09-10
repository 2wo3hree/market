# Supplier server

Supplier is a simple server, which utilizes Kafka connection to the order services.

### Run:

- Type this command from **market_system_2/supplier** directory: 

```bash
make sup
```

### Ports:

- Kafka runs on port **9092**

- PostgreSQL runs on port **15442** (external), **5432** (internal)

- Supplier runs on port **9542**

### PostgreSQL:

- Verify connection:

```bash
docker exec -it supplier_db psql -U postgres -d supplier
```

### Quick cleaning:

- To clean your docker system and dis gain space back use:

```bash
docker-compose down -v
docker system prune -f
docker network create market_network
docker-compose up
```

~Happy coding, colleagues!~
