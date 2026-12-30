# 4 · Security and PostgreSQL

[Review index](README.md) · Decisions D3, D5, D6, D8

## Threats to design against

A member might guess another project's ID, a faulty migration might damage another database, a compromised app might request platform credentials, or a high-traffic workspace might exhaust shared capacity. Protect customer data, deployment authority, platform availability and billing independently. The free tier shares physical resources, backup history and a failure domain. It cannot promise dedicated performance.

## Permission review

| Principal | Permitted | Explicitly excluded |
|---|---|---|
| Viewer | Read authorised project status and open allowed apps | Deploy, edit membership or retrieve secrets |
| Developer | Save drafts, deploy approved releases, retry safe failures | Change plan limits or manage cloud identities |
| Workspace owner | Manage members and request upgrades or retirement | Bypass operator approval or access other workspaces |
| Console API | Authorise, record intent and expose safe status | Database administration, account management or arbitrary role passing |
| Provisioner | Reconcile tagged resources under approved templates | Alter foundation controls or assume unrestricted roles |
| Migration task | Apply the approved bundle in one project schema | Access another database or manage cluster roles |
| Application task | Required data operations in one project | DDL, secret enumeration, peer traffic or control database access |

Use trusted OIDC identity, secure host-only cookies, CSRF protection for state changes, short sessions and membership revalidation. Require elevated authentication for privileged operations. Audit membership changes, deployment actions, approvals and access denials. Redact tokens, SQL parameters, customer content and secret values from all logs.

## Database provisioning sequence

1. Resolve workspace and project from the authorised operation. Record the assigned instance and immutable SQL identifier. Refuse a different binding on retry.
2. Use a narrowly scoped database provisioning service. Create a non-login owner, migration identity and runtime identity. Never issue a shared master credential to a project.
3. Create the database with connections initially disabled. Database creation runs outside a transaction. Reconcile ownership after ambiguous outcomes before continuing.
4. Revoke PUBLIC database CONNECT and TEMP privileges. Grant only intended identities. Audit every database including maintenance and control databases because PostgreSQL roles are instance-wide. Restrict default schema creation. Enable connections only after the database admission rules are safe.
5. In the target database, configure a dedicated schema, trusted search path and owner-specific default privileges. Give the runtime only necessary table, sequence and schema usage grants. Revoke unneeded function execution and disallow arbitrary extensions, role creation and privilege inheritance.
6. Supply credentials through product-prefixed OpenBao identifiers separated by environment and project. Use different workload readers for runtime, migration and provisioning. Bind readers to actual workload identity. Cover rotation writers, refresh and revocation. Never expose database URLs to the browser.
7. Apply the release's approved migration bundle. Verify both positive access and denial from a different project before publishing the route.

**Shared-instance limitation** — PostgreSQL role and database names may be visible in system catalogs. Use opaque names. Security groups only control access to the instance. Connection limits and statement timeouts reduce interference, but cannot enforce hard per-database storage, CPU or I/O quotas. Keep untrusted SQL out of this pilot.

## Migration contract

- Run one short-lived task per project and release, outside web startup. Acquire a per-database advisory lock with a timeout. Verify ordered versions and immutable checksums against the ledger.
- Apply transactional changes and the ledger entry in one transaction. Use lock and statement deadlines. A checksum mismatch, missing predecessor or non-transactional change stops automatic execution.
- Add compatible schema first, deploy compatible code, and consider removals only in a later reviewed operation. Old and new revisions must work with the expanded schema. No automatic down migration.
- On failure keep the last healthy route, capture safe diagnostics and decide whether to retry, repair forward or request an approved recovery. Every live data migration requires the applicable named approval.

## Backup and recovery rehearsal

RDS point-in-time recovery restores the shared instance into a new instance. It does not restore one database in place. In an isolated recovery network, restore to the selected time, restrict operator access, export only the authorised database, import into a clean target, rebuild grants, and validate record counts, application reads and cross-project denial. Treat the restored copy as containing all tenants' data. Record duration, restore point, operator and approval evidence. Cutover, replacement and cleanup each require the relevant approval.

Before onboarding customers, agree retention, recovery time, acceptable data loss and the handling of deleted data in shared backups. A successful backup job alone is insufficient evidence.

## Required negative tests

| Attempt | Evidence needed |
|---|---|
| Substitute workspace, project or deployment IDs | No metadata, events, logs or action leaked |
| Connect as A to B, control or maintenance DB | Connection denied with no role escalation path |
| Read another project's OpenBao namespace | Denied and audited |
| Send forged identity headers or bypass gateway | Rejected before reaching the app |
| Submit overlapping migrations or replay a committed version | One ledger entry and no duplicated changes |
| Saturate one project's pool | Other project and control-plane probes remain within approved bounds |

## Before customer-supplied code

Isolate builds in ephemeral workers without deployment credentials, shared writable caches or production network routes. Restrict source access to the chosen GitHub installation and commit. Verify provenance, image policy and dependency findings before promotion. Disable arbitrary privileged tasks, metadata access beyond the assigned role and unrestricted egress. Add abuse reporting, rate limits, suspension governance and incident response. Separate control data from untrusted workload infrastructure before admitting third-party apps.
