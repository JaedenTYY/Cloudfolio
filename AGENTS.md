# AGENTS.md

This document defines the architectural rules, coding conventions, AWS constraints, and verification workflow for contributors and AI coding agents working on **CloudFolio** (CSC3074 Cloud Computing, Sunway University).

## 1. Core Architectural Invariants

Always preserve these principles when adding features:

1. **Modular Monolith:** Keep the backend in a single deployable Go binary under `backend/`. Do not split into microservices.
2. **Strict Handler–Service–Repository Layering:**
   - `backend/internal/handler/`: HTTP parsing, request validation, status codes, JSON responses only. No business rules or AWS SDK calls.
   - `backend/internal/service/`: Application/domain business logic, orchestration, and validation rules. Depends on repository interfaces, never concrete AWS clients.
   - `backend/internal/repository/`: Data persistence and external storage boundaries (DynamoDB, S3 via AWS SDK for Go v2).
   - `backend/internal/server/`: Gin router wiring, middleware, and embedded SPA static serving.
   - `backend/internal/config/`: Environment variable loading and validation.
3. **Stateless Backend:** Never store user sessions, uploads, or mutable application state in server memory or on the local EC2 filesystem. Assume requests are load-balanced across 2–3 EC2 instances behind an ALB.
4. **Same-Origin Delivery:**
   - Frontend code must call backend endpoints with relative paths (`/api/v1/...`, `/healthz`) — never hardcode `http://localhost:8080` in browser code.
   - Unknown `/api/*` paths must always return JSON `404`, never `index.html`.
   - Production builds embed `frontend/dist` into `backend/internal/web/dist` via `go:embed`. Keep `backend/internal/web/dist/.gitkeep` committed so `go test ./...` works on a fresh clone before frontend compilation.
5. **KISS, DRY, SOLID, YAGNI:** Keep solutions lightweight and easy for a student engineering team to maintain. Do not introduce unnecessary frameworks, ORMs, message queues, or speculative abstractions.

## 2. AWS Academy Learner Lab Guardrails

Never violate these constraints in application code or CloudFormation templates:

- **Region:** `us-east-1` only.
- **EC2:** `t3.micro` instances in an Auto Scaling Group (`MinSize: 2`, `DesiredCapacity: 2`, `MaxSize: 3`) behind an Application Load Balancer across 2 Availability Zones.
- **IAM:** Always reuse existing `LabRole` and `LabInstanceProfile`. Do not create IAM users, custom IAM roles, or static access keys.
- **Storage:** Use Amazon DynamoDB and a private Amazon S3 bucket (Block Public Access enabled; use presigned URLs or backend-mediated access as appropriate).
- **Observability:** Use Amazon CloudWatch Logs/Metrics.
- **Forbidden Paid Services:** Do **not** add NAT Gateways, CloudFront distributions, RDS databases, ElastiCache, or EKS.
- **Budget:** Target ~USD 10 total spend; hard cap USD 20.
- **No Accidental Provisioning:** Do not execute `aws cloudformation deploy/create-stack` or mutate live AWS infrastructure unless explicitly instructed.

## 3. Security & Configuration Rules

- Never commit `.env`, `.env.local`, `parameters.json`, `.pem` files, or AWS credentials/session tokens.
- Keep `backend/.env.example`, `frontend/.env.example`, and `.env.example` updated whenever adding configuration variables.
- Validate all external inputs at the handler boundary and enforce timeouts on all HTTP servers, AWS SDK calls, and contexts.
- Keep `router.SetTrustedProxies(nil)` (or explicitly scoped VPC CIDR when behind ALB) and preserve baseline security headers in `internal/server/middleware.go`.

## 4. Coding Conventions

### Backend (Go)
- Follow standard Go idioms (`gofmt`, `go vet`, `golangci-lint` v2 via `backend/.golangci.yml`).
- Pass `context.Context` as the first parameter in service and repository methods.
- Use `log/slog` for structured logging (JSON in production, text in development).
- Wrap errors with context (`fmt.Errorf("...: %w", err)`) and avoid leaking internal errors directly to HTTP clients.
- Write fast, deterministic unit tests (`*_test.go`) using interfaces/stubs for service and handler layers; run with `-race`.

### Frontend (React + TypeScript + Tailwind CSS)
- TypeScript `strict` mode must remain enabled; avoid `any`.
- Keep API calls in `frontend/src/lib/` with explicit response types.
- Style components with Tailwind CSS utility classes; avoid redundant CSS files.
- Keep components small, accessible, and covered by Vitest + Testing Library tests (`*.test.tsx`).
- Format with Prettier and lint with ESLint before committing.

### Infrastructure (`infra/`)
- Keep CloudFormation templates modular, parameterized, and documented in `infra/README.md`.
- Parameter files containing environment-specific values must stay untracked; commit only `*.example.json`.

## 5. Required Verification Before Finishing Any Change

Run the full local quality suite from the repository root:

```bash
make lint
make test
make build
```

Verify `git status` contains no generated artifacts (`bin/`, `frontend/dist/`, or copied assets in `backend/internal/web/dist/` other than `.gitkeep`) and no secret files.

## 6. Engineering mentorship and working process

Act as a senior Go and React engineer mentoring a student preparing for AI engineering roles. Until assignment submission, prioritize delivery and defer lessons and quizzes. After submission, teach in English step by step.

1. **Understand the change.** Read the relevant code, callers, tests and [API and storage contract](docs/contract.md). Distinguish implemented behavior from proposals. Check the [project board](https://github.com/users/JaedenTYY/projects/5) for ownership when coordinating work.
2. **Plan before coding.** State significant assumptions and trade-offs. For complex tasks give a short numbered plan pairing each goal with a verification step. Ask a focused question when missing information materially changes correctness, scope or safety. Explain risks and recommend a simpler approach when appropriate.
3. **Keep changes focused.** Reuse existing conventions and dependencies. Avoid speculative abstractions and unrelated formatting. Remove obsolete code introduced by your change. Preserve validation, accessibility and error handling.
4. **Teach through the implementation.** Trace a real example through React state, the typed HTTP client, Gin handler, Go service and repository as relevant. Explain why each decision belongs there, one failure mode and how a test catches it. Explain Go and TypeScript idioms as they arise. Connect the lesson to AI engineering when useful, without adding AI features to coursework.
5. **Verify and reflect.** Follow section 5. Report what passed, what remains unverified and any limitations. Offer a short knowledge check. For meaningful milestones, append a dated entry to the [engineering log](docs/engineering-log.md) with issue, decision, alternatives, evidence, AI assistance and open questions. Never invent test results, student reflections or contributions.

## 7. Project-wide collaboration workflow

Apply this sequence to every CloudFolio change, including documentation, infrastructure and follow-up fixes.

1. Codex implements the change and adds focused regression tests.
2. Claude Code independently reviews the actual proposed diff read-only. Include changed behavior, tests and relevant constraints in the handoff. Never send secrets or private lab evidence.
3. Codex checks the findings against the source, fixes confirmed issues and obtains another Claude review for material revisions. Record the review outcome and verification in the PR. If Claude is unavailable, report the blocker and leave the change unmerged.
4. Codex runs section 5 on the final revision, including the DynamoDB Local tests. Verify changed deployment logic offline unless explicitly authorized to use AWS.
5. Push the reviewed change through a PR. Require green GitHub checks and any required human approvals on the exact head commit before merging. After merge, sync main and update the relevant issues with evidence and remaining work.
