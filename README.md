# 🚀 Market Flow System v2

<p align="center">
  <img src="https://img.shields.io/badge/Architecture-Microservices-orange?style=for-the-badge" alt="Architecture">
  <img src="https://img.shields.io/badge/Language-Go-blue?style=for-the-badge&logo=go" alt="Language">
  <img src="https://img.shields.io/badge/Protocols-gRPC%20%26%20REST-green?style=for-the-badge" alt="Protocols">
  <img src="https://img.shields.io/badge/Database-PostgreSQL-336791?style=for-the-badge&logo=postgresql" alt="Database">
</p>

---

## 🌟 Introduction

**Market Flow System v2** is a professional-grade microservices ecosystem designed for modern e-commerce. Built with a focus on high availability, strict typing via gRPC, and seamless scalability, this system handles everything from product catalogs to complex order processing and notifications.

## ✨ Key Features

- **⚡ High Performance**: Low-latency internal communication using gRPC.
- **🔌 API Gateway**: Unified entry point for external clients with gRPC-Gateway (REST support).
- **🛡️ Secure Auth**: Dedicated authentication and identity management service.
- **📦 Distributed Catalog**: Efficient product and category management with PostgreSQL.
- **🔔 Real-time Notifications**: Multi-channel notification system for user engagement.
- **🏗️ Dockerized**: Fully containerized environment for consistent deployment.
- **📜 Auto-generated Docs**: Integrated Swagger/OpenAPI documentation.

---

## 🏗 System Architecture

The system utilizes a **Hexagonal Architecture** within services and a **Choreography/Orchestration** pattern for inter-service communication.

```mermaid
graph TD
    Client[Web/Mobile Client] -->|REST/JSON| Gateway[HTTP-API Gateway]
    Gateway -->|gRPC| Auth[Auth Service]
    Gateway -->|gRPC| Catalog[Catalog Service]
    Gateway -->|gRPC| Orders[Orders Service]
    Gateway -->|gRPC| Store[Store Service]
    
    Catalog --> DB1[(PostgreSQL)]
    Orders --> DB2[(PostgreSQL)]
    
    Orders -.->|Events| PubSub[Pub/Sub Service]
    PubSub -.-> Notification[Notification Service]
```

---

## 🛠 Tech Stack

| Component | Technology |
| :--- | :--- |
| **Backend** | [Go (Golang)](https://go.dev/) |
| **Inter-service** | [gRPC](https://grpc.io/) & [Protobuf](https://developers.google.com/protocol-buffers) |
| **API Gateway** | [gRPC-Gateway](https://github.com/grpc-ecosystem/grpc-gateway) |
| **Persistence** | [PostgreSQL 15](https://www.postgresql.org/) |
| **Migrations** | [Goose](https://github.com/pressly/goose) |
| **DevOps** | [Docker](https://www.docker.com/), [Docker Compose](https://docs.docker.com/compose/) |

---

## 🚦 Getting Started

### 1️⃣ Prerequisites
- **Go** (1.21+)
- **Docker & Docker Compose**
- **Git** (configured with SSH for Kata Academy)

### 2️⃣ Installation
```bash
# Clone the repository
git clone ssh://git@studentgit.kata.academy/o.mukhamadullina/market_system_2.git
cd market_system_2

# Create the shared network
docker network create market_network
```

### 3️⃣ Running Services
To start the system, launch the services in the following order:
1. **Infrastructure**: `catalog`, `auth`, `orders`, `store`, `supplier`, `warehouse`
2. **Support**: `payment`, `pubsub`, `notification`
3. **Gateway**: `httpapi`

Example for one service:
```bash
cd catalog
docker compose up -d --build
```

---

## 📖 API & Development

### 🔗 Useful Links
- **Swagger Documentation**: [http://127.0.0.1:8080/swagger/index.html](http://127.0.0.1:8080/swagger/index.html)
- **Local Testing**: Explore `.http` files in the `/requests` folder.

### 🔨 Development Commands
**Generate gRPC Code:**
```bash
cd tools/pkg
protoc -I . catalog/catalog.proto --go_out=./gen --go-grpc_out=./gen
```

**Generate Swagger:**
```bash
cd httpapi
make swagger-gw
```

---

## 📂 Project Structure

```bash
.
├── auth/           # Identity & Permissions
├── catalog/        # Products, Categories & Inventory
├── httpapi/        # REST API Gateway
├── orders/         # Order Lifecycle Management
├── payment/        # Payment Integrations
├── pubsub/         # Event-driven Messaging
├── requests/       # Pre-configured API tests
└── tools/          # Proto definitions & Shared utils
```

---

<p align="center">
  Developed as part of the <b>Market Flow Ecosystem</b>.
  <br>
  <sub>"Building the future of e-commerce, one microservice at a time."</sub>
</p>
