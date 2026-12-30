# Shipfold design review

**Draft · 30 December 2026 · No design decisions approved**

Shipfold would let a developer launch a website, API and PostgreSQL database without opening AWS, choosing instance sizes or handling credentials. The proposed first milestone is an invitation-only Notes pilot. Its purpose is to prove that a developer can launch, save data and safely deploy again. Hosting a customer's own application is a separate milestone.

**Review question** — Is one always-running task per live project affordable enough to justify a simple ECS deployment model? Decide this before committing to the runtime or promising a free plan.

## Read in order

| Review | Decision to make | Document |
|---|---|---|
| 1 | Who can launch what, and what does success look like? | [Product and user journeys](01-journeys.md) |
| 2 | Which services run once, and which scale per project? | [AWS architecture](02-architecture.md) |
| 3 | How do clicks, retries and failures turn into one deployment? | [API, data and deployment lifecycle](03-lifecycle.md) |
| 4 | Can one customer affect another? Can we recover their data? | [Security and PostgreSQL](04-isolation.md) |
| 5 | What will the pilot cost and how do we keep it available? | [Capacity, cost and operations](05-operations.md) |
| 6 | What evidence unlocks the next phase? | [Roadmap and decision record](06-review.md) |

## Starting point

| Area | Existing evidence | Proposed capability |
|---|---|---|
| Console | [Go console](../../cmd/console/main.go) saves browser-scoped drafts. Clearing the cookie loses access. | Authenticated workspaces, deployment progress and project management |
| Starter | [Notes](../../cmd/notes/main.go) serves a UI and API backed by PostgreSQL. | One reviewed version available to every invited workspace |
| Verification | [Hosted run](https://github.com/tesserix/shipfold/actions/runs/52667157139) passed build, database, browser isolation and container restart checks. | Cross-project isolation, AWS deployment, recovery and cost evidence |
| Infrastructure | No Shipfold account, RDS, ECS service or DNS change was created in this work. | Governed pilot account and HTTPS console at shipfold.tesserix.app |

The existing browser tests exercise HTTP handlers with cookies. They do not establish cross-tenant security or verify a deployed browser journey. The original [repository overview](../../README.md) includes an earlier architecture sketch. This review proposes a smaller first version using prebuilt images and the existing Go console. The old sketch remains a reference until decisions are recorded.

**Review boundary** — This packet authorizes no implementation, cloud change, purchase or rollout. Record feedback against the decision IDs in [the review log](06-review.md).
