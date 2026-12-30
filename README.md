# Shipfold · free tier

The intended console is **https://shipfold.tesserix.app**. DNS and origin routing are unverified. Reserve this host for Shipfold. Only trusted first-party code may run here.

## Current implementation

**Console preview** — The separate cmd/console binary serves the project form and GET and POST /api/projects. Build with APP=console as a Docker build argument. Give it its own control database and apply migrations/001_console.sql there. The latest 20 drafts are scoped to a browser cookie. A UUID request key deduplicates retries. Keep this behind private access until workspace authentication and authorization are available. Saving a project never contacts AWS.

This repository contains the **Notes starter**, the first workload Shipfold should deploy. The private console saves drafts. AWS provisioning and the automated migration runner are planned. The starter embeds its UI in a Go binary, listens on port 8080 and requires an HTTPS reverse proxy. Use a project-scoped OpenBao-injected DATABASE_URL with verified TLS and a restricted runtime role. A migration principal applies migrations/001_notes.sql before serving. Grant the runtime only schema usage, SELECT and INSERT on notes, and usage on its identity sequence if needed.

GET /ready probes database access. GET /api/notes establishes a host-only browser cookie and returns the latest 20 notes. POST /api/notes accepts a JSON text field of up to 500 characters. Browser separation is a demo convenience, not tenant authentication. Clearing the cookie loses access without deleting the rows. Keep this demo private until retention, quotas, edge throttling and access control are configured.

The Verify Shipfold workflow uses a disposable PostgreSQL service on a GitHub-hosted runner. It checks migration replay, input validation, reconnect persistence and browser isolation. It does not deploy infrastructure. Capture the initial go.mod and go.sum from hosted dependency resolution before releasing.

## Platform proposal

**Decision proposal** · A developer signs in, selects a supported GitHub starter and clicks **Deploy**. They receive one HTTPS URL where they can create a note, reload and see it persist. No AWS console, database password, YAML or DNS settings.

Start with an invite-only pilot for Tesserix teams. The first customer pilot uses the same reviewed starter. Opening builds to arbitrary customer code requires separate build isolation and abuse controls.

## What the developer sees

    New project                                      Free
    Source       Notes starter · main                 Change
    Project      notes-k7p3                           Edit
    Included     Web UI + API + private PostgreSQL
    Capacity     1 running task · up to 7 under load
    Cost         $0 to you                            Deploy

    Deploying notes-k7p3
    ✓ Source verified    ✓ Built    ● Applying schema    ○ Starting
    View progress

    Live          Open app     View logs     Redeploy

Show the actual generated URL and revision when live. On failure show the failed step, safe diagnostic and next action. Retry resumes the same deployment. Keep the current URL serving the last healthy revision. Announce changes to assistive technology and never rely on colour alone.

[Vercel Git](https://vercel.com/docs/git) connects a repository and deploys pushes, with previews for branches. [Postgres](https://vercel.com/docs/storage/vercel-postgres) comes through a Marketplace integration. Our first release bundles the database by default and supports one branch, one environment and manual redeploy. Previews, automatic pushes, SQS, paid tiers and per-customer AWS accounts come later.

## Smallest architecture

    Developer → static console → authenticated API Gateway + Lambda
                                        ↓
                           project and deployment records
                                        ↓
                            managed deployment workflow
                                        ↓
    GitHub App → hosted build → ECR digest → migration task → ECS Fargate
                                                                  ↓
    Visitor → shared HTTPS load balancer → project task → project database

- **Console** uses a private S3 origin behind CloudFront. Authenticate with an established OIDC provider. Use a separate registrable domain for tenant apps to isolate console cookies.
- **Backend** derives workspace membership from authenticated identity and checks every action. A GitHub App reads only the selected installation and repository. Resolve a pinned commit before building. Start with a trusted template built in GitHub-hosted CI using scoped OIDC. Never give tenant builds platform credentials.
- **Runtime** serves the compiled static UI and same-origin /api from one container per project. One shared ECS cluster, one service per project, no EKS. Use a wildcard certificate, exact host rules and a default deny response. Private tasks accept only load balancer traffic and cannot reach management services or peer tasks. Restrict outbound access. No AWS task permissions by default.
- **Database** uses one private encrypted RDS PostgreSQL instance in the pilot account. Give the control plane its own database. Give each workspace/project pair a separate database, owner, migration role and restricted runtime login. Revoke PUBLIC connection, temporary and schema creation privileges before granting specific access. No shared app credentials, ownership or administrative roles. Limit connections and statement time. Use project-scoped OpenBao paths and workload identities. Never return secrets to the browser or store them in deployment records.
- **Capacity** starts at one task per live app, scales on measured load to seven, and requires an account-wide admission cap. At 10 live projects that means 10–70 tasks before rollout headroom. Limit pool size so peak tasks including rollouts fit the database connection budget. Shared RDS offers logical isolation only. Monitor per-database size, CPU and I/O. Pause new admissions under pressure.

Free refers to customer price. Fargate at minimum one, RDS, load balancing, networking and logs cost money when idle. Estimate regional costs and set a pilot spend ceiling before provisioning. Budget alerts alone do not cap spend. If idle cost dominates, evaluate Lambda for the starter API separately.

## API and recovery

1. POST /projects accepts a starter or authorized repository reference and optional display name with an idempotency key. Use a unique workspace/key constraint and request hash. Return the prior result on replay, conflict on changed input. Generate an immutable project ID and globally unique DNS slug with collision retry. Derive SQL identifiers from internal IDs.
2. In one transaction persist project, deployment and pending work. Return 202 with IDs. A scheduled dispatcher claims pending work and starts a named Step Functions execution. Reconcile interrupted starts by deployment ID. Serialize deployments per project.
3. Verify source, build, allocate database and run a one-shot Fargate migration scoped only to that database. Record checksums under a database lock. Apply forward-compatible changes transactionally. On ambiguous failure inspect the ledger before retry. Block destructive migrations.
4. Start the pinned image and verify readiness including a database probe before directing traffic. Persist step results and resource identifiers. Retry transient errors with bounded backoff. Preserve data on failure and flag orphaned resources for review.
5. GET /projects/{id}/deployments/{deploymentId} returns authorized progress, redacted errors and live URL. POST /projects/{id}/deployments creates a revision using the same database. The console polls the status endpoint.

## First acceptance tests in hosted CI

- Deploy Notes, save a note, redeploy and verify persistence through the public URL.
- Repeat a timed-out request and verify one service, database and migration ledger entry.
- Deploy another workspace with the same display name. Deny cross-workspace status reads, database connections, secret reads and network access to the other task.
- Fail a migration and a readiness probe independently. Verify the previous app still serves its data and retry does not duplicate changes.
- Simulate quota exhaustion and verify refusal before billable resources are allocated.

## Provisioning boundary

Use tesserix/aws-foundation for Organizations, baseline controls and shared RDS ownership. Its README lines 71–80 describe the shared development model. Verify live isolation before reuse. Do not connect external customers to existing internal development data. A new pilot account needs an approved root mailbox, regional cost estimate, audit logging, restricted deployment roles, backup and restore verification, and spend alerts before customer onboarding.
