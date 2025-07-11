#!/bin/bash
docker-compose run --rm migrator pg_isready -h supplier_db -p 5432

docker-compose run --rm migrator psql "host=supplier_db user=postgres password=postgres dbname=supplier" -c "SELECT 1"