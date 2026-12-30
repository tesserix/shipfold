# 6 · Roadmap and decision record

[Review index](README.md)

**Status** — Open for design review. All phases below are proposals. No implementation or cloud activity is scheduled by this document.

## Review agenda

Read the journeys first. Walk through the happy path, then replay the same launch with a lost response, a bad migration and a full database. Review the monthly cost at idle before choosing the runtime. Record the decision, reviewer, date, rationale, unresolved risk and revisit condition for each row.

| ID | Decision | Suggested starting position | Who reviews | Status |
|---|---|---|---|---|
| D1 | What counts as a usable first release? | Invited teams deploy Notes and retain data across redeploy. Own-repository support follows. | Product and pilot users | Open |
| D2 | How much idle compute can we fund? | Price Fargate 1–7 against Lambda. Decide surge allowance, region, spend ceiling and maximum projects together. | Platform and finance | Open |
| D3 | Who can view apps and where are they served? | Private by default, OIDC, dedicated app domain and gateway. Keep shipfold.tesserix.app for the console. | Identity, DNS and security | Open |
| D4 | How much orchestration is justified? | Prebuilt reviewed starter, durable outbox and Step Functions. Compare with an existing supported orchestrator. | Platform | Open |
| D5 | What data may share an RDS instance? | Logical separation for trusted starters. Split control data before customer code. | Database and security | Open |
| D6 | What AWS boundaries and ownership apply? | Governed member account for pilot, foundation-managed shared infrastructure and scoped project reconciler. | Cloud and security | Open |
| D7 | What happens when deployment fails? | Preserve the previous route and database, resume safe steps, require review for ambiguous state. | Engineering and operations | Open |
| D8 | When can we invite external customers? | Require isolation, retention, cost, incident and recovery evidence. Decide service targets before commitments. | Product, security and operations | Open |

## Milestones and exit evidence

| Phase | Scope | Exit evidence |
|---|---|---|
| 0 · Design review | Resolve D1–D8 or explicitly defer and assign owners. | Recorded decisions, cost worksheet and agreed account, region and domain strategy |
| 1 · Trusted console | Replace browser-only drafts with authenticated workspaces. Decide how existing drafts expire. | Hosted tests prove object permissions, revocation, idempotency and accessible error handling |
| 2 · Pilot foundation | Account governance, network, secrets, database, audit and billing controls | Reviewed infrastructure plan, named approvals, verified identities, private connectivity and denied cross-project reads |
| 3 · First launch | Catalog, project API, database allocation, migration, runtime and HTTPS access | One invited user launches Notes, saves data and redeploys with one stable URL |
| 4 · Reliability | Failure injection, quota pressure, reconciliation, restore rehearsal and operational support | Two workspaces remain isolated during a failed deployment and load test. Restore evidence meets agreed targets. |
| 5 · Customer source | Selected GitHub installation, isolated builds, supported app contract and safe migration policy | A customer-owned repository deploys without platform credentials or access to other tenants |
| 6 · Paid isolation and services | Dedicated VPC and RDS, then managed accounts. Review SQS separately. | Reviewed economics, billing entitlements, upgrade recovery and tenant-specific governance |

## Extension review example — SQS

A developer chooses **Add queue**, enters a display name and selects a consuming service. The API resolves a versioned service definition, checks entitlement and capacity, generates a unique queue name, and records an allocation. The platform provisions an encrypted queue, dead-letter policy, alarms and only the necessary producer or consumer rights. Inject the queue URL as configuration. Keep long-lived AWS credentials out of application settings.

Review delivery semantics, duplicate handling, retention, message size, backlog cost and replay authority before exposing this service. Removing a queue containing messages requires a separately approved data-handling plan. Queue support is outside the first launch.

## Decision template

| Field | Record during review |
|---|---|
| Decision ID and date | |
| Reviewers and accountable owner | |
| Options compared against the same constraints | |
| Outcome and rationale | |
| Customer impact, cost and residual risk | |
| Evidence still required and owner | |
| Revisit trigger | |

Architecture approval does not grant permission to create accounts, migrate data, delete resources, rotate credentials or deploy to production.
