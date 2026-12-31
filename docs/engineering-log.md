# CloudFolio engineering log

## 2026-12-28 · [#1](https://github.com/JaedenTYY/Cloudfolio/issues/1) · API and storage design

**Goal.** Let Jaeden build the editor while Wai builds accounts and image handling. Both can work from the same [request examples](contract.md).

**Process.** Compared the four local guides with the router, configuration and README. Kept the existing API prefix and configuration names. Traced the operations users need before picking DynamoDB keys. Marked the previous task split as historical.

**Decisions and costs.** A shared session record lets either EC2 instance reject a revoked cookie, at the cost of database reads on authenticated requests. Passing uploads through Go allows validation and metadata removal but consumes memory on small instances. A public snapshot duplicates portfolio data but keeps unpublished edits private.

**Worked example.** Two browser tabs load revision 1. React sends the revision it actually loaded. The Go handler validates the payload and the service requests a conditional save. DynamoDB accepts the first write and advances to 2. The second write fails its condition. Go maps that conflict to HTTP 409 and React keeps the unsaved edits. The database enforces the check even when the requests reach different servers.

**AI assistance.** Codex compared the supplied guides and repository, drafted the contract and updated contributor guidance. The proposed payloads and limits await team review. No feature implementation or AWS deployment took place.

**Next review.** Walk through the contract checklist together. Record agreed values and add regression tests with the relevant feature tickets.

**Verification.** Parsed four JSON examples and counted 15 proposed routes. Confirmed all four guides are ignored. `make lint`, `make test` and `make build` passed for the existing scaffold. These checks do not exercise the proposed API.

## 2026-12-29 · #1 · API failure cases

Codex drafted proposed limits and traced concurrent saves, slug conflicts, private image access and partial deletion. Revisions can restart when a portfolio is recreated. Pairing draftId with revision prevents an old tab from overwriting or deleting a replacement. A durable deletion marker lets another server resume interrupted cleanup.

Verified five JSON blocks and 15 distinct method/path pairs. Lint, tests and build passed for the scaffold. Team review and endpoint tests remain pending.

## 2026-12-29 · #2 · AWS client bootstrap

Codex added SDK v2 clients and a Go setup command so local development needs Docker without the AWS CLI. The loopback override affects DynamoDB only. The first attempt on occupied port 8000 returned 405. On port 18000 the emulator accepted repeated table initialization and schema checks. After stopping it, the built binary returned 200 for /healthz and the embedded SPA on 18080 (8080 was occupied). Lint, race tests, frontend tests and build passed. No live AWS operations. Second laptop verification remains open.

## 2026-12-29 · #5 · Portfolio API

Codex implemented six routes, conditional draft writes and atomic snapshot changes. The API checks image ownership in each save or publish transaction, allowing 97 distinct images to leave space for the draft and two slug operations. Deletion records the original version before clearing images so another instance can retry. The bulk cleanup signature now includes this version. Fake login is opt-in on loopback and cannot delete S3 objects.

Verified make lint, make test with race detection and DynamoDB Local, and make build. The local HTTP test on 18085 returned 200 and 409 for competing saves. The snapshot stayed unchanged. Unpublishing produced a public 404. A stale delete returned 412 and a valid delete returned 204. Repository tests exercised slug collisions, ownership checks and cleanup recovery with an HTTP stand-in for S3. Live AWS, real sessions (#4) and upload integration (#8) remain untested.

## 2026-12-29 · #4 and #8 · Identity and private media

Codex implemented Argon2id login, opaque sessions, CSRF, expiry and logout across devices, plus validated uploads and snapshot-scoped image access. Production forces secure cookies. DynamoDB Local and an HTTP S3 stand-in passed the registration, duplicate, session, upload, reference protection, public image and logout checks. Lint, race tests and build passed. Direct bucket denial still needs evidence in the lab.

## 2026-12-29 · #3, #6, #7 and #11 · Browser workflow

Codex added React authentication, an editor and a shared preview/public renderer. A local Chromium test on port 18086 used Go with DynamoDB Local. It registered a synthetic user, saved and reloaded a draft, published it, checked a signed-out 375 px viewport, unpublished and signed out everywhere. [Login](evidence/local/login.png) · [Editor](evidence/local/editor.png) · [Public mobile view](evidence/local/guest.png). These are local captures. React tests used a simulated image response. Production S3, HTTPS and load balancing remain unverified.

## 2026-12-29 · #9, #10, #14 and #15 · Infrastructure preparation

Codex adapted the supplied templates and release scripts to the repository. Deployment uses the actual Go environment names and embedded asset path. Versioned releases include a checksum. cfn-lint passed for all three templates in us-east-1, bash syntax checks passed and a local build produced a checksum-verified static Linux amd64 binary. No deployment, CloudWatch delivery, TLS, alarm or rollover result is claimed.

## 2026-12-30 · #8, #11 and #16–21 · Verification and reporting

Codex exercised the Go binary with DynamoDB Local and a loopback Moto S3 emulator. A Chromium session uploaded and replaced an image, reloaded the saved draft and displayed the published image in a separate mobile context. Two local processes shared sessions. Private access, removal and snapshot checks passed. The regression suite now covers rejected oversized files, replacement preview, cross-account denial and missing CSRF. Lint, race tests with the local table, seven React tests and the production build passed.

The [group report](group-report.md), [lab record](lab-evidence.md), [Jaeden notes](jaeden-report.md) and [Wai notes](wai-report.md) separate observed local behavior from required deployment evidence. The local presentation uses the project's browser captures. Actual cost, live AWS results, personal reflection and submission remain outstanding.

## 2026-12-30 · #2, #10, #14, #18 and #19 · Jaeden’s local verification

Codex built revision 89959ab, verified native port 8080 over IPv6 and measured three Linux restart trials. Moto exercised DynamoDB backup and isolated restore plus retrieval of an older S3 object version. See the [results](lab-evidence.md) and [individual draft](jaeden-report.md). Personal reflection and real AWS timings require separate evidence. No live infrastructure changed.

## 2026-12-30 · #31 · Claude Code review follow-up

Codex implemented fixes from Claude Code's review of #22–30. The workflow now records an independent read-only Claude review before Codex verifies the change and merges the checked PR. Claude reviewed the editor, API, rollout, CI and storage changes in two batches. Follow-ups included upload-specific conflict feedback, a CI check for the reservation test, recovery when a public row is missing and prompt retry of interrupted removals.

The repository reserves metadata before S3 writes so an interrupted upload remains discoverable. Cleanup protects both saved copies and checks the draft version again before removal. A bounded pass on later uploads avoids adding a scheduler to the lab. The trade-off is that inactive accounts may retain unused images. CloudFormation now waits for instance readiness instead of advancing after a fixed delay.

Local checks covered DynamoDB Local, simulated S3, the built React editor in Chromium, race tests, lint and build. Offline template checks simulated hello and application success, boot failure, unhealthy targets, local health failure and helper installation failure. No AWS resources changed. Verify actual signals, lab permissions and rollback under #12 and #14.

## 2026-12-30 · #33 · Week 11 design check

Codex checked the seven functional requirements and six quality targets against the architecture document. The [design check](design-check.md) separates local measurements from the six live drills. Existing sort keys remain compatible. New writes add private timestamps and publication revision. The credential flow now requires a CSRF challenge, access logs omit personal data and the dashboard tracks DynamoDB throttling. The local walkthrough used DynamoDB Local, Moto and Chromium. Live lab measurements, backup evidence and actual credit usage remain pending.

## 2026-12-30 · #34 · Private résumé export

Optional extension outside the CSC3074 assessment. Codex added a selection step over the editor's typed draft. The preview and PDF share the selected text. No server route, storage write, account email or AI-generated content is needed. Direct download uses a lazy-loaded pdfmake bundle. Browser printing remains available when the bundled font cannot represent the text or the download fails.

Chromium downloaded synthetic one- and two-page A4 samples. Poppler extracted the selected text in preview order, ignoring whitespace. A mixed-script sample initially placed a Chinese character after the headline during extraction. A different print font fallback preserved the order on the test Mac. Check other platforms, fonts and actual employer parsers separately. No screening outcome is guaranteed.

## 2026-12-30 · #37 and #38 · Release checks and guided editing

Codex reproduced HTML 200 for a missing JS file. The fix keeps /healthz process-only and tests actual asset responses separately at startup, in CI and on demand. A release label compiled into the binary lets the team check rollback. The browser retries initial asset errors twice without reloading an active draft. Form validation now points to the name, URL or slug that needs attention. Sharing uses the published slug during edits. A missing image leaves the remaining profile readable.

The [verification record](lab-evidence.md) covers the local browser, 20-reader, simulated recovery and two-process rehearsals. A local rehearsal cannot confirm Learner Lab permissions or the deployed targets. Capture those results, actual costs, student contributions and personal reflections separately.

## 2026-12-31 · #40 · Sign-up feedback and expiring sessions

Codex updated both forms and added local password feedback. The Go service checks new passwords independently, preserving access for existing accounts. A one-hour JWT replaces the 24-hour opaque cookie. Checking a shared DynamoDB record costs a read but preserves immediate revocation on either instance. A signing key used once per login avoids distributing a private key in the lab.

Go tests covered signature verification, expiry, rejection of weak sign-ups and legacy sign-in. A React test advanced the clock through expiry and recovered an unsaved name after sign-in. Check the rollout on both HTTPS targets before recording lab evidence.

## 2026-12-31 · #42 · Editable addresses and QR sharing

Codex added display-name suggestions and local QR generation. A suggestion is provisional until the existing Go publish transaction claims the address. Sharing uses the server-confirmed address so a rejected rename cannot give a visitor a draft URL. The PNG is generated in the browser to avoid an external QR service.

Claude Code audited the UI and flagged distant feedback, silent address changes, small touch targets, heading levels, account menu behavior and inconsistent page styles. Codex addressed those findings. Chromium verified clipboard fallback, same-name conflicts, cancelled and successful renames and withdrawal. An independent decoder read the link from the downloaded PNG. Automated accessibility checks found no violations on the tested sign-in, editor, mobile preview and status views. Confirm phone scanning on the actual HTTPS origin during #16.

## 2026-12-31 · #44 · Design polish and link previews

Codex applied the supplied design checklist to the existing React and Tailwind components. Shared colors, aligned columns, a consistent icon set and visible focus rings carry across the editor, sharing, sign-in and status views. The published page and private preview still use the same renderer. The résumé keeps its print-specific type and spacing. Short transitions run only when reduced motion is off.

The Go SPA handler supplies absolute image links in the initial HTML for crawlers. A single 1200 × 630 branded card avoids database calls and keeps personal details out of link previews. It uses the CloudFolio logo and the landscape from the sign-in page. If the branding changes, update the favicon and preview PNG together.

Local Chromium checks covered keyboard navigation, long content at 320–1640 px, clipboard fallback, QR decoding, résumé download and the preview image without JavaScript. Go tests cover local HTTP, direct TLS and TLS termination at the load balancer. Verify the card on the public HTTPS domain after deployment.

## 2026-12-31 · #46 · Month ranges and a compact editor

Codex replaced the free-text Period input with a shared React picker for Experience and Education. Each month has an integer index so the editor can compare dates without introducing time zones or an arbitrary day. The existing string keeps older portfolios readable and lets the public page and résumé use the same dates without a database migration. A structured API would be useful if the server ever needs to sort entries by date.

The desktop workspace uses 90% of its previous width, capped at 1,296 px. Tighter spacing and fewer nested panels leave the text and mobile controls readable. A local Chromium walkthrough covered nine widths from 320 to 1,640 px, keyboard dismissal, save and reload, publication and résumé export. Check the year selector on a physical phone during the deployment rehearsal.

## 2026-12-31 · #48 · Editing longer text

Codex removed the visible revision counter and duplicate save banner. The toolbar announces unsaved changes and briefly confirms a save. React still sends the revision to Go so a stale tab cannot overwrite newer work.

Bio and project descriptions start at two lines. CSS sizes them to their contents. A ResizeObserver handles wrapping and reopened sections in browsers without that CSS feature. Chromium checks at seven widths covered native sizing and a simulated fallback. A sample bio grew from 64 to 184 px and shrank to 64 px after deletion. The long preview exposed a keyboard scrolling issue, so it now accepts focus and Page Down. Mobile and desktop accessibility scans passed after the fix. Physical phone testing remains part of rehearsal.
