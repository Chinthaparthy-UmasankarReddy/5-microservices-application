# 🏗️ 5-Tier Retail Platform Infrastructure (AWS & Terraform Engine)

This repository contains the declarative **Infrastructure as Code (IaC)** blueprints used to provision and manage the foundational cloud architecture for the 5-Tier Retail Platform on Amazon Web Services (AWS). 

Using modular Terraform configurations, this repository automatically spins up a production-grade, highly secure, and isolated Virtual Private Cloud (VPC), configures an Amazon EKS cluster data plane, and stands up a private Amazon RDS PostgreSQL database instance.

---

## 🗺️ Architectural Topology Matrix

The entire infrastructure architecture is split into clean, decoupled resource layers designed for maximum security and high availability across multiple AWS Availability Zones (AZs):


```

```
                    [ Public Internet ]
                            │
                    ┌───────▼───────┐
                    │  Internet GW  │
                    └───────┬───────┘
                            │
              ┌─────────────┴─────────────┐
              ▼                           ▼
    ┌───────────────────┐       ┌───────────────────┐
    │ Public Subnet AZ1 │       │ Public Subnet AZ2 │
    │   [NAT Gateway]   │       │                   │
    └─────────┬─────────┘       └─────────┬─────────┘
              │                           │

```

┌───────────────┴───────────────────────────┼───────────────┐
▼                                           ▼               ▼
┌───────────────────┐                       ┌───────────────────┐
│Private Subnet AZ1 │                       │Private Subnet AZ2 │
│  [EKS Data Nodes] │                       │  [EKS Data Nodes] │
└─────────┬─────────┘                       └─────────┬_________┘
│                                           │
┌───────┴───────────────────────────────────────────┼───────┐
▼                                                   ▼       ▼
┌───────────────────┐                               ┌───────────────────┐
│Isolated Subnet AZ1│                               │Isolated Subnet AZ2│
│   [RDS Postgres]  │                               │   [RDS Postgres]  │
└───────────────────┘                               └───────────────────┘

```

1. **Edge Public Tier:** Hosts AWS Managed NAT Gateways to grant outbound internet routing for private compute nodes (e.g., pulling images from Docker Hub).
2. **Private Compute Tier:** Houses the managed Amazon EKS node groups running your microservice container workloads safely away from direct internet access.
3. **Isolated Database Tier:** Completely dark database subnets holding the Amazon RDS engine, accessible exclusively from within the private compute layer.

---

## 📂 Repository Structural Layout

```text
5-tier-retail-infra-terraform/
│
├── environments/
│   └── dev/
│       ├── main.tf          # Core initialization mapping modules together
│       ├── variables.tf     # Environment runtime parameter definitions
│       ├── outputs.tf       # Cluster names, endpoints, and ARNs outputs
│       └── terraform.tfvars # Real input parameters (VPC CIDRs, EKS size)
│
└── modules/
    ├── vpc/
    │   ├── main.tf          # Subnets, Route tables, NAT GW configurations
    │   ├── variables.tf
    │   └── outputs.tf
    │
    ├── eks/
    │   ├── main.tf          # EKS Control plane, OIDC setup, Managed Node Groups
    │   ├── variables.tf
    │   └── outputs.tf
    │
    └── rds/
        ├── main.tf          # PostgreSQL RDS engine & DB Subnet Group mappings
        ├── variables.tf
        └── outputs.tf

```

---

## 🛠️ Step-by-Step Local Initialization & Deployment Guide

Follow these sequential steps from your Windows 11 development terminal to execute the infrastructure provisioning runbook safely.

### Prerequisites & Credentials Mapping

Ensure you have the AWS CLI and Terraform installed locally, and verify your active AWS Identity access context:

```powershell
# Verify active authentication with AWS administrative boundary
aws sts get-caller-identity

```

### Step 1: Initialize the Working Space Context

Navigate directly into your environment directory target workspace and download the required cloud providers and underlying module blueprints:

```powershell
cd environments/dev
terraform init

```

### Step 2: Run a Preview Inspection Execution (Dry-Run)

Generate a declarative execution plan blueprint to verify exactly what resources Terraform will build, modify, or destroy in your cloud console before any real modifications take place:

```powershell
terraform plan -out=tfplan.binary

```

*Carefully audit the console summary layout to ensure subnet counts and compute sizes match your target scale definitions.*

### Step 3: Apply the Execution Blueprints Live

Apply the verified blueprint to start provisioning the architecture. This block will build out your network topologies, EKS cluster nodes, and database layers concurrently (takes roughly 12 to 18 minutes to complete):

```powershell
terraform apply tfplan.binary

```

---

## 🔌 Connecting to Your Fresh EKS Data Plane

Once the `terraform apply` step completes successfully, it will print out your live system variables. Run this command to generate your cluster access credentials mapping straight into your local `kubeconfig` layout:

```powershell
# Extract configuration parameters automatically to authorize kubectl operations
aws eks update-kubeconfig --region us-east-1 --name retail-eks-cluster-dev

```

### Verify Local Communication Tunnels

Test that your workstation terminal talks cleanly to the newly created EKS control plane API server:

```powershell
# View the master hardware node components provisioned by Terraform
kubectl get nodes -o wide

```

---

## 🔒 Security Group Isolation Protocols & Architecture Rules

This infrastructure enforces a zero-trust network perimeter layout using decoupled AWS Security Group boundaries:

* **EKS Node Security Group:** Denies all direct internet access configurations. It accepts incoming traffic exclusively from AWS Load Balancers or secure local administrative tunnels.
* **RDS Database Security Group:** Denies all inbound request states. It strictly listens on port **`5432`** for inbound connections originating **only** from the EKS Node Security Group network signature.

---

## 🧹 Infrastructure Teardown & Clean-Up Routine

To prevent unnecessary AWS cloud budget consumption when you finish testing integration pipelines, run the following automated teardown configuration to securely wipe out all provisioned resources:

```powershell
# Destroys cloud infrastructure resources to prevent accidental runtime billing rows
terraform destroy -auto-approve

```

> ⚠️ **Important Data Deletion Warning:** Running this command will permanently destroy your VPC structures, EKS compute instances, and all underlying data volumes attached to your Amazon RDS instance. Back up critical application configurations prior to executing this routine.

```

```