# Company Management Service

A robust Go-based microservice for managing Company records, built with Domain-Driven Design (DDD) principles and Clean Architecture.

## Features
- **DDD Implementation**: Encapsulated domain models with strict validation.
- **REST API**: Create, Read, Update (Patch), and Delete companies.
- **JWT Auth**: Mutation endpoints (POST, PATCH, DELETE) are protected via HS256.
- **Event Streaming**: Kafka integration for real-time `CompanyCreated`, `Updated`, and `Deleted` events.
- **PostgreSQL**: Reliable persistence with unique constraints and enum types.
- **Resiliency**: Context propagation with timeouts and graceful shutdown.

## Tech Stack
- **Language**: Go 1.25
- **Database**: PostgreSQL 15
- **Messaging**: Kafka (via Segmentio/kafka-go)
- **Config**: Viper (YAML + ENV overrides)
- **Containerization**: Docker & Docker Compose

---

## Getting Started

### Prerequisites
- [Docker](https://www.docker.com/get-started) and [Docker Compose](https://docs.docker.com/compose/install/)
- [Go 1.25+](https://go.dev/dl/) (for local development)

### Quick Start (Docker)
The easiest way to run the entire stack (App, DB, Kafka) is using Docker Compose:

1. Clone the repository: 
```bash
git clone <repo-url>
cd xm-company-service
```
2. Start docker on your machine
3. Build and start the stack:
```
docker-compose up --build
```

The API will be available at `http://localhost:8080`.

### Local Development
1. **Infrastructure**: Start only the dependencies:
```shell script
docker-compose up db kafka zookeeper
```

2. **Configuration**: Update `config.yaml` with your local credentials if they differ from defaults.
3. **Run**:
```shell script
go run cmd/server/main.go
```

---

## API Documentation

### Authentication
Include the JWT in the header for write operations:
`Authorization: Bearer <your_token>`

### Endpoints
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/companies` | Yes | Create a new company |
| `GET` | `/companies/{id}` | No | Get company by UUID |
| `PATCH` | `/companies/{id}` | Yes | Partially update a company |
| `DELETE` | `/companies/{id}` | Yes | Delete a company |

### Example Payload (POST)
```json
{
  "name": "Tech Corp",
  "description": "Innovative software solutions",
  "amount_of_employees": 150,
  "registered": true,
  "type": "Corporations"
}
```

Test manually with [Postman](https://www.postman.com/) or [Insomnia](https://insomnia.rest/).

Import config from `postman_collection.json` file to get started.


### Tips for testing:
1. **POST**: After running the "Create Company" request, copy the `id` from the response and paste it into the Collection Variable `companyId` so the other requests work immediately.
2. **JWT**: Use a site like [jwt.io](https://jwt.io) to generate a token using the `HS256` algorithm and the `jwt_secret` from your `config.yaml`.
3. **Kafka**: You can verify events are being sent by exec-ing into the kafka container:
   `docker exec -it <kafka_container_id> kafka-console-consumer --bootstrap-server localhost:9092 --topic company-events --from-beginning`

---

## Architecture Overview
- `cmd/server/`: Application entry point and dependency injection.
- `internal/domain/`: Pure business logic and entity definitions.
- `internal/service/`: Orchestration layer (business rules, repository calls, event emitting).
- `internal/repository/`: Data persistence implementation (PostgreSQL).
- `internal/transport/rest/`: HTTP handlers, DTOs, and middleware.
- `internal/transport/stream/`: Kafka producer implementation.
- `migrations/`: SQL schema and initialization scripts.

## Testing & Linting
```shell script
# Run unit tests
go test ./...

# Run linter (requires golangci-lint)
golangci-lint run
```

