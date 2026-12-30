# CloudFolio design requirements check

Checked on 30 December 2026 against the CSC3074 Week 11 *Cloud-Based Portfolio Website Builder* Architecture & Design Document. Section numbers refer to that document. This is a local implementation check. The team still needs dated results from the deployed Learner Lab before claiming the cloud targets.

## Functional requirements · §1.1

| ID | Local result | Evidence and remaining check |
| --- | --- | --- |
| FR-01 | Passed | Registration, duplicate email refusal, sign-in, session revocation and cross-owner denial are exercised in [account tests](../backend/internal/server/accounts_test.go). Confirm secure cookies over the real HTTPS origin. |
| FR-02 | Passed | Saved and read back profile, bio, skills, experience, education, projects and links in one draft. [Editor](../frontend/src/Editor.tsx) and [service](../backend/internal/service/portfolio.go) enforce the versioned workflow. |
| FR-03 | Passed with simulated S3 | Uploaded JPEG, PNG and WebP, rejected invalid bytes, verified private reads and removed all three. [Tests](../backend/internal/server/accounts_test.go) check size limits, replacement and protection of live references. Verify real S3 contents and direct access denial. |
| FR-04 | Passed | The owner preview reflects edits. The [snapshot test](../backend/internal/repository/portfolio_test.go) confirms private changes leave the live copy unchanged. |
| FR-05 | Passed | Conditional publication, slug collision, rename, republish and withdrawal were exercised with DynamoDB Local. Rejected writes preserved the previous public copy. |
| FR-06 | Passed | A separate anonymous Chromium context opened the published link at 375 px, decoded the image and saw the page become unavailable after withdrawal. Repeat over the team domain. |
| FR-07 | Passed | Verified portfolio deletion, private image removal, public 404 and sign-out across sessions. Earlier S3 versions remain subject to the recovery policy. |

## Measurable targets · §§1.2, 7–9

| Area | Design target | Outstanding live evidence |
| --- | --- | --- |
| Availability | Two healthy targets in different zones during active windows. Service continues after failure detection. | Target group, zone IDs, authenticated requests with one session across both instances, and a timed failure trace. |
| Performance | 20 concurrent readers. Page and API p95 below 1 s excluding large media, with errors below 1%. | Separate page and API distributions, counts, failed connections and duration. |
| Elasticity | Automatic 2 → 3 → 2. Initial target 300 requests per minute per instance. | CloudWatch and ASG history showing traffic, thresholds, added capacity and scale-in without manual changes. |
| Security | TLS, private S3, no inbound SSH, owner-only writes and validated uploads. | Confirm DNS, certificate, redirect, firewall, unauthorized access denial, redacted logs and subscribed alerts. |
| Recovery | Recover two healthy instances within 10 minutes. Restore the most recent on-demand backup within 60 minutes and recover an earlier image version. | UTC timeline, restored records, object checksum and cleanup evidence. |
| Cost | USD 9.58 estimate including USD 1.50 contingency for 84 active hours. Target USD 0–10, absolute maximum USD 20. | Session hours, credit changes, retained resources and final reconciled cost. |

**Local performance sample.** Two runs used 20 synchronized workers with ten sequential GETs each, on loopback with DynamoDB Local. The HTML response for `/p/{slug}` had a nearest-rank p95 of 9.15 ms. The JSON response for `/api/v1/public/{slug}` had a p95 of 17.06 ms. All 400 responses returned the expected content. These are HTTP response timings without browser rendering, large media, public TLS or load balancing. They cannot establish deployed performance or automatic scaling.

## Implementation decisions · §§2–6 and 10

- [Go serves the compiled React app](../backend/internal/server/router.go) with same-origin `/api/v1` routes. The process-only health endpoint stays at `/healthz`. The [network](../infra/base.yaml), [storage](../infra/data.yaml) and [application](../infra/app.yaml) templates implement the proposed two-zone architecture in us-east-1. The assessed configuration remains t3.micro, 2/2/3. Any resize requires a separate budget and lab review.
- The [contract](contract.md) uses DRAFT, SESSION and IMAGE# in place of the proposed PORTFOLIO, META and ASSET# sort keys. Keeping those names preserves existing records. Size is stored as sizeBytes. State is represented by uploading and removing flags. A ready asset has neither flag. New profiles and writes store timestamps. Published records include the revision. Existing rows are left intact.
- Before writing S3, the repository reserves a pending image record to make interrupted uploads discoverable. A later upload can reclaim unused images after 24 hours. Cleanup protects both the saved draft and public snapshot. Inactive accounts may require maintenance. Versioning retains noncurrent objects for 30 days.
- Use [the runbook](../infra/README.md) and [six-test record](lab-evidence.md) for the lab. Keep credentials, personal identifiers and private assessment access out of Git. If HTTPS is unavailable, keep public authentication offline. Agree a supervised access method with the lecturer and preserve redacted evidence outside the lab.
