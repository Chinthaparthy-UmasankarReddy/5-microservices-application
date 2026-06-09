
# 🛒 5-Tier Retail Microservices Platform (Application Source)

Welcome to the core application source code repository for the 5-Tier Retail Microservices Platform. This repository contains the independent backend service engines designed to simulate a high-throughput e-commerce platform. The entire architecture is built using cloud-native patterns and deployed seamlessly onto Amazon EKS via GitOps methodologies.

---

## 🏗️ Architecture Architecture Overview

The system consists of 5 standalone, headless microservices communicating asynchronously over an internal cluster mesh. Every service is built on a **Node.js runtime engine** and optimized using **TypeScript** or bundled via **`esbuild`** for maximum execution speed.


```

```
              ┌─────────────────┐
              │  login-service  │ <── [Entry Gateway / Port 8081]
              └────────┬────────┘
                       │
     ┌─────────────────┼─────────────────┐
     ▼                 ▼                 ▼

```

┌─────────────────┐ ┌───────────────┐ ┌─────────────────┐
│ catalog-service │ │ cards-service │ │ orders-service  │
│   [Port 8082]   │ │  [Port 8083]  │ │   [Port 8084]   │
└─────────────────┘ └───────────────┘ └────────┬────────┘
▼
┌─────────────────┐
│ payment-service │
│   [Port 8085]   │
└─────────────────┘

```

### Microservice Directory Matrix
* **`login-service`**: Authentication gateway tracking customer login configurations.
* **`catalog-service`**: Handles item inventories, product listings, and retail store details.
* **`cards-service`**: High-performance TypeScript session engine managing customer payment profiles.
* **`orders-service`**: Orchestrates transaction processing and shopping cart configurations.
* **`payment-service`**: Interfaces with transaction clearings and billing validation states.

---

## 🔌 Container Network Matrix (Ports Layout)

> ⚠️ **Critical Architectural Rule:** Inside the Docker container execution plane, **every single microservice runs internally on port `8080`**. 

The separation of services is controlled externally using Kubernetes `Service` definitions mapping unique external cluster ports to internal target containers:

| Microservice Component | Internal Container Port | Outer Cluster Service Port | Local Port-Forward Target |
| :--- | :--- | :--- | :--- |
| **login-service** | `8080` | `8081` | `localhost:8081` ──> `8080` |
| **catalog-service** | `8080` | `8082` | `localhost:8082` ──> `8080` |
| **cards-service** | `8080` | `8083` | `localhost:8083` ──> `8080` |
| **orders-service** | `8080` | `8084` | `localhost:8084` ──> `8080` |
| **payment-service** | `8080` | `8085` | `localhost:8085` ──> `8080` |

---

## 🛠️ Step-by-Step Local Compilation & Build Instructions

Because parts of this microservices ecosystem use custom TypeScript constructs (such as strict `interface` models), standard Node runtimes will reject them out of the box. Follow this production compilation strategy using **Multi-Stage Dockerfiles** and **`esbuild`** to build the artifact layers without caching defects.

### 1. Ensure `esbuild` Compilation Structure
Verify that your target microservice contains the following compiler tracking configuration inside its local `package.json` to bypass strict type mismatches:

```json
"scripts": {
  "build": "esbuild src/index.ts --bundle --platform=node --target=node20 --outfile=dist/index.js",
  "start": "node dist/index.js"
}

```

### 2. Multi-Stage Dockerfile Execution Blueprint

Every service leverages a secure multi-stage pipeline. The code is compiled inside an isolated builder stage, and only the lightweight compiled assets are pushed to production to save node memory:

```dockerfile
# --- Build Stage ---
FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build 

# --- Run Stage ---
FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install --production
COPY --from=builder /app/dist ./dist
EXPOSE 8080
CMD ["node", "dist/index.js"]

```

### 3. Build, Tag, and Push Routine

Navigate directly to the specific microservice folder directory (e.g., `cards-service/`) and run these terminal commands sequentially to sync your runtime code straight to Docker Hub:

```powershell
# Step A: Force a clean, non-cached container layout build
docker build --no-cache -t 5-retail-app-source-cards-service:latest .

# Step B: Tag the artifact configuration with your public Docker Hub registry name
docker tag 5-retail-app-source-cards-service:latest umasankar33/5-retail-app-source-cards-service:latest

# Step C: Ship the container layer to the registry
docker push umasankar33/5-retail-app-source-cards-service:latest

# Step D: Instruct Amazon EKS to instantly drop the old pod cache and pull the updated engine
kubectl rollout restart deployment cards-service -n production

```

---

## 🚀 Step-by-Step Verification & Application Testing Guide

Because this architecture runs safely hidden inside a private AWS VPC cloud instance, it cannot be accessed directly by the public internet. Use these instructions to map it to your local environment for verification testing.

### 1. Open the Port-Forwarding Communication Mesh

Open separate tabs inside your terminal application and execute these instructions to open secure local loopback proxies directly to your cluster pods:

```powershell
# Open tunnel to Auth/Gateway Engine
kubectl port-forward svc/login-service -n production 8081:8080

# Open tunnel to Catalog Engine
kubectl port-forward svc/catalog-service -n production 8082:8080

# Open tunnel to Cards Session Engine
kubectl port-forward svc/cards-service -n production 8083:8080

# Open tunnel to Orders Management Engine
kubectl port-forward svc/orders-service -n production 8084:8080

# Open tunnel to Payments Processor Engine
kubectl port-forward svc/payment-service -n production 8085:8080

```

*Note: Leave these shell tasks executing in the background while performing tests!*

### 2. Bypassing Browser Sandbox Errors (CORS Fix)

> ⚠️ **Important Warning:** If you attempt to write custom HTML/JavaScript frontend dashboards to hit these ports, your browser will trigger a **CORS Block (Failed to fetch)** because the backend services are headless REST endpoints with security sandboxes enabled.

To check and trace endpoint availability safely without changing backend application rules, use one of the two methods below:

#### Method A: Direct Browser Address Queries (Immunized against CORS)

Open a new web browser tab and paste the target endpoint route directly into your address search bar. Since address bars are direct client calls, they completely bypass JavaScript cross-origin locks:

* Test Login Health Check: `http://localhost:8081/` or `http://localhost:8081/health`
* Test Cards Health Check: `http://localhost:8083/` or `http://localhost:8083/health`

#### Method B: Use a Dedicated API Client UI (Postman / Thunder Client)

API clients run completely outside of your browser web sandbox engine, allowing you to debug and test your application with a clean, fully interactive UI:

1. Install the **Thunder Client** extension directly inside VS Code or open **Postman**.
2. Select a fresh request tab and ensure the execution dropdown specifies a **`GET`** operation.
3. Fire a tracking inquiry straight at your exposed proxy string:
```
GET http://localhost:8083/health

```


4. You will instantly see an HTTP Status `200 OK` code along with the live runtime performance metrics output stream printed on your dashboard display window!

---

## 📈 Debugging & Real-Time Monitoring Logs

If an individual microservice container drops off or throws an unexpected routing error, query its active stdout data pipelines directly from the cluster nodes using this command pattern:

```powershell
# Stream live logs for the Cards service
kubectl logs -n production -l app=cards-service --tail=50 -f

# Stream live logs for the Login service
kubectl logs -n production -l app=login-service --tail=50 -f

```

```

```