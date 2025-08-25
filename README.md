# Thmanyah - Content Management & Discovery System

## Quick Start

### Prerequisites
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL
- Redis

### Setup & Run

1. **Start Infrastructure**
   ```bash
   docker-compose up -d
   ```

2. **Build & Run Services**
   ```bash
   # Build CMS
   go build -o bin/cms ./components/cms
   ./bin/cms &
   
   # Build Discovery
   go build -o bin/discovery ./components/discovery
   ./bin/discovery &
   ```

3. **Test APIs**
   ```bash
   # CMS API
   curl "http://localhost:8080/api/v1/cms/content?limit=5"
   curl "http://localhost:8080/api/v1/cms/content/search?limit=3"
   curl -X POST "http://localhost:8080/api/v1/cms/import/youtube"
   
   # Discovery API
   curl "http://localhost:8081/api/v1/discovery/search?limit=5"
   curl "http://localhost:8081/health"
   ```

## Kubernetes Deployment

### Prerequisites
- Minikube or Kubernetes cluster
- kubectl
- YouTube API key

### Deploy to Kubernetes

1. **Setup Cluster**
   ```bash
   minikube start 
   minikube addons enable ingress
   ```

2. **Configure Secrets**
   ```bash
   # Edit k8s/secrets.yaml with your YouTube API key
   kubectl apply -f k8s/secrets.yaml
   ```

3. **Deploy Infrastructure**
   ```bash
   kubectl apply -f k8s/redis.yaml
   kubectl apply -f k8s/postgres.yaml
   ```

4. **Deploy Applications**
   ```bash
   kubectl apply -f k8s/cms.yaml
   kubectl apply -f k8s/discovery.yaml
   kubectl apply -f k8s/ingress.yaml
   ```

5. **Access Services**
   ```bash
   # Port forwarding
   kubectl port-forward svc/cms 8080:8080 &
   kubectl port-forward svc/discovery 8081:8081 &
   
   # Test APIs (same commands as above)
   curl "http://localhost:8080/api/v1/cms/content?limit=5"
   curl "http://localhost:8081/api/v1/discovery/search?limit=5"
   ```


## Project Structure

```
Thmanyah/
├── components/           # Microservices
│   ├── cms/             # Content Management System (Port 8080)
│   │   ├── http/        # API handlers, routers, DTOs
│   │   ├── services/    # Business logic services
│   │   └── main.go      # CMS entry point
│   └── discovery/       # Discovery API (Port 8081)
│       ├── http/        # API handlers, routers, DTOs
│       ├── services/    # Discovery service with caching
│       └── main.go      # Discovery entry point
├── infrastructure/      # External integrations
│   ├── adapters/        # Database, cache, external API adapters
│   └── database/        # Database connection management
├── shared/              # Shared code
│   ├── config/          # Configuration management
│   ├── domain/          # Business domain models
│   └── ports/           # Interface definitions
├── k8s/                 # Kubernetes deployment manifests
├── docker-compose.yml   # Local development setup
└── go.mod              # Go module dependencies
```

## Architecture

- **CMS**: Handles content import, storage, and management
- **Discovery**: Public API with intelligent caching (8 replicas for scaling)
- **Communication**: Services communicate via HTTP APIs
- **Storage**: PostgreSQL for persistence, Redis for caching
- **External**: YouTube Data API integration

