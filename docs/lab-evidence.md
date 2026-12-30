# CloudFolio verification record

**Local results, 29–30 December 2026.** The AWS column stays open until the lab run has dated evidence. See [deployment and rollback](../infra/README.md). The commands below assume an approved window in the team's own lab. Use test accounts and synthetic images. Keep raw logs, browser traces, account identifiers and access details outside Git. For each capture record UTC time, release, operator, action, outcome and a redacted file reference.

| Test | Local evidence | AWS evidence to collect |
| --- | --- | --- |
| Full flow · #16 | Chromium registered, uploaded and replaced a PNG, saved, reloaded, published and opened the page at 375 px. After unpublish the page became unavailable. [Editor](evidence/local/editor.png) and [mobile](evidence/local/guest.png) show the earlier text-only run. | HTTPS public view, matching DynamoDB and S3 records, sanitized log event |
| Two zones · #16 | The same session worked on two Go processes using one DynamoDB Local table. | Two healthy targets in different zones and two successful authenticated reads with different X-Served-By values |
| Scaling · #17 | The template sets a target of 300 requests per minute per target and capacity of two to three instances. | Time series of requests, CPU and group capacity, activity history, p95, error fraction |
| Server loss · #18 | After stopping local-A, local-B served both the owner session and public page. This test used direct connections. | Time to remove a failed target, observed errors and time to restore two healthy targets |
| Access · #8 and #17 | Anonymous private read returned 401, another user got 404, and an unsigned read against Moto returned 403. Tests also rejected foreign image references and conflicting slugs. | Private S3 denial, firewall, HTTPS redirect, authenticated isolation and revocation |
| Restore · #18 | Moto restored a prior draft revision to a separate table and returned the older image by version ID. See [local measurements](jaeden-report.md). | Separate restored table, matching sample, previous S3 object version and cleanup receipt |

## Reproduction on a laptop

Follow the [DynamoDB Local instructions](../README.md). With the emulator running, export DYNAMODB_ENDPOINT in the shell. Run `make lint`, `make test` and `make build`. Check the test output includes **PASS** for TestAccountAndImageLocal, TestPortfolioLocal and TestUploadReservationLocal. Without the endpoint all three skip. The Go tests use an HTTP stand-in for S3. The additional two-process walkthrough used Moto and isolated local credentials. It did not use production keys. Check each laptop independently with fake login disabled and storage offline. Record the port, health response and SPA result. Run the browser flow on the real app after deployment.

### Local rehearsals for #37 and #38

The 30 December 2026 run used two native processes, DynamoDB Local and Moto. Chromium recovered after an injected 404 on the first JS and CSS fetch. Both processes accepted the same session. With 20 readers and 200 requests per route, HTTP p95 was 3.130 ms for HTML and 18.944 ms for JSON with zero failures. A separate non-root Linux amd64 container returned the stamped release name. The simulated restore check matched a public item and prior image, then rejected a changed revision. These results exclude real AWS routing, TLS, scaling and costs.

### Jaeden’s local release check · 30 December 2026

- Revision `89959ab` produced a static Linux amd64 release with SHA-256 `3ef9cb923d6e1877f042c3ca80c8a0f810d90f10e0dfda39e7a2993295e38ff7`. The checksum applies to this build.
- The native server with APP_ENV=production and metadata lookup disabled returned HTTP 200 on both `http://[::1]:8080/` and `/healthz`. The health response included `X-Served-By: jaeden-local`. IPv4 loopback was occupied. The second laptop check is still pending.
- Both isolated Linux containers ran the release on internal port 8080 as UID 65534 with read-only filesystems. Request logs parsed as JSON. The [report](jaeden-report.md) lists three measured restart trials. No ALB, Auto Scaling, systemd or CloudWatch participated.
- Moto restored the full synthetic draft item in a separate table and the previous PNG bytes. The restored image SHA-256 was `98a8fa61dc04d83f3ad4d2f42ce354dde4fa1e3dfa570be562673766dc11901e`. These local resources were temporary.

## Before collecting results

1. Confirm the main lab, available credit, clock, target domain and certificate status. Verify the account, region, delivery of the SNS confirmation email and two healthy targets. Record the release tag and the previous known-good version.
2. Verify the data stack has string PK and SK, on-demand billing, expiresAt TTL, all four bucket public blocks, versioning, encryption and seven-day application logs. Compare the base stack routes against both gateway endpoints. Verify the app security group permits TCP 8080 only from the load balancer security group.
3. Verify the instance runs portfolio as an unprivileged system user. Check systemctl status portfolio, /healthz on port 8080, CloudWatch JSON and restart recovery. Review the service after a controlled restart on one target while the other stays healthy.
4. Rehearse rollback to the previous release, wait for two healthy targets and verify the saved portfolio before promoting again. Record the deployment and rollback durations. Do not proceed to destructive tests with a single healthy target.

## Test procedure

Use the scripts only for the team's own deployment during an approved window. They perform reads. No script creates a backup, restores a table, stops an instance or changes capacity. Run from the repository root. Set DOMAIN to the team's DNS name, version to the deployed release label and SLUG to a published synthetic portfolio. Store command output privately. It can contain instance IDs. Redact IDs before sharing.

### Shared end-to-end and zone checks

Use a synthetic account to upload a small image, publish and open a private window. Change the draft without republishing. Compare the public copy with the original. Inspect the specific public snapshot, image key and status-only log fields. Avoid scans that reveal account records. In browser network tools inspect only response headers from repeated GET /api/v1/me calls without signing in again. Match both instance IDs to the target group and zones. A health response alone cannot prove session continuity.

Run `python3 -B scripts/lab.py targets 2` and match the healthy instance IDs with the two zones. Also check real static assets and the published snapshot with `python3 scripts/verify.py "https://$DOMAIN" "$version" --slug "$SLUG"`. In a signed-in test browser, this optional console check shows only status, server and release. Repeat if necessary. Confirm that both servers handled the same session successfully.

```js
for (let i = 0; i < 10; i++) {
  const r = await fetch("/api/v1/me", { cache: "no-store" })
  console.log(r.status, r.headers.get("X-Served-By"), r.headers.get("X-Release"))
}
```

### Wai · scaling and access

Measure performance and scaling separately. For the performance run, use 20 concurrent readers against the team’s HTTPS site. Test /p/{slug} and /api/v1/public/{slug} separately with a known published portfolio. Exclude large media. Count non-200 responses, timeouts, incorrect content and connection failures. Record samples, errors and p95 for each route. Both need p95 below one second and an error rate below 1%. Requests per second alone do not establish concurrency.

Use `python3 scripts/verify.py "https://$DOMAIN" "$version" --slug "$SLUG" --performance`. This makes ten reads per worker per route and compares response bytes to a baseline. Keep the portfolio unchanged. The timings include connection setup and exclude browser rendering. The command exits unsuccessfully if either route misses a target.

For scaling, separately run `python3 scripts/verify.py "https://$DOMAIN" "$version" --slug "$SLUG" --scale` only during an approved test. Twelve staggered readers send up to one page GET per second each for five minutes. That gives at most 720 requests per minute, above the initial combined target of 600. Stop with Ctrl+C if needed. Check the achieved rate and compare `python3 -B scripts/lab.py targets 3` during scale-out with `targets 2` after scale-in. These samples alone cannot prove automatic scaling. Retain the policy, CloudWatch graphs and scaling activities. Start with a small check, confirm the URL returns 200 and stop on unexpected errors or budget concerns. Record load start, first capacity increase, third healthy target, load end and return to two. Allow 20–30 minutes to observe scale-in. Compare measured p95 with 1 second and failed requests divided by total attempts with 1%. Include failed connections as failures.

In separate browser profiles check anonymous writes (401), missing CSRF (403), another owner's private image (404), foreign image assignment (400) and occupied slug (409). Check that the original page remains unchanged. Verify a direct anonymous S3 request for the test object fails, HTTP redirects to HTTPS and the app port is inaccessible from outside the load balancer. Confirm logout-all revokes both browser sessions for the same account.

### Jaeden · failover and restore

Start with two healthy instances and normal load. Start `python3 scripts/verify.py "https://$DOMAIN" "$version" --slug "$SLUG" --watch` immediately before the drill. It logs UTC and a public API sample approximately once per second for eleven minutes. Slow requests delay the next sample. Observe failures in the log and target group. A successful script exit does not prove availability. Use `python3 -B scripts/lab.py targets 2` before and after to confirm healthy capacity and compare instance IDs. In an approved drill stop the portfolio service on one instance through Session Manager. A process crash alone may trigger a systemd restart. Record the first unhealthy target, last observed error, replacement launch and two healthy targets. Verify a signed-in read and the public page. Compare elapsed time to the 10-minute goal. If the other target degrades, stop the drill and recover service. Collect alarm transitions if they occur.

Create an on-demand backup of the test table and wait for availability. Restore to a new uniquely named table. Wait for ACTIVE, compare counts during a quiet interval, then compare one known portfolio revision and content. Leave production untouched. Record TTL status separately. Use two distinct synthetic versions under a dedicated drill prefix in S3. Retrieve the older version by ID into a separate destination and compare its checksum with the original. Confirm no ongoing dependencies before cleaning up the temporary table, drill object versions and drill backup. Time the drill from the start of recovery until the restored data and previous image are verified. Compare with the 60-minute target. Record final credit.

For a reproducible sample, use the following commands at separate stages. Keep the baseline outside Git. Set KEY to a test PNG under `drill/` and FIRST to its initial S3 version ID. Run the first command before backup, keep the test portfolio unchanged through the backup, then upload a different version to that same key. Run the second after restoring the backup to a separate ACTIVE table named `portfolio-app-<suffix>`. It compares the full public row, revision and original image checksum and requires a newer current object. Check the restored table's source backup separately.

```bash
python3 -B scripts/lab.py sample "$SLUG" "$KEY" "$FIRST" > "$HOME/cloudfolio-baseline.json"
# After the separate restore
python3 -B scripts/lab.py sample "$SLUG" "$KEY" "$FIRST" --restore "$RESTORED" "$HOME/cloudfolio-baseline.json"
```

## Session cost record

Keep a private copy of this row per session and lab. Compare the last closing credit with the next opening credit for retained resources or late charges. Reconcile any credit adjustments before summing spend. Record the planned USD 9.58 separately from measured use. Review at USD 10 and stop before USD 20.

| Lab alias | UTC start and end | Active hours | Opening and closing credit | Session spend | Between-session charges | Total USD | Teardown evidence |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pending | | | | | | | |

## Viva and submission

Book and confirm the viva slot. Submission is due 24 hours before the confirmed time. Start the lab at least an hour before rehearsal. Check DNS, both health targets and the demo account. Open the app, dashboard, targets and activity history. Start the approved scaling test early, then demonstrate publish and private draft isolation. Show capacity and recovery only when observed. Keep redacted evidence ready as a fallback. Run two timed rehearsals.

Submit the group report with the live URL, private test access and repository link, two individual PDFs and slides. Use the course's private submission channel for credentials. Follow the [teardown instructions](../infra/README.md) after the demo.
