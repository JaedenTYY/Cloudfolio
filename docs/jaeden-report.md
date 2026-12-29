# CloudFolio individual report

Jaeden Ting Yiyong · CSC3074 Cloud Computing · Sunway University

**Draft for student review.** The measurements below come from local tests of revision 89959ab. The AWS results, student ID, personal contribution statement and first-person reflection are still outstanding.

## Implementation and contributions

The portfolio editor keeps unpublished changes separate from what a visitor sees. React renders the same portfolio component for both views. An owner sees the current draft while visitors receive only the snapshot at the published address. A conditional database write checks both draft identity and revision. The identity matters because deleting and recreating a portfolio can reset its revision number.

In a local test, two requests attempted to save from the same revision. One returned HTTP 200 and the other returned 409. The losing editor retained its changes, and the public snapshot stayed unchanged. A separate publish operation reserves the new address and removes any previous address in one transaction. If another owner already holds the address, the original page stays live.

| Area | Implementation evidence |
| --- | --- |
| Database bootstrap | [0319b38](https://github.com/JaedenTYY/Cloudfolio/commit/0319b38) added the AWS SDK clients and repeatable local table setup. |
| Draft integrity | [67a6ee5](https://github.com/JaedenTYY/Cloudfolio/commit/67a6ee5) added conditional saves and atomic publication. |
| Browser workflow | [c87a78a](https://github.com/JaedenTYY/Cloudfolio/commit/c87a78a) added the editor, preview and mobile view. |
| Release and persistence | [fe6e4b7](https://github.com/JaedenTYY/Cloudfolio/commit/fe6e4b7) added the Linux release, startup script and data stack. |

Codex assisted with implementation, testing and drafting. The links identify repository changes under Jaeden's account. They do not establish which tasks each student completed independently.

## Technical analysis of service recovery

A process can be ready to answer requests before the load balancer decides it is healthy. Three separate measurements matter. The local test measured process restart time. The lab drill must measure the period of failed requests and the time to restore two healthy targets.

The test used two non-root, read-only Linux amd64 containers running the same embedded Go release on port 8080. Each returned the React page and a healthy JSON response with a distinct X-Served-By value. The test stopped and restarted container A three times. It measured elapsed time with a monotonic clock from the stop request until A first returned a valid health response. A second loop checked B directly, waiting 100 ms after each response.

| Trial | Stop command | Stop to healthy A | Successful B probes |
| --- | --- | --- | --- |
| 1 | 119 ms | 373 ms | 4 of 4 |
| 2 | 118 ms | 354 ms | 4 of 4 |
| 3 | 124 ms | 357 ms | 4 of 4 |

The median was 357 ms and the range was 354–373 ms. All 12 direct probes of B succeeded. The sample covers short local restarts and includes Docker command overhead. It cannot establish uninterrupted service through a load balancer or predict EC2 replacement time. A separate two-process test confirmed that B could read an existing session and return a published page after A stopped.

The [application template](../infra/app.yaml) configures health checks every 30 seconds, a five-second timeout and two consecutive failures. For immediate connection failures, an individual checker would usually need roughly 30–60 seconds to observe two failures, depending on where the stop falls between checks. This is a timing estimate. Multiple load balancer nodes can observe different transitions.

## Deployment and recovery evidence

A clean checkout once failed because Git ignored the placeholder required by Go's embed directive. Tracking the placeholder lets Go checks run before React builds. During local verification another service occupied the IPv4 loopback address on port 8080. The native binary served the application and health check over IPv6 loopback on the same port, leaving that service running.

The release script packages the React assets inside a Linux executable and records its SHA-256 checksum. With application storage offline, both local containers served the React page and health check. A healthy process alone therefore says little about a user's ability to save work. The deployment check should include a signed-in save and a signed-out visit to the published page.

A recovery rehearsal used Moto with the key schema, TTL, bucket versioning and public access settings from the data template. The test backed up one synthetic draft at revision 1, changed the source to revision 2, then restored to a separate table. The restored item matched revision 1 and the source remained at revision 2. Reading an earlier PNG by version ID returned the original bytes without changing the latest image. The rehearsal exercised the recovery procedure locally. AWS permissions and recovery duration still require a lab run.

## Reflection and remaining evidence

A short health check interval can reduce detection delay but can also react to transient faults. The lab result should identify whether detection, instance launch or application readiness contributes most to recovery time. That distinction determines whether changing the interval or reducing startup work is more useful.

For the final reflection, describe one decision personally made or reviewed, the alternative considered, the constraint that mattered and the observation that changed the decision. Add the lab's UTC stop time, last error, unhealthy transition, new instance launch and return to two healthy targets. Compare elapsed time with the ten-minute goal. Attach the redacted restore evidence from the [verification record](lab-evidence.md).
