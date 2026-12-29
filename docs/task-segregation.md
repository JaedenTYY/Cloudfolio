> **Archived plan.** Use the [project board](https://github.com/users/JaedenTYY/projects/5) for assignments and the [contract](contract.md) for API and storage decisions.

# CloudFolio 2-Person Task Segregation Plan

This plan splits the CSC3074 Cloud Computing group project evenly across **2 teammates** (**Member A** and **Member B**) so both members:
- Work **in parallel from Week 1** with minimal merge conflicts.
- Have clear file-ownership boundaries while sharing the same API contract.
- Both gain hands-on **AWS CloudFormation and cloud architecture** experience for individual grading criteria.

## Role Summary

| Track | Owner Label | Primary Directories | Core Responsibilities | Issue Count |
| --- | --- | --- | --- | --- |
| **Track A** | `member-a` | `backend/`, `infra/cloudformation/data-storage.yaml` | AWS SDK v2, Stateless JWT Auth, Portfolio CRUD/Publish APIs, Private S3 Presigned Uploads, DynamoDB/S3/CloudWatch Logs CloudFormation | 5 individual + 2 shared |
| **Track B** | `member-b` | `frontend/`, `infra/cloudformation/compute-network.yaml` | Routing & Auth UI, Portfolio Form Builder & Live Preview, Dashboard & `/p/:slug` Public View, Image Upload UI, VPC/ALB/ASG CloudFormation, CloudWatch Alarms & Cost Runbook | 5 individual + 2 shared |

---

## Milestone & Issue Matrix

### M1: Contracts & Foundation
| Issue | Owner | Title | Dependencies |
| --- | --- | --- | --- |
| [#1](https://github.com/JaedenTYY/Cloudfolio/issues/1) | **Shared** | Define REST API Contract & DynamoDB Schema Design | None (kickoff) |
| [#2](https://github.com/JaedenTYY/Cloudfolio/issues/2) | **Member A** | Integrate AWS SDK for Go v2 & DynamoDB Client Bootstrap | #1 |
| [#3](https://github.com/JaedenTYY/Cloudfolio/issues/3) | **Member B** | Build Frontend Routing, App Shell, Typed API Client & Auth Pages | #1 |

### M2: Core Portfolio MVP
| Issue | Owner | Title | Dependencies |
| --- | --- | --- | --- |
| [#4](https://github.com/JaedenTYY/Cloudfolio/issues/4) | **Member A** | Implement Stateless JWT Authentication (Register, Login, Middleware) | #1, #2 |
| [#5](https://github.com/JaedenTYY/Cloudfolio/issues/5) | **Member A** | Implement Portfolio CRUD, Publish & Public Slug REST APIs | #1, #2, #4 |
| [#6](https://github.com/JaedenTYY/Cloudfolio/issues/6) | **Member B** | Build Portfolio Form Editor & Real-Time Split-Screen Preview | #1, #3 |
| [#7](https://github.com/JaedenTYY/Cloudfolio/issues/7) | **Member B** | Implement Dashboard, Publish/Share Flow & Public Portfolio Page (`/p/:slug`) | #3, #6 |

### M3: Media Storage & CloudFormation IaC
| Issue | Owner | Title | Dependencies |
| --- | --- | --- | --- |
| [#8](https://github.com/JaedenTYY/Cloudfolio/issues/8) | **Member A** | Implement Private S3 Media Uploads & Access via Presigned URLs | #2, #4, #5 |
| [#10](https://github.com/JaedenTYY/Cloudfolio/issues/10) | **Member A** | Author CloudFormation Data & Storage Stack (DynamoDB, Private S3, CloudWatch Logs) | #1 |
| [#9](https://github.com/JaedenTYY/Cloudfolio/issues/9) | **Member B** | Author CloudFormation Compute & Network Stack (VPC, ALB, ASG `t3.micro`) | #10 |

### M4: Cloud Deployment, Observability & Demo
| Issue | Owner | Title | Dependencies |
| --- | --- | --- | --- |
| [#11](https://github.com/JaedenTYY/Cloudfolio/issues/11) | **Member B** | Integrate Frontend Image Uploads, CloudWatch Alarms & Cost/Teardown Runbook | #6, #8, #9, #10 |
| [#12](https://github.com/JaedenTYY/Cloudfolio/issues/12) | **Shared** | End-to-End AWS Learner Lab Deployment, Load/Failover Test & Final Report | #4–#11 |

---

## Parallel Execution Flow

```text
Week 1 (M1):   [#1 Shared Contract] ──┬──► Member A: #2 (AWS SDK v2)
                                      └──► Member B: #3 (Routing, API Client, Auth UI)

Weeks 2–3 (M2): Member A: #4 (JWT Auth) ──► #5 (Portfolio CRUD & Public Slug API)
                Member B: #6 (Form Editor & Live Preview) ──► #7 (Dashboard & /p/:slug)

Weeks 4–5 (M3): Member A: #10 (CFN Data/S3/Logs) & #8 (S3 Presigned Uploads)
                Member B: #9 (CFN VPC/ALB/ASG t3.micro)

Week 6 (M4):    Member B: #11 (Image Upload UI + CloudWatch Alarms + Teardown Runbook)
                Both:     #12 (Live Learner Lab Deploy, Auto-Scaling/Failover Test & Report)
```

---

## Assigning GitHub Usernames

Once both teammates are added as collaborators on `JaedenTYY/Cloudfolio`, assign the GitHub handles in one command:

```bash
MEMBER_A="<github-handle-a>"
MEMBER_B="<github-handle-b>"

for id in 2 4 5 8 10; do
  gh issue edit "$id" -R JaedenTYY/Cloudfolio --add-assignee "$MEMBER_A"
done

for id in 3 6 7 9 11; do
  gh issue edit "$id" -R JaedenTYY/Cloudfolio --add-assignee "$MEMBER_B"
done

for id in 1 12; do
  gh issue edit "$id" -R JaedenTYY/Cloudfolio --add-assignee "$MEMBER_A,$MEMBER_B"
done
```

## Working Agreements

- **Zero Direct Pushes to `main`:** Open a PR per issue referencing `Closes #<number>` so GitHub automatically closes the issue on merge.
- **Cross-Review:** Member A reviews Member B's PRs and vice versa; every PR must pass `make lint`, `make test`, `make build`, and GitHub Actions CI.
- **AWS Budget Safety:** Never leave the ALB/ASG compute stack running overnight; follow the teardown runbook in `infra/README.md` after every test session.
