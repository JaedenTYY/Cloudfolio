# CloudFolio project report

CSC3074 Cloud Computing, Sunway University
[Repository](https://github.com/JaedenTYY/Cloudfolio) · [Engineering log](engineering-log.md) · [Test record](lab-evidence.md)

**Working draft.** Local application results and infrastructure configuration are available. Final submission still requires the verified deployment URL, privately supplied test access, AWS measurements, actual costs and a student contribution review.

## Design and deployment

A portfolio owner can change a draft without changing the page a recruiter sees. Go embeds the built React application in one binary. The browser makes same-origin API requests. A single release updates the user interface and HTTP handlers together. This simplifies deployment but requires releasing the full binary even for a front-end-only change.

```mermaid
flowchart TB
    Client[Browser] -->|HTTPS| ALB[Application Load Balancer]
    subgraph Group[Auto Scaling group in us-east-1]
      A[Zone A · Go and React]
      B[Zone B · Go and React]
    end
    ALB -->|8080| A
    ALB -->|8080| B
    A & B -->|Gateway endpoints| DB[(DynamoDB)]
    A & B -->|Gateway endpoints| S3[(Private S3)]
    A & B --> CW[CloudWatch logs and metrics]
    ALB --> CW
    CW --> SNS[SNS alerts]
```

The CloudFormation configuration uses two public subnets in different zones. The application security group accepts traffic on port 8080 only from the load balancer. Gateway endpoints route S3 and DynamoDB traffic privately. Public addresses permit outbound access for updates without a NAT gateway. The constrained Learner Lab uses us-east-1, t3.micro instances and the existing LabInstanceProfile and LabRole. Its IAM limits preclude a custom least-privilege role and a separate read-only lecturer account.

The [deployment procedure](../infra/README.md) separates persistent storage and networking from disposable compute. Start with the hello page to isolate routing and TLS failures. A release then packages a Linux amd64 binary and checksum with its startup script. systemd starts the binary as an unprivileged user. An earlier release identifier permits rollback without overwriting an existing release. Verify both instances after each rollout.

## Consistency and security

Handlers decode HTTP requests, services validate business rules and repositories execute SDK operations. The [contract](contract.md) describes the data model. A draft ID distinguishes recreated portfolios. A conditional revision check prevents stale edits. One database transaction reserves the public slug, updates the draft and removes any previous slug. Public reads return a snapshot containing only permitted portfolio fields.

Accounts use salted Argon2id hashes. Each login produces a signed JWT that expires in one hour. DynamoDB holds the token digest, public verification key, expiry, CSRF token and session version. Incrementing the account version invalidates previous sessions across processes. The HTTP layer checks the request origin, a short-lived CSRF token for registration and sign-in, and the session CSRF token for authenticated writes. Production forces secure HTTP-only cookies. Raw uploads have byte and pixel limits before decoding. Go re-encodes accepted images and checks image membership in the published snapshot before serving a visitor.

CloudWatch Agent forwards application logs. The dashboard includes DynamoDB throttled requests by operation. Request logs use route templates and omit client IPs. Alarms track high CPU, reduced healthy target count, server errors and slow responses. A target tracking policy uses requests per target to control the group between two and three instances. Health checks remain independent of storage so a shared database fault does not automatically mark all compute instances unhealthy.

## Evaluation and limitations

The [local browser walkthrough](evidence/local/editor.png) covered registration, a save and reload, publication and withdrawal. The [mobile view](evidence/local/guest.png) fit a 375-pixel viewport. Two competing edits produced one successful HTTP 200 and one HTTP 409. A stale deletion returned 412. The current version returned 204. A second Go process accepted the existing login after the first process stopped.

The [design check](design-check.md) maps FR-01 through FR-07 to evidence and describes the storage naming and upload changes since the proposal. The [six-test record](lab-evidence.md) separates emulator observations from AWS results. Direct requests to two processes cannot establish availability through a load balancer. The object emulator also cannot verify a deployed bucket policy. Complete the evaluation using the measured AWS results and screenshots before submission.

## Problems and trade-offs

A broad dist ignore rule omitted the Go embed placeholder from clean checkouts. A specific exception restored it and CI verified the embedded binary. Occupied local ports required overrides. The API keeps a deletion marker until cleanup finishes because DynamoDB and S3 cannot participate in one atomic transaction. If cleanup fails, the owner can retry using the original version.

The design estimate is USD 9.58 against a USD 10 target and USD 20 hard cap. Actual spend remains unknown. Record starting and ending credit for each session, reconcile changes across both labs and compare the total with the estimate. The disposable application stack reduces idle load balancer costs. Retained storage and backups require separate review.

## Implementation record and AI use

Codex assisted with the contract, feature code, tests, release automation, infrastructure adaptation and report drafting. The application and template checks are documented in the engineering log. GitHub assignments describe intended responsibility. Each student must confirm actual work, decisions, reviews and commit links before submission. Do not count generated changes as independent student work.

| Area | Evidence |
| --- | --- |
| API and storage | [#22](https://github.com/JaedenTYY/Cloudfolio/pull/22), [#23](https://github.com/JaedenTYY/Cloudfolio/pull/23) |
| Portfolio, accounts and images | [#24](https://github.com/JaedenTYY/Cloudfolio/pull/24), [#25](https://github.com/JaedenTYY/Cloudfolio/pull/25) |
| React workflow | [#26](https://github.com/JaedenTYY/Cloudfolio/pull/26) |
| Networking, data, releases and monitoring | [#27](https://github.com/JaedenTYY/Cloudfolio/pull/27) |
| Local evidence, report drafts and demo launcher | [#28](https://github.com/JaedenTYY/Cloudfolio/pull/28), [#29](https://github.com/JaedenTYY/Cloudfolio/pull/29), [#30](https://github.com/JaedenTYY/Cloudfolio/pull/30) |
| Review fixes and deployment readiness | [#32](https://github.com/JaedenTYY/Cloudfolio/pull/32) |
