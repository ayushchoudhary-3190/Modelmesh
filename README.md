# ModelMesh — Distributed AI Inference Gateway

**ModelMesh** is a Go-based distributed AI inference gateway designed to manage and route inference requests across multiple model-server instances.

It provides a unified entry point for clients while abstracting the complexity of backend discovery, request routing, load balancing, and model-server communication.

The goal is to make inference infrastructure easier to manage, scale, and operate across multiple instances of different models.

## Key Objectives

- **Unified Inference Endpoint:** Provide clients with a single gateway endpoint instead of requiring direct connections to individual model servers.
- **Backend Management:** Maintain a registry of available model-server instances and their configurations.
- **Intelligent Request Routing:** Route incoming requests to an appropriate server instance based on the requested model.
- **Load Balancing:** Distribute inference traffic across multiple instances using configurable routing strategies.
- **Fault Tolerance:** Detect unavailable instances and prevent requests from being routed to unhealthy backends.
- **Concurrency Management:** Control the number of concurrent requests handled by individual backend instances.
- **Centralized Configuration:** Separate backend and routing configuration from the inference request-processing layer.

## Architecture

ModelMesh follows a separation-of-concerns approach, with a Go-based data plane responsible for inference traffic and a planned Java Spring Boot control plane for configuration and management.

### Data Plane — Go

The data plane mainly handles latency-sensitive inference traffic.

| Component | Responsibility |
|---|---|
| Gateway | Receives, validates, and processes client inference requests. |
| Router | Identifies suitable backend instances for the requested model. |
| Backend Registry | Maintains registered model-server instances and their configurations. |
| Load Balancer | Selects a backend using the configured routing strategy. |
| Proxy | Forwards inference requests to the selected model server and returns responses. |
| Health Checker | Monitors backend availability and health status. |
| Limiter | Manages request concurrency and traffic limits. |
| Metrics | Collects operational and performance metrics. |

### Control Plane — Java / Spring Boot

The planned control plane will provide centralized management functionality.

- User authentication and authorization.
- API key management.
- Backend registration and configuration.
- Routing policy configuration.
- Persistent configuration storage using PostgreSQL.

The control plane will manage configuration, while the Go data plane will execute routing decisions and process inference requests.

## Request Lifecycle

The intended inference request flow is:

```text
                 Client
                   |
                   v
             ModelMesh Gateway
                   |
                   v
                Router
                   |
                   v
            Backend Registry
                   |
                   v
             Load Balancer
                   |
                   v
           Selected Model Server
                   |
                   v
                 Proxy
                   |
                   v
           Model Server Response
                   |
                   v
             Gateway Response
                   |
                   v
                 Client
```

A client specifies the model it wants to use. ModelMesh discovers eligible instances hosting that model, selects an appropriate backend, forwards the request, and returns the corresponding response to the originating client.

Each incoming request maintains its own request-response lifecycle, allowing multiple users to make concurrent inference requests without mixing their responses.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Inference gateway and data plane |
| Java | Control plane |
| Spring Boot | Management APIs and authentication |
| PostgreSQL | Persistent configuration and metadata |
| HTTP | Client-to-gateway and gateway-to-model communication |
| Docker | Containerization and deployment |
| Prometheus | Planned metrics collection |

## Current Implementation

### Implemented

- Backend data model and validation.
- Backend registry interface.
- Thread-safe in-memory backend registry.
- Backend registration and duplicate detection.
- Backend lookup by ID and model name.
- Backend listing, updating, and removal.
- Synchronization using Go mutexes and read-write locks.

### Planned Development

- [ ] Inference gateway HTTP handler.
- [ ] Request validation and context management.
- [ ] Backend routing and Round Robin load balancing.
- [ ] HTTP reverse proxy for model-server communication.
- [ ] Multiple model-server instances.
- [ ] Backend health monitoring and health-aware routing.
- [ ] Request timeouts and cancellation.
- [ ] Concurrency limits and backpressure.
- [ ] Least Connections routing strategy.
- [ ] Authentication and API key validation.
- [ ] Java Spring Boot control plane.
- [ ] PostgreSQL-backed configuration persistence.
- [ ] Prometheus metrics and performance monitoring.
- [ ] Docker-based deployment and integration testing.

## Design Principles

- **Separation of Concerns:** Keep request handling, backend discovery, routing, and proxy communication independent.
- **Concurrency Safety:** Protect shared runtime state and support concurrent inference requests.
- **Low Overhead:** Avoid unnecessary network calls and database queries in the inference request path.
- **Extensibility:** Allow additional routing strategies and backend-management capabilities without tightly coupling them to the gateway.
- **Fault Tolerance:** Design for backend failures, timeouts, and changing server availability.

## Project Goal

The long-term objective is to build a lightweight distributed inference gateway capable of managing traffic across multiple model-server instances, providing reliable request routing, concurrency management, and centralized backend configuration.

ModelMesh focuses on the infrastructure surrounding model inference — not model training, RAG pipelines, or AI application development.
