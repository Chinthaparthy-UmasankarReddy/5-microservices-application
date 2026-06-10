
# 🛒 Production-Grade Retail Microservices Platform (Local Simulation)

Welcome to the local development, orchestration, and testing sandbox for the Retail Microservices Platform. This repository simulates a high-throughput, secure cloud-native architecture. Verifying configurations within this localized environment ensures deterministic behavior before moving workloads into an Amazon EKS cluster using GitOps (ArgoCD).

---

## 🏗️ Architecture Blueprint & Port Mapping

The application consists of a decoupled static frontend acting as a reverse-proxy gateway, backed by polyglot microservices communicating across an isolated container network fabric.

| Container Name | Service Subdirectory | Language / Runtime | Internal Port | External Host Port | Function / Responsibility |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`retail-ui-service`** | `frontend-service` | Nginx / Static HTML | `80` | `8081` | Serves interface assets & proxies API lanes cleanly. |
| **`login-service-pod`** | `login-service` | Node.js / TypeScript | `8080` | `8080` | Handles user registrations and issues stateless JWT tokens. |
| **`catalog-service-pod`** | `catalog-service` | Go (Golang) | `8082` | `8082` | Streams safe product metadata sets out of PostgreSQL. |
| **`cards-service-pod`** | `cards-service` | Node.js / TypeScript | `8083` | `8083` | Secures payment data using Authenticated AES-256-GCM. |
| **`orders-service-pod`** | `orders-service` | Java 17 / Spring Boot 3 | `8084` | `8084` | Coordinates atomic checkout database ledger updates. |
| **`payment-service-pod`** | `payment-service` | Go (Golang) | `8085` | `8085` | Dispatches cryptographic receipt clearances with 18% GST. |
| **`retail-database-prod`**| `initdb` (volume) | PostgreSQL 16 Alpine | `5432` | `5432` | High-performance relational backend storage engine. |

---

## 🛠️ Prerequisites & Local Setup

Ensure the following system tools are installed on your host system machine (Windows 11 with WSL2 Ubuntu preferred):

1. **Docker Desktop** (Engine v25+, Compose v2.20+)
2. **Go Compiler** (v1.22+) - *For local go mod adjustments*
3. **Node.js & NPM** (v20+) - *For TypeScript validation setups*
4. **Java Development Kit (JDK 17)** & **Maven 3.9+** - *For checking Spring source trees*

### Directory Verification
Before executing builds, verify your file paths line up exactly with this tree map:
```text
5-retail-app-source/
├── docker-compose.yml
├── initdb/
│   └── 01-schema.sql
├── frontend-service/
│   ├── default.conf
│   └── index.html
├── login-service/
├── cards-service/
├── catalog-service/
├── orders-service/
└── payment-service/

```

---

## 🚀 Step-by-Step Execution Guide

### 1. Initialize Relational Schema Parameters

The PostgreSQL container automatically runs files mounted inside `/docker-entrypoint-initdb.d` only on initial container assembly. Ensure `initdb/01-schema.sql` contains the standard tracking definitions:

```bash
mkdir -p initdb

```

### 2. Launch the Orchestrated Environment Stack

Run this block inside the repository root directory to purge any corrupt state layers, compute fresh image dependencies, and spin up the internal network fabric:

```bash
# Force down any dangling nodes and scrub volume blocks cleanly
docker compose down -v

# Boot all polyglot microservice pods in decoupled background mode
docker compose up -d --build

```

### 3. Verify System Component Readiness

Confirm that all 7 containers are fully initialized and tracking as `Up`:

```bash
docker compose ps

```

---

## 🧪 Comprehensive API & Integration Testing Matrix

### Phase A: Infrastructure Verification Probes

Validate individual listener health checks natively by firing curl requests from your command line terminal:

* **Node.js Auth Probe Check:**
```bash
curl -s http://localhost:8080/healthz

```


* **Go Catalog Status Check:**
```bash
curl -s http://localhost:8082/healthz

```


* **Node.js Cryptographic Tokenizer Check:**
```bash
curl -s http://localhost:8083/healthz

```


* **Spring Boot Atomic Core Check:**
```bash
curl -s http://localhost:8084/healthz

```


* **Go Payments Financial Clearing Check:**
```bash
curl -s http://localhost:8085/healthz

```



---

### Phase B: Full Transaction Functional Testing Walkthrough

To verify the integration, open your browser, hit the presentation gateway endpoint, and follow this user journey:

1. **Launch Storefront UI Portal:** Navigate to `http://localhost:8081`.
2. **Access Security Verification Profile:** Head to the **Profile** tab block area, complete the structural form inputs, and register a fresh profile. This tests the frontend reverse-proxy routing to the Node.js login API, triggers irreversible password hashing, and issues your session JSON Web Token (JWT).
3. **Query Active Stock Ledgers:** Hit the **Store** catalog inventory view grid. This forces the Go service to query your initialized database records and pass product vectors back across your screens safely.
4. **Secure Asset Tokenization Checkout:** Add assets to your checkout cart, proceed to the checkout pane, and type in simulated card digits. The frontend pulls these properties, securely transfers them to the cards pod for encryption, applies regional accounting tax metrics (18% GST), blocks double-allocation database faults, and drops a finalized tracking verification message.

---

## 📋 Operational Observability and Troubleshooting Commands

### Stream Real-Time Logging Pipelines

If a service behaves unexpectedly or fails to load, inspect its stdout structured tracking arrays instantly:

```bash
# View combined live trace records from all containers concurrently
docker compose logs -f

# Isolate telemetry output streams matching specific service nodes
docker compose logs -f cards-service
docker compose logs -f orders-service

```

### Direct Database CLI Handshake Inspection

If your Go catalog service signals it cannot pull items because tables are missing, drop directly into the running engine database to audit your tables:

```bash
docker exec -it retail-database-prod psql -U umasankar_admin -d retail_storefront -c "\dt;"

```

---

## ☁️ Next Step: The Cloud Migration Framework

Once this local integration verification phase returns entirely green on your machine, your image code is officially certified for public deployment!

To transfer this layout to AWS EKS:

1. Log into your remote repository registry using `docker login`.
2. Tag and push these verified system builds directly into DockerHub.
3. Access your structural Kubernetes deployment yaml blueprints to configure your ArgoCD sync trees.

```

---

Now you have a complete, enterprise-ready testing guide saved right inside your project folder. 

Whenever you are ready to stop the local test containers and move this configuration into production by writing the **Production Kubernetes Manifests (Deployments, Services, ConfigMaps, and Ingress routing for EKS)**, just say the word!

```