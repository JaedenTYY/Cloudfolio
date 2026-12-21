# CloudFolio

CloudFolio is a cloud-based portfolio website builder that enables users to create, preview, publish, and share personal portfolio websites through simple forms.

Developed for the **CSC3074 Cloud Computing** final group project at **Sunway University**.

---

## Table of Contents

- [Technology Stack](#technology-stack)
- [Cloud Architecture (AWS Academy Learner Lab)](#cloud-architecture-aws-academy-learner-lab)
- [Application Architecture (Modular Monolith)](#application-architecture-modular-monolith)
- [Core Request Flows (Stateless & Private S3)](#core-request-flows-stateless--private-s3)
- [Same-Origin Delivery & Build Pipeline](#same-origin-delivery--build-pipeline)
- [Architectural Principles & Security](#architectural-principles--security)
- [AWS Constraints & Cost Guardrails](#aws-constraints--cost-guardrails)
- [Repository Structure](#repository-structure)
- [Quickstart](#quickstart)
- [Common Makefile Commands](#common-makefile-commands)
- [Project Documentation & Task Plan](#project-documentation--task-plan)
- [Contribution Guidelines](#contribution-guidelines)

---

## Technology Stack

| Layer | Technology | Purpose |
| --- | --- | --- |
| **Frontend** | React 19, TypeScript, Vite, Tailwind CSS v4 | Responsive portfolio builder, live preview, and public portfolio renderer |
| **Backend** | Go, Gin (`github.com/gin-gonic/gin`) | Stateless REST API server and embedded SPA static file delivery |
| **Database** | Amazon DynamoDB (On-Demand) | Users, portfolio drafts, published portfolio metadata, and slug lookups |
| **Object Storage** | Amazon S3 (Private Bucket) | Profile avatars and project images accessed via presigned URLs |
| **AWS Integration** | AWS SDK for Go v2 | IAM-role-authenticated access to DynamoDB and S3 |
| **Infrastructure as Code** | AWS CloudFormation | Reproducible VPC, ALB, ASG, DynamoDB, S3, and CloudWatch provisioning |
| **Observability** | Amazon CloudWatch & `log/slog` | Structured JSON application logs, ALB/EC2 metrics, and scaling alarms |
| **CI/CD** | GitHub Actions | Automated Go/TS linting, race-tested unit tests, and embedded binary smoke test |

---

## Cloud Architecture (AWS Academy Learner Lab)

CloudFolio runs in `us-east-1` across **two Availability Zones** behind an **Application Load Balancer**, with an **Auto Scaling Group** maintaining 2–3 stateless `t3.micro` EC2 instances using the pre-provisioned `LabInstanceProfile`.

```mermaid
flowchart TB
    User["User Browser (Creators & Portfolio Visitors)"]

    subgraph AWS["AWS Cloud (us-east-1 — AWS Academy Learner Lab)"]
        subgraph VPC["VPC (2 Public Subnets across 2 AZs — No NAT Gateway)"]
            ALB["Application Load Balancer (HTTP :80, Health Check: GET /healthz)"]

            subgraph ASG["Auto Scaling Group (Min: 2, Desired: 2, Max: 3)"]
                subgraph AZA["Availability Zone A"]
                    EC2A["EC2 t3.micro — CloudFolio Binary (Go + Embedded React SPA)"]
                end
                subgraph AZB["Availability Zone B"]
                    EC2B["EC2 t3.micro — CloudFolio Binary (Go + Embedded React SPA)"]
                end
            end
        end

        IAM["Existing LabRole & LabInstanceProfile"]
        DDB[("Amazon DynamoDB (On-Demand)")]
        S3[("Private Amazon S3 Bucket (Block Public Access)")]
        CW["Amazon CloudWatch (Logs, Metrics & Alarms)"]
    end

    User -->|"HTTP / HTTPS"| ALB
    User -.->|"Direct Presigned PUT/GET (Short-Lived)"| S3
    ALB -->|"SG Restricted (:8080)"| EC2A
    ALB -->|"SG Restricted (:8080)"| EC2B
    IAM -.->|"Instance Profile Credentials"| EC2A
    IAM -.->|"Instance Profile Credentials"| EC2B
    EC2A -->|"AWS SDK v2"| DDB
    EC2B -->|"AWS SDK v2"| DDB
    EC2A -->|"Presign & Asset Metadata"| S3
    EC2B -->|"Presign & Asset Metadata"| S3
    EC2A -->|"Structured JSON Logs"| CW
    EC2B -->|"Structured JSON Logs"| CW
    ALB -->|"Request & Health Metrics"| CW
```

### Why This Topology?

- **High Availability & Self-Healing:** Spreading 2–3 instances across 2 AZs ensures zero downtime if an EC2 instance fails; the ALB immediately drains unhealthy targets via `/healthz` while the ASG launches a replacement.
- **No NAT Gateway or CloudFront:** Keeping EC2 instances in public subnets with strict Security Groups (allowing app port `8080` *only* from the ALB Security Group) avoids ~$32/month NAT Gateway fees, and embedding the React SPA in the Go binary removes the need for CloudFront.
- **Zero Static Credentials:** EC2 instances assume `LabInstanceProfile` via the AWS SDK v2 default credential chain—no IAM users or access keys are created or stored.

---

## Application Architecture (Modular Monolith)

The backend is structured as a single deployable Go binary with strict **Handler → Service → Repository** layering so HTTP transport, business logic, and AWS persistence stay decoupled and unit-testable.

```mermaid
flowchart LR
    Req["Incoming HTTP Request"] --> MW["Gin Middleware (Recovery, Security Headers, slog Access Log)"]

    MW -->|"GET /healthz"| HH["handler.HealthHandler"]
    MW -->|"REST /api/v1/*"| DH["handler.* (Auth, Portfolio, Upload)"]
    MW -->|"GET/HEAD /* (Non-API)"| SPA["server.spaFallbackHandler (go:embed dist)"]
    MW -->|"Unknown /api/*"| NF["JSON 404 Not Found"]

    HH --> HS["service.HealthService"]
    DH --> DS["service.* (Validation, Business Rules, Ownership)"]

    HS --> HR["repository.HealthRepository"]
    DS --> DR["repository.* Interfaces (DynamoDB & S3 via AWS SDK v2)"]

    DR --> DDB[("Amazon DynamoDB")]
    DR --> S3[("Private Amazon S3")]
```

### Layer Responsibilities

| Package | Responsibility | Strictly Prohibited |
| --- | --- | --- |
| `backend/internal/config` | Load & validate environment variables (`PORT`, `APP_ENV`, timeouts, AWS config) | Hardcoded secrets or business logic |
| `backend/internal/server` | Gin router wiring, middleware (`SecurityHeaders`, `RequestLogger`), `go:embed` SPA fallback | Domain business logic or AWS calls |
| `backend/internal/handler` | Parse HTTP requests, bind/validate inputs, map errors to HTTP status codes & JSON | Direct DynamoDB/S3 calls or domain rules |
| `backend/internal/service` | Core domain logic, ownership checks, slug normalization, orchestration via interfaces | Gin `Context` types or concrete AWS clients |
| `backend/internal/repository` | DynamoDB queries, S3 presigned URL generation, external I/O boundaries | HTTP status codes or presentation formatting |
| `backend/internal/web` | `go:embed all:dist` wrapper exposing compiled Vite frontend assets as `fs.FS` | Runtime disk writes |

### Routing & Caching Contract

| Route Pattern | Served By | Cache Policy | Notes |
| --- | --- | --- | --- |
| `GET /healthz` | `HealthHandler` | Dynamic (`200 OK` JSON) | Used by AWS ALB target group health checks |
| `/api/v1/*` | Domain Gin handlers | Dynamic JSON | Unknown `/api/*` paths always return JSON `404`, never HTML |
| `/assets/*` | Embedded `dist/assets/` | `public, max-age=31536000, immutable` | Content-hashed Vite JS/CSS bundles |
| `/*` (non-API `GET`/`HEAD`) | Embedded `dist/index.html` | `no-cache` | Enables React client-side routes (e.g., `/dashboard`, `/editor/:id`, `/p/:slug`) |

---

## Core Request Flows (Stateless & Private S3)

Because requests are load-balanced across multiple EC2 instances, authentication uses **stateless JWTs** and media uploads bypass local EC2 disk via **short-lived S3 presigned URLs**:

```mermaid
sequenceDiagram
    actor Creator as Portfolio Creator (React SPA)
    participant ALB as AWS ALB
    participant App as Go + Gin Instance (EC2)
    participant DDB as Amazon DynamoDB
    participant S3 as Private S3 Bucket

    Note over Creator,S3: 1. Private Image Upload via Presigned URL (Zero Local Disk Storage)
    Creator->>ALB: POST /api/v1/uploads/presign (Bearer JWT, file metadata)
    ALB->>App: Forward request
    App->>App: Validate JWT, MIME type & max size
    App->>S3: Generate short-lived Presigned PUT URL
    App-->>Creator: 200 OK (presignedUrl, objectKey)
    Creator->>S3: PUT image directly to Private S3 Bucket
    S3-->>Creator: 200 OK

    Note over Creator,S3: 2. Save & Publish Portfolio
    Creator->>ALB: PUT /api/v1/portfolios/:id & POST /publish
    ALB->>App: Forward to any healthy EC2 instance
    App->>DDB: Persist portfolio & unique public slug
    DDB-->>App: Write confirmed
    App-->>Creator: 200 OK (publicUrl: /p/:slug)

    Note over Creator,S3: 3. Public Visitor Views Published Portfolio
    actor Visitor as Public Visitor
    Visitor->>ALB: GET /p/:slug
    ALB->>App: Serve embedded React index.html
    Visitor->>ALB: GET /api/v1/public/:slug
    ALB->>App: Query published portfolio by slug
    App->>DDB: GetItem / Query GSI by slug
    App->>S3: Generate short-lived Presigned GET URLs for images
    App-->>Visitor: 200 OK (Portfolio JSON + signed image URLs)
```

---

## Same-Origin Delivery & Build Pipeline

CloudFolio behaves identically in local development (via Vite's proxy) and in production (via Go's `embed.FS`), so frontend code always uses relative URLs (`/api/v1/...`, `/healthz`).

```mermaid
flowchart LR
    subgraph Dev["Local Development (make dev)"]
        ViteDev["Vite Dev Server (:5173)"] -->|"/api & /healthz proxy"| GoDev["Go Server (:8080)"]
    end

    subgraph Prod["Production Build & CI (make build / make build-linux)"]
        FE["frontend/ (React + TS + Tailwind)"] -->|"npm run build"| Dist["frontend/dist/"]
        Dist -->|"sync-frontend"| EmbedDir["backend/internal/web/dist/"]
        EmbedDir -->|"go:embed + go build"| Bin["Single Binary (bin/cloudfolio-linux-amd64)"]
        Bin -->|"GitHub Actions CI"| Smoke["Smoke Test (/healthz 200 + SPA HTML + API 404)"]
    end
```

---

## Architectural Principles & Security

- **Stateless Backend:** Zero in-memory sessions and zero local filesystem uploads; instances can be terminated or scaled at any time with graceful `SIGTERM` connection draining.
- **Same-Origin Delivery:** Eliminates CORS configuration drift between frontend and backend while simplifying deployment to a single binary.
- **Secure Defaults:**
  - `http.Server` enforces `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout`.
  - Baseline security headers middleware sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy: strict-origin-when-cross-origin`.
  - `router.SetTrustedProxies(nil)` prevents spoofed proxy headers by default.
  - Private S3 bucket enforces **Block Public Access** and server-side encryption; `.env` files, `.pem` keys, and AWS tokens are gitignored.
- **Engineering Discipline:** Guided by **SOLID, KISS, DRY, and YAGNI**—minimal dependencies, clear package boundaries, and race-tested unit tests (`go test -race` and Vitest).

---

## AWS Constraints & Cost Guardrails

All infrastructure templates and runtime configurations must comply with **AWS Academy Learner Lab** limits:

| Constraint | Requirement | Cost / Compliance Rationale |
| --- | --- | --- |
| **Region** | `us-east-1` | Learner Lab standard region |
| **Compute** | EC2 `t3.micro` | Lowest-cost burstable instance (~$0.0104/hr each) |
| **Load Balancing** | Application Load Balancer (2 AZs) | Required for HA & `/healthz` routing (~$0.0225/hr) |
| **Auto Scaling** | `Min: 2`, `Desired: 2`, `Max: 3` | Demonstrates HA and horizontal scaling without runaway cost |
| **IAM** | Existing `LabRole` & `LabInstanceProfile` | Learner Lab prohibits creating custom IAM roles/users |
| **Database** | Amazon DynamoDB (On-Demand) | Near-zero idle cost vs. always-on RDS |
| **Object Storage** | Private Amazon S3 Bucket | Pennies per GB; Block Public Access enabled |
| **Monitoring** | Amazon CloudWatch | Logs (short retention) + basic CPU/ALB alarms |
| **Forbidden Services** | No NAT Gateway, CloudFront, RDS, ElastiCache, EKS | Prevents exceeding budget (~USD 10 target, **USD 20 hard max**) |

> **Cost Tip:** Tear down the compute/ALB CloudFormation stack (`aws cloudformation delete-stack`) whenever not actively testing or demonstrating to keep total semester spend well under **USD 10**.

---

## Repository Structure

```text
cloudfolio/
├── .github/workflows/ci.yml   # Automated backend, frontend, and embedded binary CI
├── backend/                   # Go + Gin modular monolith
│   ├── cmd/server/            # Application entrypoint & graceful shutdown
│   ├── internal/
│   │   ├── config/            # Environment variable configuration & validation
│   │   ├── handler/           # HTTP transport handlers (Gin layer)
│   │   ├── service/           # Application/domain business logic
│   │   ├── repository/        # Persistence & AWS SDK v2 boundaries
│   │   ├── server/            # Router, middleware, and embedded SPA fallback
│   │   └── web/               # go:embed wrapper (dist/.gitkeep committed)
│   ├── .env.example
│   └── .golangci.yml
├── frontend/                  # React + TypeScript + Vite + Tailwind CSS SPA
│   ├── src/
│   │   ├── lib/               # Typed same-origin API client modules
│   │   └── test/              # Vitest + Testing Library setup
│   └── .env.example
├── infra/                     # AWS CloudFormation IaC templates & examples
│   ├── README.md
│   └── cloudformation/
│       └── parameters.example.json
├── docs/                      # Architecture ADRs and 2-person task plan
│   ├── architecture.md
│   └── task-segregation.md
├── Makefile                   # Unified dev, lint, format, test, and build commands
├── AGENTS.md                  # Rules for contributors and AI coding agents
└── .env.example               # Shared environment variable reference
```

---

## Quickstart

### Prerequisites

- **Go** (1.24+ recommended; see `backend/go.mod`)
- **Node.js** (22 LTS recommended) and **npm**
- **GNU Make**
- **golangci-lint** v2 (optional locally; enforced in CI)

### 1. Configure Environment Variables

Copy the environment templates as needed (never commit `.env` files or AWS credentials):

```bash
cp .env.example .env
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env.local
```

### 2. Install Dependencies

```bash
make setup
```

### 3. Run Local Development Servers

```bash
make dev
```

This starts:
- **Go backend** on `http://localhost:8080` (`/healthz`, `/api/v1/...`)
- **Vite frontend** on `http://localhost:5173` (proxies `/api` and `/healthz` to `http://localhost:8080`)

You can also run them separately via `make dev-backend` and `make dev-frontend`.

### 4. Build Production Embedded Binary

```bash
make build
./bin/cloudfolio
```

Open `http://localhost:8080` to verify the single Go binary serves both the compiled React SPA and `/healthz`.

To cross-compile a static binary for AWS EC2 `t3.micro` (`linux/amd64`):

```bash
make build-linux
```

---

## Common Makefile Commands

| Command | Description |
| --- | --- |
| `make help` | List all available targets |
| `make setup` | Install frontend npm packages and download Go modules |
| `make dev` | Start backend and frontend dev servers concurrently |
| `make build` | Build frontend, sync into `backend/internal/web/dist`, compile Go binary |
| `make build-linux` | Cross-compile static `linux/amd64` binary for EC2 `t3.micro` |
| `make lint` | Run Go formatting, `go vet`, `golangci-lint`, Prettier check, ESLint, and `tsc` |
| `make fmt` | Auto-format Go and frontend source files |
| `make test` | Run backend (`go test -race`) and frontend (`vitest`) unit tests |
| `make clean` | Remove build artifacts and synced embedded frontend files |

---

## Project Documentation & Task Plan

- **[docs/architecture.md](docs/architecture.md)** — Architectural Decision Records (ADRs) and AWS cost/compliance rationale.
- **[docs/task-segregation.md](docs/task-segregation.md)** — 2-person task split, parallel sprint roadmap, and GitHub issue links (`#1`–`#12`).
- **[infra/README.md](infra/README.md)** — CloudFormation constraints, planned stacks, and teardown workflow.
- **[AGENTS.md](AGENTS.md)** — Architectural invariants, coding conventions, and quality gates for contributors and coding agents.

---

## Contribution Guidelines

1. **Branching:** Create short-lived feature branches from `main` (e.g., `feat/portfolio-crud`, `fix/healthz-timeout`, `infra/alb-asg-stack`).
2. **Issue Tracking:** Reference the corresponding GitHub issue in every PR (`Closes #<number>`).
3. **Commit Messages:** Use clear, imperative Conventional Commits (e.g., `feat(backend): add portfolio DynamoDB repository`).
4. **Quality Gates:** Before opening a PR, run:
   ```bash
   make fmt
   make lint
   make test
   make build
   ```
5. **Security:** Never commit `.env` files, AWS access keys, session tokens, `.pem` keys, or private bucket URLs.
6. **Code Review:** Every PR to `main` must pass GitHub Actions CI (`Backend`, `Frontend`, and `Embedded Binary Smoke Test`) and receive a teammate review.
