# 2 · AWS architecture

[Review index](README.md) · Decisions D2–D6

## Recommended pilot

Use a dedicated Shipfold member account for the pilot. Share one ECS cluster and one private RDS PostgreSQL instance among approved starters. Keep the control database logically separate. Keep organisation management credentials out of Shipfold. Run the existing Go console as a separate Fargate service so it can serve both pages and API requests. Fargate removes server management but charges while tasks run. No EKS or customer-managed servers are required.

~~~mermaid
flowchart TB
  User[Invited developer] -->|HTTPS| Edge[Shared application load balancer]
  IdP[OIDC provider] -->|Identity| Gate[Trusted access gateway]
  Edge -->|Console host| Console[Go console and API]
  Console -->|Sign-in| IdP
  Edge -->|Exact app hosts| Gate
  Gate -->|Verified workspace access| A[Project A service]
  Gate -->|Verified workspace access| B[Project B service]
  subgraph Control[Control plane]
    Console --> Meta[(Control database and outbox)]
    Dispatcher[Scheduled dispatcher] --> Meta
    Dispatcher --> Flow[Step Functions Standard]
    Flow --> Provision[Scoped provisioning workers]
    Provision --> Meta
  end
  Provision -->|Create and reconcile| ECS[ECS Fargate services]
  Provision --> Migrate[One-off migration task]
  Registry[Reviewed ECR images] --> ECS
  ECS -.-> A
  ECS -.-> B
  subgraph Data[Shared private PostgreSQL instance]
    Meta
    DA[(Database A)]
    DB[(Database B)]
  end
  A --> DA
  B --> DB
  Migrate -->|One target per run| DA
  Bao[OpenBao] -->|Short-lived project credentials| A
  Bao -->|Short-lived project credentials| B
~~~

The diagram shows logical responsibilities. One physical RDS instance contains all three databases. The migration task shown targets A only. The gateway checks membership against an internal authorization endpoint and strips platform credentials before proxying. The app handles its own Notes cookie.

## Resource ownership

| Scope | Resources | Provisioned by |
|---|---|---|
| Organisation | Account, organisational unit, audit and region controls, billing alerts, federated admin access | Foundation repository and approved management workflow |
| Pilot region | VPC, ingress, private subnets, ECS cluster, RDS, image registry, log groups, certificates, execution roles | Reviewed infrastructure in owning repositories |
| Shipfold | Console, gateway, deployment workflow, control schema and release catalog | Shipfold release pipeline |
| Workspace | Memberships, entitlements and quota reservations | Console API |
| Project | Stable hostname, routing entry, security group, task identity, service, database, roles, secret namespace | Scoped reconciler under plan policy |
| Attempt | Immutable release reference, run ID, migration task, health evidence and events | Deployment workflow |

**Ownership rule** — Foundation owns shared resources. Shipfold owns dynamic project resources through recorded desired state. Never let two reconcilers manage the same resource. A project retirement must be unable to remove the shared RDS instance or cluster.

## Boundaries and routing

- Reserve shipfold.tesserix.app for the console. Confirm the Cloudflare zone owner, exact record, TLS, origin restriction and cache bypass for authenticated paths. Wildcard DNS resolving today proves no working route.
- Use a separately approved registrable domain for apps. A wildcard certificate covers one level of generated labels. Do not issue customer subdomains under the console's parent domain by default. Keep access private to invitees until the domain and session model pass review.
- Place the load balancer across two public subnets. Put tasks in private subnets without public IPs and RDS in a private database subnet group. Map only exact, registered hosts. Reject unknown hosts, forged forwarding headers and stale project mappings.
- The gateway maps a validated host to an internal project ID, checks access, then selects a registered healthy target via private service discovery. Never use a user-provided URL as an upstream. Block direct internet access to services and discovery endpoints.
- Allow each project only its own database identity, required secret paths, DNS and approved service endpoints. Security groups cannot distinguish PostgreSQL databases on the same instance. Database grants enforce that distinction.
- Select NAT or VPC endpoints after pricing image pulls, logs, OpenBao access and identity traffic. Endpoints have fixed per-zone costs. Unrestricted outbound access is outside the pilot.

## Why these components

| Question | Recommendation | Reopen when |
|---|---|---|
| Serve the console on ECS or Lambda? | Reuse the Go service for the pilot. Price API Gateway, Lambda and static hosting as an alternative. | Idle control costs exceed budget or scale-to-zero becomes a requirement. |
| Build every launch? | Build trusted starter releases once in hosted CI. Record digest, schema version, provenance and review status. | Customer repositories are approved for isolated builds. |
| Workflow engine or custom worker? | Use Step Functions Standard for durable waits and retries, with the control DB as user-visible state. | A supported shared orchestrator is available with comparable isolation and operating cost. |
| Database per project or schema per project? | Logical database and roles per project simplify privileges and restore selection. | Instance capacity or compliance requires a dedicated instance. |
| Share the control database host? | Only for the trusted pilot, with connection reserves. | Before untrusted workloads or if tenant load can block recovery. |
| Single task or high availability? | Minimum one per live app for the pilot. A restart can interrupt service. | Availability commitments justify redundant tasks and Multi-AZ database costs. |

## Future isolation tiers

| Boundary | Free | Dedicated | Managed account |
|---|---|---|---|
| Account | Pilot shared account | Shared workload account | New governed member account per approved customer |
| Network | Shared VPC, isolated service policies | Dedicated VPC and private subnets | Customer account VPC |
| Database | Logical project DB on shared RDS | Dedicated RDS for purchased project | Dedicated data plane sized to recovery requirements |
| Control | Shared API with quotas | Shared API with plan-specific roles | Central API assumes restricted customer execution role |
| Entry condition | Invitation and capacity | Price accepted and capacity confirmed | Governance approval, account quota, billing owner and recovery plan |

A later account broker belongs in a protected foundation workflow. The product submits a request and tracks status. The broker verifies entitlement, approval and uniqueness, applies baseline controls and returns a scoped role reference. Never give the console direct AWS Organizations account-creation authority. Upgrades require a separately reviewed data migration, validation and cutover plan.
