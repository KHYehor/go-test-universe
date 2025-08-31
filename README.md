<h1> How to start </h1>

All services are packed into docker-compose.
```bash
docker-compose up --build
```

To run unit tests
```bash
go test ./...
```

To call endpoints, you can use a prepared postman collection named `GoTest.postman_collection.json`.

Main app host: `localhost:8080`

Prometheus host: `localhost:9090`
1. CreatedProduct counter-metric - products_created_total
2. DeletedProduct counter-metric - products_deleted_total

Pgsql host: `localhost:5432`
Some pre-inited data already defined.


