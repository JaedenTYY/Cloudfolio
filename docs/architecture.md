# CloudFolio Architecture & Design Decisions

This document captures the foundational architectural decisions for CloudFolio and how they satisfy both software engineering best practices and **AWS Academy Learner Lab** constraints.

## 1. High-Level System Architecture

```text
Internet
   │
   ▼
Application Load Balancer (2 Availability Zones, us-east-1)
   │  Health Check: GET /healthz
   ▼
Auto Scaling Group (Min: 2, Desired: 2, Max: 3 — EC2 t3.micro, LabInstanceProfile)
   │
   ▼
CloudFolio Single Go Binary (Gin HTTP Server + Embedded React SPA)
   ├── /healthz          ──► ALB & readiness probe
   ├── /api/v1/*         ──► REST API (Handler → Service → Repository)
   └── /* (non-API GET)  ──► Embedded React SPA (go:embed)
         │
         ├──► Amazon DynamoDB (Portfolios, users, metadata)
         ├──► Amazon S3 (Private bucket for uploaded images/assets)
         └──► Amazon CloudWatch (Application logs & EC2/ALB metrics)
```

## 2. Key Architectural Decisions

### ADR-001: Modular Monolith with Handler–Service–Repository Pattern
- **Decision:** Structure the backend as a single Go module separated into `handler`, `service`, and `repository` packages under `backend/internal/`.
- **Rationale:** A modular monolith delivers clean separation of concerns, high unit testability (via interfaces between layers), and low operational overhead for a university group project—avoiding distributed systems complexity and extra AWS compute costs.

### ADR-002: Same-Origin Deployment with Embedded React Assets (`go:embed`)
- **Decision:** Compile the React/Vite app into static assets and embed them into the Go binary (`backend/internal/web/dist`) during production builds (`make build`).
- **Rationale:**
  - Eliminates cross-origin (CORS) configuration bugs between frontend and backend.
  - Simplifies EC2 deployment to a single binary artifact (`cloudfolio-linux-amd64`).
  - Avoids CloudFront or public S3 static website hosting costs and configuration complexity.
  - Preserves fast local development through Vite's dev server proxy (`/api` and `/healthz` -> `http://localhost:8080`).

### ADR-003: Stateless Compute for Horizontal Scaling
- **Decision:** Keep the Go server completely stateless—no local file uploads, no in-memory session storage.
- **Rationale:** The Auto Scaling Group scales between 2 and 3 `t3.micro` instances across two Availability Zones. Any instance must be able to handle any request or be terminated cleanly via `SIGTERM` graceful shutdown without data loss.

### ADR-004: AWS Academy Learner Lab Cost & IAM Compliance
- **Decision:** Target `us-east-1` with `t3.micro` EC2 instances, ALB across 2 AZs, ASG (`2/2/3`), DynamoDB On-Demand, private S3 bucket, CloudWatch, and existing `LabRole` / `LabInstanceProfile`, explicitly excluding NAT Gateways and CloudFront.
- **Rationale:**
  - AWS Academy Learner Lab restricts IAM role creation; reusing `LabRole` and `LabInstanceProfile` ensures CloudFormation deployments succeed reliably without static credentials.
  - Avoiding a NAT Gateway saves ~$0.045/hr (~$32/month), keeping project spend comfortably within the **~USD 10 target** (and **USD 20 hard maximum**), especially when compute stacks are deleted outside active testing/demo windows.

### ADR-005: Lightweight Initial Dependencies (YAGNI)
- **Decision:** Start with only Gin on the backend and React + Vite + Tailwind CSS + Vitest/ESLint/Prettier on the frontend. Introduce AWS SDK for Go v2 subpackages (`config`, `service/dynamodb`, `service/s3`) when implementing the first domain repository.
- **Rationale:** Keeps the initial scaffold fast to build, easy to audit, and free of unused dependencies.
