# 3 · API, data and deployment lifecycle

[Review index](README.md) · Decisions D4, D5, D7

## One click, one durable operation

~~~mermaid
sequenceDiagram
  actor User
  participant UI as Console
  participant API as Project API
  participant DB as Control database
  participant Runner as Dispatcher and workflow
  participant AWS as AWS and PostgreSQL
  User->>UI: Deploy Notes
  UI->>API: Submit with stable request key
  API->>DB: Authorize and atomically reserve capacity, project, deployment and outbox
  DB-->>API: Commit IDs
  API-->>UI: Accepted with status link
  Runner->>DB: Lease pending work
  Runner->>AWS: Verify release and reconcile database
  Runner->>AWS: Apply pending migrations
  Runner->>AWS: Start candidate and verify readiness
  Runner->>AWS: Publish route and check HTTPS
  Runner->>DB: Record live revision and final outcome
  UI->>API: Read operation after reload
  API-->>UI: Live URL or actionable failure
~~~

## Proposed API surface

The current unversioned draft API remains a prototype. The following contracts are for review. Scope paths under /api/v1/workspaces/{workspace}. Authenticate first and authorize every object against membership. Never accept an account ID, role ARN, raw database identifier or secret path from the browser.

| Method and relative path | Intent | Expected result |
|---|---|---|
| GET /catalog | List entitled starters, services and limits | Supported release IDs, defaults and availability |
| POST /projects | Save draft or launch in one transaction | 201 draft or 202 with project, deployment and status URL |
| GET /projects/{project} | Resume after refresh | Current live release and latest attempt separately |
| POST /projects/{project}/deployments | Launch draft or request new revision | 202 referencing a single operation |
| GET /projects/{project}/deployments/{deployment} | Poll progress | State, timestamps, safe error, permitted action, URL when verified |
| POST /projects/{project}/deployments/{deployment}/retry | Resume recoverable failure | 202 for next attempt on the same operation |

Example first launch with a client-generated Idempotency-Key header, retained across network retries.

~~~json
{
  "name": "Field notes",
  "starter": "notes",
  "release": "approved-default",
  "plan": "free",
  "intent": "deploy"
}
~~~

The server resolves the default exactly once, freezes the release digest and plan version and derives all infrastructure settings. A replay returns the original IDs even if the default later changes. Same key with changed content returns 409. Other outcomes include 401 for absent identity, 404 for inaccessible projects, 409 for an active deployment, 422 for unsupported inputs, 429 for temporary quota pressure and 503 for unavailable dependencies. Return a safe error code, request ID and retry guidance.

## Data ownership and invariants

| Record | Required relationships and constraints |
|---|---|
| Workspace, membership | Stable identity issuer and subject, role, status. A user may belong to multiple workspaces. |
| Plan version, starter release | Immutable policy and image digest, approved schema bundle, allowed capabilities and maximum resource sizes. |
| Project | Workspace owner, immutable ID, editable name, globally unique generated slug, desired revision and current live revision. |
| Deployment and attempt | Project, immutable release, generation, state, step timestamps, failure code. At most one active generation per project. |
| Request and outbox | Unique workspace, operation and key, canonical payload hash, result IDs, lease expiry and delivery attempts. |
| Allocation | Project, kind, provider ID, desired and observed states, region, reserved capacity. Unique per project and resource purpose. |
| Migration ledger | In each project database, version, checksum, applied time and release. Control DB stores a summary only. |
| Event | Actor, action, correlation ID, safe outcome and timestamp. Exclude credentials and customer payloads. |

Generate names from opaque IDs and a short random suffix, with unique constraints and bounded collision retries. Keep display names out of SQL and IAM identifiers. Never silently recycle a retired hostname. A plan or catalog edit must not mutate an existing deployment.

## State and recovery

**Project** — Draft → Provisioning → Live. Track suspension and retirement as separate, approved operations. A project may remain Live while its latest deployment has failed.

**Deployment** — Accepted → Verifying → Preparing database → Migrating → Starting → Checking → Live. Any stage can end in Failed or Needs review. A retry increments the attempt and resumes from observed state.

| Failure point | Recovery rule |
|---|---|
| Request times out after commit | Look up the same key. Atomic quota reservation prevents duplicate capacity use. |
| Workflow start response lost | Reconcile deterministic execution name and recorded input before starting again. Expiring leases allow dispatcher recovery. |
| Resource exists after timeout | Verify account, region, ownership tags and immutable project ID. Stop on mismatch. |
| Migration outcome uncertain | Read ledger under lock. Never blindly rerun a potentially committed step. |
| Candidate unhealthy | Do not publish it. Preserve existing route, data and diagnostics. |
| Switch acknowledged but final write lost | Inspect actual routing and HTTPS health before recording success. Flag inconsistent state for operator review. |
| Old worker resumes | Compare generation and lease before writes and route changes. Reject stale operations. |
| Capacity remains after failure | Reconcile billable allocations before releasing reservations. Flag orphans for approved cleanup. |

Use bounded retries with jitter for transient failures. A proposed initial limit is three attempts per transient step and a 15-minute deployment deadline. Timeout moves the operation to review if provider state is uncertain. Automatic destructive cleanup, schema reversal and live rollback are excluded.
