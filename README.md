# CloudFolio

CloudFolio is a cloud-based portfolio website builder that enables users to create, preview, publish, and share personal portfolio websites through simple forms.

Developed for the **CSC3074 Cloud Computing** final group project at **Sunway University**.

## Technology Stack

| Layer | Technology |
| --- | --- |
| Frontend | React, TypeScript, Vite, Tailwind CSS |
| Backend | Go, Gin (`github.com/gin-gonic/gin`) |
| Database | Amazon DynamoDB |
| Object Storage | Amazon S3 (private bucket) |
| AWS Integration | AWS SDK for Go v2 |
| Infrastructure as Code | AWS CloudFormation |
| CI/CD | GitHub Actions |
| Cloud Platform | AWS Academy Learner Lab (`us-east-1`) |

## Architecture Overview

CloudFolio is designed as a **stateless modular monolith** deployed behind an AWS Application Load Balancer:

- **Handler–Service–Repository pattern** (`backend/internal/{handler,service,repository}`) keeps HTTP transport, business logic, and AWS persistence strictly decoupled and independently testable.
- **Same-origin deployment**: For production builds (`make build`), Vite compiles the React application and Go embeds the resulting assets (`backend/internal/web/dist`) directly into a single self-contained binary. This eliminates CORS complexity and avoids separate frontend hosting or CloudFront costs.
- **Stateless horizontal scaling**: Application servers store no local session state or uploaded files on disk; persistent metadata belongs in DynamoDB and media assets in S3.
- **Health checks**: `GET /healthz` provides a fast, unauthenticated readiness endpoint for the Application Load Balancer target group and local smoke checks.

See [docs/architecture.md](docs/architecture.md) for detailed architectural decisions and AWS Academy Learner Lab cost analysis.

## Repository Structure

```text
cloudfolio/
├── .github/workflows/ci.yml   # Automated backend, frontend, and embedded binary CI
├── backend/                   # Go + Gin HTTP server
│   ├── cmd/server/            # Application entrypoint
│   ├── internal/
│   │   ├── config/            # Environment variable configuration and validation
│   │   ├── handler/           # HTTP handlers (Gin layer)
│   │   ├── service/           # Business logic layer
│   │   ├── repository/        # Data access & AWS dependency boundaries
│   │   ├── server/            # Router, middleware, and embedded SPA fallback
│   │   └── web/               # go:embed wrapper for compiled frontend assets
│   ├── .env.example
│   └── .golangci.yml
├── frontend/                  # React + TypeScript + Vite + Tailwind CSS SPA
│   ├── src/
│   │   ├── lib/               # API client modules
│   │   └── test/              # Vitest test setup
│   └── .env.example
├── infra/                     # AWS CloudFormation templates and parameter templates
│   └── cloudformation/
├── docs/                      # Architecture decision records and design docs
├── Makefile                   # Unified dev, lint, format, test, and build commands
├── AGENTS.md                  # Guidelines for contributors and AI coding agents
└── .env.example               # Shared environment variable reference
```

## AWS Academy Learner Lab Constraints

All future infrastructure and runtime work must comply with Learner Lab limits:

- **Region:** `us-east-1`
- **Compute:** EC2 `t3.micro` instances
- **Load Balancing & Scaling:** Application Load Balancer across 2 Availability Zones + Auto Scaling Group (`min: 2`, `desired: 2`, `max: 3`)
- **IAM:** Use existing `LabRole` and `LabInstanceProfile` (do not create custom IAM roles)
- **Storage:** Private S3 bucket and Amazon DynamoDB
- **Monitoring:** Amazon CloudWatch
- **Cost Guardrails:** No NAT Gateway, no CloudFront, no unnecessary paid services; target spend ~USD 10 (absolute maximum USD 20)

## Prerequisites

- **Go** (1.24+ recommended; see `backend/go.mod`)
- **Node.js** (22 LTS recommended) and **npm**
- **GNU Make**
- **golangci-lint** v2 (optional locally; enforced in CI)

## Quickstart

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
- Go backend on `http://localhost:8080` (`/healthz`, `/api/v1/...`)
- Vite frontend on `http://localhost:5173` (automatically proxies `/api` and `/healthz` to `http://localhost:8080`)

You can also run them in separate terminals with `make dev-backend` and `make dev-frontend`.

### 4. Build Production Embedded Binary

```bash
make build
./bin/cloudfolio
```

Open `http://localhost:8080` to verify the single Go binary serves both the compiled React SPA and `/healthz`.

To cross-compile for AWS EC2 (`linux/amd64`):

```bash
make build-linux
```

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

## Contribution Guidelines

1. **Branching:** Create short-lived feature branches from `main` (e.g., `feat/portfolio-crud`, `fix/healthz-timeout`, `infra/alb-asg-stack`).
2. **Small, Focused PRs:** Keep pull requests scoped to a single feature, bug fix, or infrastructure component.
3. **Commit Messages:** Use clear, imperative Conventional Commits (e.g., `feat(backend): add portfolio DynamoDB repository`).
4. **Quality Gates:** Before opening a PR, run:
   ```bash
   make fmt
   make lint
   make test
   make build
   ```
5. **Security:** Never commit `.env` files, AWS access keys, session tokens, `.pem` keys, or private bucket URLs.
6. **Code Review:** Every PR to `main` must pass GitHub Actions CI (`Backend`, `Frontend`, and `Embedded Binary Smoke Test`) and receive at least one teammate review.
