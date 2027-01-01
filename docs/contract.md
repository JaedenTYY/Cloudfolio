# CloudFolio API and storage contract

**Draft for [issue #1](https://github.com/JaedenTYY/Cloudfolio/issues/1) · 29 December 2026 · Jaeden and Wai**

Health and the six portfolio routes are implemented. Account and image routes are implemented. Each account owns one portfolio. React calls relative paths through typed functions in `frontend/src/lib/`. Go derives the owner from the session. Reject client-supplied ownership fields.

## HTTP conventions

Prefix every route below with `/api/v1`. Use JSON with camelCase keys unless specified. A dash means no body. Return `Cache-Control: no-store` for session, portfolio and image responses. Unknown API routes keep the existing 404 body `{"error":"not found"}`. The public React route `/p/{slug}` serves the SPA, which fetches the public JSON separately.

For known routes, switch on the stable code. Display the safe error message. Never expose SDK errors or credentials.

```json
{"code":"revision_conflict","error":"The draft changed. Reload before saving."}
```

| Status | Codes |
| --- | --- |
| 400 | invalid_input, weak_password, wrong_password, same_password |
| 401 | invalid_credentials, unauthenticated |
| 403 | csrf_failed |
| 404 | not_found (includes another owner's image) |
| 409 | email_taken, account_changed, revision_conflict, upload_conflict, slug_taken, image_in_use, deletion_pending |
| 412 | precondition_failed |
| 413 / 415 | too_large, image_limit / unsupported_media |
| 500 / 503 | internal_error / unavailable, cleanup_incomplete |

## Accounts · Wai

| Method and path | Body | Success |
| --- | --- | --- |
| GET /csrf | — | 200 csrfToken and short-lived pre-authentication cookie |
| POST /register | credentials | 201 identity, then sign in |
| POST /login | credentials | 200 session and Set-Cookie |
| GET /me | — | 200 session |
| POST /logout | — | 204, revoke session and clear cookie |
| POST /logout-all | — | 204, increment sessionVersion and clear cookie |
| POST /password | currentPassword, newPassword | 200 session and Set-Cookie |

Credentials contain email and password strings. The registration response is the identity alone. Login and /me return the same session shape. Logout endpoints return an empty body. On 401, clear the cached identity and ask for sign-in while preserving unsaved edits.

**New passwords** must contain at least 8 Unicode characters after trimming outer whitespace and fit within 256 UTF-8 bytes before trimming. Reject the email address, common choices, exact repetitions and strings containing fewer than four distinct characters after case folding. Hash the original password with Argon2id. Sign-in still accepts existing 8–256 byte passwords. The browser estimates Weak, Fair or Strong locally. Go enforces the registration policy even when the caller skips the form.

**Changing a password** requires a session, the CSRF token and the current password. The new password follows the same policy and must differ from the current one. One transaction stores the new salt and hash, increments sessionVersion and creates a replacement session, so every other session ends and this browser stays signed in for another hour. The write is conditional on the previous sessionVersion. If another change or global sign-out finished first, return 409 account_changed and ask for sign-in. A wrong current password returns 400, not 401, because the session is still valid. There is no reset for a forgotten password.

**Session lifetime** is one hour from login. The cookie lasts 3,600 seconds. The JWT exp claim and DynamoDB expiresAt share a Unix timestamp in seconds. At that deadline Go returns 401 unauthenticated even if DynamoDB has yet to delete the row. Activity never extends the deadline. React prompts for sign-in and keeps the current draft in the open tab until the same account resumes or the user discards it.

Credentials example (fictional test data)

```json
{"email":"student@example.com","password":"example-only-passphrase"}
```

Identity contains only userId and email. A session adds csrfToken, expiresAt and expiresIn. React uses expiresIn (seconds left on the server) for its timer so a fast device clock cannot lock out a fresh login. Development fake login omits the timing fields.

```json
{"userId":"u1","email":"student@example.com","csrfToken":"example-only","expiresAt":1800003600,"expiresIn":3600}
```

Before registration or sign-in, call GET /csrf. Keep the returned cookie and send its JSON csrfToken as X-CSRF-Token on both credential requests. The cookie lasts ten minutes and is cleared on successful login. After sign-in use the csrfToken in the login response for subsequent writes. The challenge, registration, login and public reads are anonymous. Require a valid session everywhere else. Check same-origin requests for writes, including register and login. Require `X-CSRF-Token` matching the session on authenticated writes. React obtains it from login or /me.

Send the signed JWT only in the `cloudfolio_session` cookie with HttpOnly, SameSite=Lax, Path=/ and Secure on AWS. The service generates an Ed25519 key pair per login, signs once and discards the private key. Look up the SHA-256 digest of the exact token and verify its EdDSA signature with the stored public key. Check issuer cloudfolio, audience cloudfolio-api, subject userId, issued time and expiry. Allow up to five seconds of clock skew for issuance across EC2 instances. Reject expired sessions and mismatched sessionVersion on every request, even before DynamoDB TTL cleanup. Read current session and user records consistently.

**Rollout** replaces the previous opaque cookie format. Use the same release on both targets before testing sign-in. Old and new servers reject each other's session cookies. Users sign back in once. No account migration or new deployment secret is required.

## Portfolio · Jaeden

| Method and path | Body | Success |
| --- | --- | --- |
| GET /portfolio | — | 200 draft envelope or 404 before first save |
| PUT /portfolio | revision and portfolio, plus draftId on updates | 200 draft envelope |
| POST /portfolio/publish | draftId, revision and slug | 200 draft envelope |
| POST /portfolio/unpublish | draftId and revision | 200 draft envelope with null publishedSlug |
| DELETE /portfolio | If-Match header with quoted draft ID and revision, no body | 204 after cleanup |
| GET /public/{slug} | — | 200 portfolio object only, or 404 |

First save sends a full replacement. Use empty arrays for absent lists, empty strings for optional text and null for absent images. Require a nonblank displayName. Keep the UTF-8 JSON portfolio below 100,000 bytes. Accept only HTTP(S) links, nonblank skills and up to 97 distinct owned image IDs per portfolio. Slug changes reserve three transaction slots.

```json
{
  "revision": 0,
  "portfolio": {
    "profile": {"displayName":"Ada","headline":"Student","imageId":"img1"},
    "bio": "I build web apps.",
    "skills": ["Go","React"],
    "experience": [{"company":"Example","role":"Intern","period":"2026"}],
    "education": [{"school":"Sunway","qualification":"BSc","period":"2024–2027"}],
    "projects": [{"title":"CloudFolio","description":"Portfolio builder","url":"https://example.com","imageId":null}],
    "links": [{"label":"Website","url":"https://example.com"}]
  }
}
```

For creation send only the two top-level fields shown above. For subsequent saves, publish and unpublish include the returned draftId as well. Check it alongside revision in each conditional write. A mismatch returns 409 revision_conflict. Require all portfolio keys and the illustrated types. Revision is a nonnegative integer. On PUT send no owner ID, slug or account fields. An owner GET or successful save, publish or unpublish returns the same shape plus publishedSlug and a server-generated draftId unique to this draft lifetime. Send the draftId and revision as a quoted ETag on owner draft responses, for example `ETag: "d1-1"`. React can reuse that header value verbatim for DELETE. Missing or malformed If-Match returns 400 invalid_input.

Experience and education keep a single `period` string. For new entries the editor writes an empty string, a start month such as `Sep 2024`, a range such as `Sep 2024 – May 2025`, or `Sep 2024 – Present`. The picker allows the same month at both ends. Editing one side of an older range preserves the other side, even if it only specifies a year. The API still accepts existing free text. The editor preserves it until the owner edits the dates, and the public portfolio and résumé display it as saved.

The editor suggests a public address from the display name, folding accents and separating words with hyphens. Very short names get a suffix. A name with no ASCII letters or digits gets a stable, editable code based on its first characters. An explicit edit takes precedence. Changing the display name never silently renames a published page.

Only a successful publish reserves an address. Saving a draft leaves the address edit in the open tab. The QR code and clipboard both use the current origin and the publishedSlug returned by Go. A failed rename leaves the old link and QR code active. A successful rename releases the old slug with no redirect. The browser generates the QR PNG locally.

The response repeats the portfolio with revision 1 and adds `"draftId":"d1"` and `"publishedSlug":null`. Preview uses the owner's draft. Publish with `{"draftId":"d1","revision":1,"slug":"ada-dev"}`. The response now has revision 2 and publishedSlug "ada-dev". Slugs match `^[a-z0-9]+(-[a-z0-9]+)*$` and are 3–40 characters. Unpublish with `{"draftId":"d1","revision":2}`. Delete at revision 3 with `If-Match: "d1-3"`. A mismatched draft ID or stale revision in If-Match returns 412 precondition_failed.

Revision 0 means create only. Every successful save, publish or unpublish increments the revision. On a stale JSON revision return 409 and keep local edits in React. Never automatically retry with a newer revision. On DynamoDB transaction contention the repository retries once with identical conditions. Persistent contention returns 409 revision_conflict. Draft edits leave the live snapshot untouched. Public responses allow only the portfolio fields above, excluding account email, owner ID and session data.

## Images · Wai supplies the component and Go operations

| Method and path | Body | Success |
| --- | --- | --- |
| POST /images | raw JPEG, PNG or WebP bytes with matching Content-Type | 201 `{"imageId":"img1"}` or 409 upload_conflict for concurrent writes |
| GET /images/{id} | — | 200 image bytes with stored MIME type |
| DELETE /images/{id} | — | 204, or 409 if used by draft or live snapshot |
| GET /public/{slug}/images/{id} | — | 200 image bytes only if referenced by this live snapshot, otherwise 404 |

The React upload component returns the ID to the editor. Cap the request at 2,097,152 bytes before reading. Check actual type and dimensions before full decode. **Proposed limit.** Require positive dimensions, at most 4096 pixels per side and at most 4,000,000 total pixels. Reject either excess with 413 too_large. For example, 2000 × 2000 fits and 3000 × 2000 fails even when compressed below the byte cap. Four million RGBA pixels alone take 16 MB before decoder and encoder buffers. Re-encode to JPEG or PNG to strip metadata. Store in private, versioned S3 at `images/{ownerID}/{imageID}` using random IDs. Reserve a pending metadata row before sending bytes to S3. Only mark it ready once S3 succeeds. A pending row cannot be opened, saved or published. Never return raw S3 keys or accept a user-provided storage path.

Each account may hold 256 images including pending uploads (413 image_limit). Two disjoint snapshots can use 194 images, leaving 62 slots for editing. Each reservation checks the per-owner upload generation. If simultaneous uploads race, one can receive 409 upload_conflict and should retry with a fresh count. The editor discards superseded unsaved uploads. After saving, republishing or withdrawing a page, remove detached images only if neither saved copy references them and the draft version still matches. Each new upload also attempts bounded cleanup of unreferenced images older than 24 hours, including failed reservations. Interrupted removals are eligible for retry immediately. Legacy rows without timestamps are eligible if unreferenced. This is opportunistic cleanup, so inactivity can delay reclamation. The quota counts current metadata rows, not retained S3 versions.

Go storage operations

```go
OpenImage(ctx context.Context, ownerID, imageID string) (body io.ReadCloser, contentType string, err error)
DeleteAllImages(ctx context.Context, ownerID string, version portfolio.Version) error
```

The caller closes the stream. The portfolio repository owns version-checked bulk deletion. Uploads must store objectKey and condition their metadata writes on the absence of the DELETING marker. Session middleware must set the Gin key `userId` and verify CSRF on writes. Public reads resolve ownerID from the snapshot after checking membership. Make cleanup retryable. Deleting a portfolio removes the live slug and draft, then cleans up all owner images. A failed cleanup must remain recoverable before allowing a new portfolio. Versioned S3 retains prior versions for recovery.

## DynamoDB access patterns

Use the existing DYNAMODB_TABLE_NAME and S3_BUCKET_NAME settings in us-east-1. One on-demand table uses string partition key PK and string sort key SK. Braces mark substitutions. No scan or secondary index is needed.

| Operation | PK | SK | Stored attributes |
| --- | --- | --- | --- |
| Resolve normalized email | EMAIL#{trimmed lower-case email} | LOCK | userId |
| Check password and session version | USER#{userId} | PROFILE | email, Argon2id passwordHash, sessionVersion, createdAt |
| Authenticate cookie | SESSION#{tokenHash} | SESSION | userId, sessionVersion, csrfToken, verifyKey (binary), expiresAt (Unix seconds, number) |
| Read or replace draft | USER#{userId} | DRAFT | draftId, revision, portfolio, publishedSlug, updatedAt |
| List or retrieve images | USER#{userId} | IMAGE#{imageId} | objectKey, contentType, sizeBytes, createdAt, optional uploading or removing |
| Serialize upload reservations | USER#{userId} | UPLOADS | lastUpload |
| Resolve public page | SLUG#{slug} | PUBLIC | ownerId, portfolio snapshot, revision, publishedAt |

- Register by creating the email lock and profile in one conditional transaction. Concurrent signups for one normalized email yield one winner.
- Save by checking the revision in the write itself. A separate read and unconditional write lets two tabs overwrite each other.
- Publish in one transaction. Check the draft revision in its update, put a snapshot only if the slug is free or already owned, and delete the previous slug only when changing names. Check ownership on deletion. A failed transaction preserves the previous page.
- Unpublish and delete remove the owned slug atomically with the draft change. Use consistent snapshot reads so removed pages stop resolving. Query image metadata by owner and SK prefix, following pagination.

## Failure cases for React and Go

| Scenario | Expected server result | React behavior |
| --- | --- | --- |
| Two tabs save revision 1 | First save returns 200 with revision 2. Second returns 409 revision_conflict. | Keep the losing tab’s edits and offer to load the latest draft. |
| Two owners publish the same free slug | One 200 and one 409 slug_taken. The losing owner’s existing page stays live. | Keep the draft and prompt for another slug. |
| Visitor requests an image added after the last publish | 404 not_found even if the owner can see it in preview | Show a placeholder. |
| Delete uses an old ETag | 412 precondition_failed, no data removed | Reload and ask the owner to confirm again. |

### Proposed recovery after partial deletion

DynamoDB and S3 cannot commit a single shared transaction. Make progress durable so any instance can resume.

1. In the conditional transaction that removes the draft and slug, write a marker at `USER#{userId} / DELETING` with the deleted draftId and revision. Block new draft creation and image metadata writes while the marker exists. Check the marker inside those writes. Return 409 deletion_pending on blocked writes and owner draft reads.
2. Delete each S3 object before removing its metadata. Treat already absent objects as cleaned up. If cleanup fails, keep the marker and remaining metadata. Return 503 with the following body. The public page already returns 404.

```json
{"code":"cleanup_incomplete","error":"The page is offline. Retry deletion to finish image cleanup.","draftId":"d1","revision":3}
```

3. React offers a retry with the same `If-Match: "d1-3"`. A 409 deletion_pending response also includes the deleted draftId and revision so a refreshed tab can resume. Only a matching marker authorizes resuming cleanup. When all images are gone, remove the marker and return 204. With neither draft nor marker, return 404. Never automatically retry against a newly created draft. A new draft gets a fresh ID even if its revision repeats, so a delayed delete cannot erase it.

## Joint review before closing #1

- [ ] Jaeden and Wai confirm payloads, limits, slug rules, raw upload format and Go signatures.
- [ ] Review the one-hour session, image limits and deletion recovery above.
- [ ] Walk through two tabs saving revision 1, two owners claiming one slug, and a visitor requesting a draft-only image. Expected outcomes are one successful save, one slug owner and a 404.
