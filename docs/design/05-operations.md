# 5 · Capacity, cost and operations

[Review index](README.md) · Decisions D2, D6, D8

## What Free costs the operator

The proposed customer price is zero during the pilot. AWS still bills for running infrastructure. Approve a region, currency, monthly ceiling and maximum admitted workspaces before provisioning. No price or region is committed in this review.

**Sizing example only** — Assume a lightweight app task with 0.25 vCPU, 0.5 GiB RAM, three pooled connections, one running task minimum and seven maximum. Use 730 hours for a planning month. Validate sizes with a hosted load test. Control, gateway, migrations and rollout overhead are additional.

| Live projects | Minimum app task-hours per month | Peak steady tasks | Peak app connections | Minimum vCPU-hours |
|---:|---:|---:|---:|---:|
| 1 | 730 | 7 | 21 | 182.5 |
| 5 | 3,650 | 35 | 105 | 912.5 |
| 10 | 7,300 | 70 | 210 | 1,825 |

If ten projects run at seven tasks and one rollout starts a single candidate, the fleet reaches 71 app tasks and 213 possible pooled connections. One migration with its own connection brings this to 214 before console, operators and reserves. A full parallel replacement can require much more. Treat seven as the steady-state limit and decide whether temporary surge is permitted. If seven is an absolute limit, reserve a slot or queue deployment at saturation.

## Cost worksheet

| Line item | Monthly estimate method |
|---|---|
| Always-on compute | 730 × minimum app, console and gateway tasks × each task's regional hourly rate |
| Burst and deployments | Additional task-seconds by CPU and memory size, including candidates and migration jobs |
| PostgreSQL | Instance hours, storage, provisioned I/O if applicable, backup excess and restore drills |
| Network | Load balancer hours and capacity units, NAT or endpoint hours, processed traffic, IPs and egress |
| Platform | ECR storage, build time, workflow transitions, DNS, secrets infrastructure, logs, alarms and security services |
| Contingency | Recovery capacity, unexpected growth and operational reserve agreed by the owner |

Use [Fargate pricing](https://aws.amazon.com/fargate/pricing/), [RDS PostgreSQL pricing](https://aws.amazon.com/rds/postgresql/pricing/), [VPC pricing](https://aws.amazon.com/vpc/pricing/) and the [AWS calculator](https://calculator.aws/) for a dated estimate. Compare one, five and ten live projects in the same region with identical traffic and retention assumptions. Record idle, expected and sustained peak costs. Divide total monthly spend by active projects to expose subsidy per project.

If idle spend is too high, compare a static UI with a Lambda API against the running ECS task. Include cold starts, connection management, VPC access and unchanged RDS costs. Moving to any scale-to-zero model requires a decision on the one-task minimum.

## Admission and scaling

1. Proposed starting policy is one live app per invited workspace, one deployment at a time per project and one migration at a time across the pilot. Determine the global project cap from measured limits.
2. Reserve capacity transactionally before work. Include current and pending projects, rollout tasks, subnet IPs, Fargate vCPU quotas, database pools and budget. Reject new admissions when the worst-case commitments no longer fit.
3. Keep platform, recovery and admin connections reserved. Calculate the app connection budget as safe instance connections minus all reserves. Divide by connections per task and round down to obtain the maximum affordable task count from the database perspective.
4. Scale on sustained CPU and request load after benchmarking. Add cooldowns and observe database pressure. Never assume extra web tasks fix a saturated database. Configure enforceable per-service limits whose sum fits the shared budget.
5. Use alerts at proposed 50%, 80% and 100% of forecast monthly budget. Slow admissions and investigate at 80%. Freeze new commitments at the ceiling. AWS Budgets alerts can lag and do not impose a hard spending cap. Never automatically delete data or stop all apps.

## Operational review

| Signal | Initial response | Evidence for recovery |
|---|---|---|
| Deployment exceeds deadline | Inspect last durable step and provider state | Reconciled attempt or explicit operator decision |
| Rising gateway errors | Compare route, release and target health | Successful authenticated request through real hostname |
| RDS connections or storage near limit | Freeze admissions, identify heavy projects and protect admin reserve | Stable headroom and successful writes in two projects |
| Secret service unavailable | Pause starts and rotations, inspect lease expiry | Fresh scoped credential works and old access expires safely |
| Spend anomaly | Check tags, traffic, logs and orphaned allocations | Cost owner records cause and adjusted forecast |
| Suspected tenant escape | Disable affected access under incident procedure and preserve evidence | Security owner verifies containment and retests isolation |

Track deploy success rate, click-to-live latency, gateway errors, task count, DB connections, free storage, migration time, outbox age and estimated cost per project. Correlate by opaque workspace, project, deployment and attempt IDs. Agree log expiry before collecting data.

**Availability boundary** — One task and a single shared database can cause downtime. A multi-zone network alone does not provide an application SLA. Set targets after measuring restarts, failed releases and a timed restore. Assign an on-call owner and escalation route before external invitations.
