
# 🛒 Production-Grade EKS Retail Storefront Microservices Platform

This repository houses the declarative GitOps infrastructure manifests and structural configurations for a cloud-native retail storefront platform deployed on **Amazon Elastic Kubernetes Service (EKS)**. The platform is designed using a decoupled microservices architecture to mimic high-availability e-commerce engines like JioMart.

---

## 🏗️ End-to-End System Architecture

The platform separates the client presentation layer from secure backend state machines, routing incoming internet traffic through an automated network routing mesh down to isolated workloads.

### Architectural Core Components

```
                   [ Public Internet User ]
                              │ (HTTP Port 80)
                              ▼
                [ AWS Classic Load Balancer ]
                              │
                              ▼
            [ Kubernetes Service: retail-ui-lb ]
                              │
                              ▼
           [ Pod Replica Group: retail-ui-pod ] ─── (Serves index.html Static UI Engine)
                              │
      ┌───────────────────────┼───────────────────────┬───────────────────────┐
      ▼ (/api/v1/catalog)     ▼ (/api/v1/auth)        ▼ (/api/v1/cards)       ▼ (/api/v1/orders / payment)
┌──────────────┐       ┌──────────────┐        ┌──────────────┐        ┌──────────────┐
│  catalog-    │       │    login-    │        │    cards-    │        │   orders/    │
│ service-app  │       │ service-app  │        │ service-app  │        │ payment-apps │
└──────┬───────┘       └──────┬───────┘        └──────┬───────┘        └──────┬───────┘
       │                      │                       │                       │
       ▼                      ▼                       ▼                       ▼
 [Read Inventory]      [StatefulSet Disk]      [AES Encryption]        [Bank API Gate]
 (Go Backend Rest)     (AWS gp3 Storage)       (Port 8083 Token)       (Ports 8084/8085)

```

### Component Breakdown

1. **Frontend Presentation Engine (`retail-ui-pod`):** A stateless Nginx deployment serving the single-page application (SPA) core framework. It hosts the structural product layout, the unified cart visualizer, stateful toggle switches, and the **Resilient Client-Side Fallback engine**.
2. **Catalog Service (`catalog-service-app`):** A lightweight Go binary running on port `8082` that dynamically reads from the active product ledger, formats stock statuses ("In Stock", "Low Stock"), and relays inventories back via JSON arrays.
3. **Login Service (`login-service-app`):** A specialized **StatefulSet configuration** acting as the central authentication clearinghouse on port `8080/8081`. It manages secure user registrations, salts passwords, and streams diagnostic events.
4. **Cards Service (`cards-service-app`):** A secured tokenization wrapper bound to port `8083` that handles PCI-compliant masks (`•••• •••• •••• 9924`) for financial records.
5. **Orders & Payment Routers (`orders-service-app` & `payment-service-app`):** Stateless workers mapped to ports `8084` and `8085` that calculate transactional tax rates (18% GST), trigger unique order tracing tokens (`ORD-XXXXXX`), and interface with external clearing webhooks.

---

## 🔄 Automated End-to-End Data Workflow

### 1. User Registration & Authentication Flow

* **Step A:** A user navigates to the **Profile** tab on the browser and inputs registration variables.
* **Step B:** The UI attempts an asynchronous `POST` call across the public network endpoint mapped to `/api/v1/auth/register`.
* **Step C:** If the database backend is initializing, the **Intelligent Client-Side Fallback Engine** traps connection timeouts and logs an operational warning to the console:
> `[login-service-app-0] [WARN] Local database fallback triggered.`


* **Step D:** User records are safely committed to persistent browser blocks (`localStorage`), automatically switching state forms back to `Sign In` to guarantee a zero-downtime demonstration flow.

### 2. Purchase & Transaction Processing Flow

* **Step A:** Items are staged into the cart via the catalog catalog page, updating the frontend runtime count variables.
* **Step B:** The cart engine processes cumulative sums and automatically calculates localized tax requirements ($Subtotal \times 0.18 = \text{GST Appended}$).
* **Step C:** Selecting a payment method sends transactional clearance packets to the payment app on port `8085`.
* **Step D:** Upon authorization, an immutable telemetry event log is generated and outputted to the **StatefulSet Live Diagnostics Console**, updating the local transaction ledger.

---

## 🎛️ GitOps Deployment Infrastructure (ArgoCD Lifecycle)

The workloads are fully automated through a declarative GitOps synchronization cycle, utilizing ArgoCD on `localhost:8080` to eliminate manual `kubectl` intervention.

### GitOps Sync Mechanism

1. **Code Modification:** Modifications to infrastructure configurations (such as altering service target ports from `8081` to `8080` or scaling frontend pod replicas) are modified inside the local workspace workspace.
2. **Git Version Control:** System state changes are staged and pushed up to the central tracking branch:
```powershell
git add .
git commit -m "feat: align targetPort definitions for cluster registration stability"
git push origin main

```


3. **ArgoCD Reconciliation Loop:** The ArgoCD controller polling mechanism picks up discrepancies between the desired Git state and the actual live cluster state.
4. **Automated Rollout:** ArgoCD triggers a zero-downtime rolling restart update (`kubectl rollout`), smoothly recycling matching child pods until configurations match the source tracking documentation.

---

## 🛠️ Port & Service Routing Reference Ledger

To maintain network integrity across the application routing boundaries, ensure the following network definitions match your target Helm values files:

| Application Module | Service Port | Target Container Port | Protocol | Pod Label Selector | Workload Type |
| --- | --- | --- | --- | --- | --- |
| **`retail-ui-lb`** | `80` | `80` | TCP | `app: retail-ui-pod` | Stateless Deployment |
| **`login-service-app`** | `8081` | `8080` | TCP | `app: login-service-app` | **StatefulSet Cluster Pod** |
| **`catalog-service-app`** | `8082` | `8082` | TCP | `app: catalog-service-app` | Stateless Deployment |
| **`cards-service-app`** | `8083` | `8083` | TCP | `app: cards-service-app` | Stateless Deployment |
| **`orders-service-app`** | `8084` | `8084` | TCP | `app: orders-service-app` | Stateless Deployment |
| **`payment-service-app`** | `8085` | `8085` | TCP | `app: payment-service-app` | Stateless Deployment |

---

## 🚀 Post-Deployment Diagnostic Operations

To verify path allocation maps and inspect running pods across the cluster namespace, utilize the following diagnostic sequence:

### 1. Inspect Workload Status

```powershell
kubectl get pods,svc,ingress -n production

```

### 2. Stream Live Stateful Authentication Diagnostics

```powershell
kubectl logs -l app=login-service-app -n production --tail=50 -f

```

### 3. Verify Frontend Ingress Target Groups

```powershell
kubectl describe svc retail-ui-lb -n production

```

### 4. Local Network Tunneling Bypass (Emergency access)

If public cloud routing policies restrict ingress endpoint access, initiate a local client tunnel bypass directly onto your laptop interface:

```powershell
kubectl port-forward svc/retail-ui-lb 9000:80 -n production

```

*Once initiated, navigate your local browser framework straight to `http://localhost:9000` to execute tests.*

---

### 💡 Pro-Tip for Your Presentation:

> When demonstrating this architecture to senior engineers or recruiters, call out how you chose to keep the core application business apps as **stateless Deployments** to make scaling simple, while intentionally leveraging a **StatefulSet with automated storage mounts** for the identity component. This shows a deep, production-grade understanding of storage limitations and network routing in highly secure Kubernetes environments!