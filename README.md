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
- [Quickstart · Run CloudFolio locally](#quickstart)
- [Manual development setup](#manual-development-setup)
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
| **Object Storage** | Amazon S3 (Private Bucket) | Profile avatars and project images served through Go |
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
    ALB -->|"SG Restricted (:8080)"| EC2A
    ALB -->|"SG Restricted (:8080)"| EC2B
    IAM -.->|"Instance Profile Credentials"| EC2A
    IAM -.->|"Instance Profile Credentials"| EC2B
    EC2A -->|"AWS SDK v2"| DDB
    EC2B -->|"AWS SDK v2"| DDB
    EC2A -->|"Private image I/O"| S3
    EC2B -->|"Private image I/O"| S3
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
| `backend/internal/repository` | DynamoDB queries, private S3 reads and writes, external I/O boundaries | HTTP status codes or presentation formatting |
| `backend/internal/web` | `go:embed all:dist` wrapper exposing compiled Vite frontend assets as `fs.FS` | Runtime disk writes |

### Routing & Caching Contract

| Route Pattern | Served By | Cache Policy | Notes |
| --- | --- | --- | --- |
| `GET /healthz` | `HealthHandler` | Dynamic (`200 OK` JSON) | Used by AWS ALB target group health checks |
| `/api/v1/*` | Domain Gin handlers | JSON or image bytes | Unknown `/api/*` paths always return JSON `404`, never HTML |
| `/assets/*` | Embedded `dist/assets/` | `public, max-age=31536000, immutable` | Existing hashed JS/CSS only. Missing assets return 404 with no-store. |
| `/*` (non-API `GET`/`HEAD`) | Embedded `dist/index.html` | `no-cache` | Enables React client-side routes such as `/status` and `/p/:slug` |

---

## Core Request Flows (Stateless & Private S3)

See the proposed [API and storage contract](docs/contract.md) and [engineering log](docs/engineering-log.md). Health and portfolio routes are implemented. Account and image endpoints share the same origin.

```mermaid
sequenceDiagram
    actor Owner
    participant Go as Go API
    participant DB as DynamoDB
    participant S3 as Private S3
    Owner->>Go: POST /api/v1/images
    Go->>DB: Validate session and CSRF token
    Go->>DB: Reserve an upload slot and pending metadata
    Go->>S3: Store validated, re-encoded image
    Go->>DB: Mark the upload ready
    Go-->>Owner: 201 with image ID
    Owner->>Go: PUT /api/v1/portfolio
    Go->>DB: Save draft if revision matches
    Go-->>Owner: Updated revision
    Owner->>Go: POST /api/v1/portfolio/publish
    Go->>DB: Atomically claim slug and copy draft
    Go-->>Owner: Published slug and new revision
    actor Visitor
    Visitor->>Go: GET /api/v1/public/{slug}
    Go->>DB: Read published snapshot
    Go-->>Visitor: Public fields only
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
        Bin -->|"GitHub Actions CI"| Smoke["Release, health, HTML, JS, CSS and 404 checks"]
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
│   ├── base.yaml
│   ├── data.yaml
│   ├── app.yaml
│   └── cloudformation/
│       └── parameters.example.json
├── scripts/                   # Local demo, release, EC2 startup and stack deployment
├── docs/                      # Architecture, tests and report drafts
│   ├── architecture.md
│   ├── contract.md
│   ├── engineering-log.md
│   ├── group-report.md
│   └── lab-evidence.md
├── Makefile                   # Unified dev, lint, format, test, and build commands
├── AGENTS.md                  # Rules for contributors and AI coding agents
└── .env.example               # Shared environment variable reference
```

---

## Quickstart

The Go server serves the built React app. DynamoDB Local stores accounts and portfolios, and Moto emulates S3 for images. You don't need AWS credentials or an `.env` file.

### Prerequisites

- **Go** 1.27.5 or later (see [backend/go.mod](backend/go.mod))
- **Node.js** (22 LTS recommended) and **npm**
- **GNU Make**, **Bash**, **curl** and **OpenSSL**
- **Docker** and **Python 3.10+** with `venv` and `pip` for the local demo
- **golangci-lint** v2 (optional locally; enforced in CI)

### First run

Start Docker Desktop or Docker Engine. Open a terminal in the repository root, where the `Makefile` lives. If you cloned the project into `~/Dev/cloudfolio`, run `cd ~/Dev/cloudfolio` first.

```bash
make setup
./scripts/run-local.sh
```

The [launcher](scripts/run-local.sh) installs Moto in `bin/local-moto`, downloads the DynamoDB Local image if needed, builds the app and creates a temporary table and bucket. Keep the terminal open. Use test data on a trusted network because the Go server listens on all interfaces.

1. Open [http://127.0.0.1:18080](http://127.0.0.1:18080). You should see **Welcome back**.
2. Select **Create account**. Use a test email and a disposable passphrase of at least 15 characters. The strength bar updates as you type. Choose **Fair** or **Strong** to continue. Registration signs you in automatically.
3. Enter a display name, upload a test image and select **Save draft**. Reload to check that the draft survived.
4. Select **Share**. The editor suggests an address from your display name. For example, Zoë Lim becomes `/p/zoe-lim`. Edit it if needed and select **Publish**. If the address is taken, try adding a word or number.
5. Select **Copy live link** or **Download QR** to save a PNG. Test the link in a private window. A phone needs a reachable site address, so test scanning on the deployed HTTPS domain. A loopback address points back to the scanning device.

To rename a published page, edit **Public address** and confirm **Update live page**. Your link stays the same until the update succeeds. Share the new link and QR code after a rename. The previous address is released and may be claimed by someone else. **Unpublish** withdraws the live page.

Open the account menu to see when your session ends. After one hour, sign back in on the same tab to resume unsaved edits. Closing or reloading the tab discards those edits. Existing passwords still work. When upgrading to the JWT release, sign in again once on each device.

**Stop with Ctrl+C in the same terminal. This clears all demo accounts, drafts, published pages and images.** To start again, run `./scripts/run-local.sh` from the repository root. Run `make setup` again if dependencies change.

If startup fails, check that Docker is running and ports `18080` (app), `18000` (DynamoDB) and `18091` (Moto) are free. If the app is already running, check [its health endpoint](http://127.0.0.1:18080/healthz) for `"status":"ok"`. Stop the demo before following the manual DynamoDB instructions below.

### Verify the running build

From a second terminal, run `python3 scripts/verify.py http://127.0.0.1:18080 local` to check the release, Go health, HTML and referenced JS and CSS. Add `--slug your-published-address` to check a public test portfolio. A Linux release built with `scripts/release.sh` reports its version instead of `local`. See the [lab verification record](docs/lab-evidence.md) for the team’s measurements and recovery drill.

### Export a private résumé (optional extension)

1. In the editor, enter your display name and at least one section. Choose **Create résumé PDF** above **Share your work**. The preview includes unsaved edits.
2. Select the sections to include. Links start off. Project URLs travel with their projects. Type any contact details you want in the PDF. The account email is never inserted automatically.
3. Select **Download PDF** to save `resume.pdf` locally. If a character needs a different font or generation fails, choose **Print to PDF**, select **Save as PDF** and turn off browser headers and footers.
4. Check page breaks and copy the text into a plain text editor to verify names, dates and reading order. With Poppler installed, run `pdftotext resume.pdf -`. Different screening tools can parse the same PDF differently.

The résumé uses a single column and selectable text. Photos are omitted. Returning to the editor clears the contact line and section choices. Exporting does not save or publish the portfolio.

## Manual development setup

Use this alternative when you need the Vite development server or want to run the Go API separately. Run `make setup` once from the repository root. The commands below don't start the Moto image emulator.

### Configure environment variables

Copy the environment templates as needed (never commit `.env` files or AWS credentials):

```bash
cp .env.example .env
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env.local
```

### DynamoDB Local

Run from the repository root with Docker running. Go reads exported shell variables. Copying an env file alone does not load it.

```bash
docker run --rm -d --name cloudfolio-db -p 127.0.0.1:18000:8000 \
  amazon/dynamodb-local -jar DynamoDBLocal.jar -sharedDb -inMemory
export DYNAMODB_ENDPOINT=http://127.0.0.1:18000
export DYNAMODB_TABLE_NAME=cloudfolio-dev
# Once the container is ready, create or verify the table.
(cd backend && go run ./cmd/server -init-local-db)
```

The setup command checks string partition key PK and sort key SK. Repeat it after restarting the container. The in-memory emulator loses its data on `docker stop cloudfolio-db`. Keep the exports in the shell running Go. If port 8000 is busy, the mapping above already uses host port 18000.

Only DynamoDB uses this override and disposable local signing values. S3 keeps the SDK credential chain. Leave DYNAMODB_ENDPOINT unset on EC2 and use LabInstanceProfile in us-east-1. Normal startup never creates tables. SDK HTTP attempts time out after five seconds.

To check the embedded app independently of storage, run `make build && ./bin/cloudfolio`. In another terminal run `curl -fsS http://localhost:8080/healthz` and open `http://localhost:8080/`. If 8080 is occupied, export `PORT=18080` and `VITE_API_PROXY_TARGET=http://localhost:18080` and use that port instead.

### Portfolio API development

Start DynamoDB Local and export the variables above first. Run the integration test with the emulator, then serve a local test identity on loopback.

```bash
(cd backend && go test -count=1 -run TestPortfolioLocal ./internal/repository)
FAKE_LOGIN=true PORT=18080 make dev-backend
```

In another terminal, save a draft and inspect its ETag.

```bash
curl -i -X PUT http://127.0.0.1:18080/api/v1/portfolio \
  -H 'Content-Type: application/json' -H 'X-CSRF-Token: local-test' \
  -d '{"revision":0,"portfolio":{"profile":{"displayName":"Ada","headline":"","imageId":null},"bio":"","skills":[],"experience":[],"education":[],"projects":[],"links":[]}}'
```

Use the returned draftId and revision for updates. Local writes require the sample header. Fake login requires development mode, insecure local cookies and a loopback DynamoDB endpoint. It cannot remove S3 objects. Use normal registration and login with FAKE_LOGIN=false. Owner routes require a valid session. Public reads need no login.

### Run Local Development Servers

```bash
make dev
```

This starts:
- **Go backend** on `http://localhost:8080` (`/healthz`, `/api/v1/...`)
- **Vite frontend** on `http://localhost:5173` (proxies `/api` and `/healthz` to `http://localhost:8080`)

You can also run them separately via `make dev-backend` and `make dev-frontend`.

### Build Production Embedded Binary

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

- [Design requirements and evidence gaps](docs/design-check.md)
- [Lab deployment and rollback](infra/README.md)
- [Test record and viva checklist](docs/lab-evidence.md)
- [Group report draft](docs/group-report.md), [Jaeden’s notes](docs/jaeden-report.md) and [Wai’s notes](docs/wai-report.md)

- **[docs/architecture.md](docs/architecture.md)** — Architectural Decision Records (ADRs) and AWS cost/compliance rationale.
- [GitHub Project](https://github.com/users/JaedenTYY/projects/5) — current assignments and progress.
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
6. **Code review.** Follow [the project workflow](AGENTS.md#7-project-wide-collaboration-workflow). Codex implements, Claude Code reviews, Codex verifies, then GitHub CI runs. Merge only after all checks and required approvals pass.
