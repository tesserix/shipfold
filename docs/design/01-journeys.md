# 1 · Product and user journeys

[Review index](README.md) · Decisions D1, D2, D3

## What a developer should experience

An invited developer wants a working app for a demonstration. They know what they want to build but have no AWS credentials. Their first success is opening the generated HTTPS address and saving a note. Their second is seeing the same note after deploying again.

[Vercel's Git workflow](https://vercel.com/docs/git) connects a repository, creates previews for branch changes and promotes the production branch. [PostgreSQL integrations](https://vercel.com/docs/storage/vercel-postgres) are available through its marketplace. Shipfold should borrow the short path from source to URL. For the pilot, include a database automatically and remove the Git installation step by offering a versioned starter.

| Capability | Private pilot | Customer application milestone | Later |
|---|---|---|---|
| Source | Approved Notes release | Selected GitHub repo, supported build contract | Framework detection and templates |
| Deployment | Manual click, one environment | Explicit redeploy from pinned commit | Push triggers and isolated previews |
| Data | Fresh logical database per project | Reviewed migration contract | Dedicated RDS and approved data moves |
| Services | Web UI, API, PostgreSQL | Logs and runtime diagnostics | SQS, workers, custom domains |
| Identity | Invited workspace members | Verified customer onboarding | Organisation federation |

## First launch

1. **Sign in.** The developer follows an invitation. Show the workspace name and role. An invalid invitation offers a way to request access. Do not expose other workspace names.
2. **Choose New project.** Preselect Notes and generate an editable display name. Explain that Free includes a shared database server, a separate project database and one running app. Show remaining capacity before submission.
3. **Review and deploy.** One click submits the project and deployment together. No AWS region, subnet, IAM, database URL or schema prompts. Display a real region and access policy once selected. Save draft remains a secondary action.
4. **Follow progress.** Show the current step, elapsed time, revision and last update. Refresh or reopen the page to resume. A stage can take minutes. Do not invent a percentage.
5. **Open app.** Only enable the link after an HTTPS check succeeds. Show the canonical URL, release, plan and access scope. The visitor signs in at the app access boundary. A console cookie must never be forwarded to the app.
6. **Prove persistence.** Save a note, reload, redeploy the same release and verify the note remains in the same browser. Browser changes can hide Notes data because the starter uses a local cookie. Explain this separately from database durability.

## Screen review

Illustrative content only. The app domain is undecided.

~~~text
Shipfold  /  Acme workspace  /  New project                 Free

Project name     [ Field notes                       ]
Starter          Notes · reviewed release
Includes         Web editor · Go API · PostgreSQL
Access           Invited members only
Data             Separate database on shared infrastructure
Price            $0 during pilot

[ Save draft ]                                  [ Deploy ]
~~~

~~~text
Field notes  /  Deployment 004                     In progress

Completed     Release verified
Completed     Database ready
Running       Applying schema
Waiting       Starting app
Waiting       Checking HTTPS

[ View activity ]                          [ Back to projects ]
~~~

~~~text
Field notes                                         Live
Current release   Notes 1.0      [ Open app ] [ Copy URL ]
Latest attempt    Notes 1.1      Migration failed

Your previous release is still serving traffic.
[ View safe error details ]                 [ Retry deployment ]
~~~

## Returning developer and operator

| Situation | Developer action and expected result | Operator responsibility |
|---|---|---|
| Repeated click or connection loss | Reopen the same operation. Never create a second database. | Reconcile the original operation key. |
| Draft saved | Resume the saved configuration. No capacity is reserved yet. | Recheck membership and capacity on deployment. |
| Plan full | See capacity status and a request-access action. No partial charge or deployment. | Review utilisation and backlog before raising caps. |
| Revision fails | View a safe error, reference ID and allowed retry. Existing URL remains usable where possible. | Inspect private diagnostics and verify migration state. |
| Workspace access revoked | Lose console and app access within the agreed session window. | Revoke grants and verify access denial. |
| Retirement requested | See affected resources, retention window and confirmation status. | Obtain named approval, capture recovery state and verify scope before any destructive action. |

## Usability and success criteria

- Make the primary action keyboard accessible. Announce step changes once. Use text alongside icons. Preserve input after errors and move focus to the first invalid field.
- Measure time from Deploy to verified URL, completion rate, retries and first successful save. Use deployment IDs and event types. Never capture note bodies or secrets.
- Proposed pilot test: five first-time users, at least four completing launch unaided. Aim for a five-minute median from click to URL on warm shared infrastructure. Measure cold starts separately before making a promise.

## When customers bring their own app

Ask for access to one repository, show the detected root and branch, and confirm the commit. Accept one supported UI/API layout initially. Present actionable feedback for unsupported layouts before allocating anything. Ask only when detection is uncertain. Customer code must pass the isolation review in [section 4](04-isolation.md).

For a dedicated environment, ask about expected concurrent users, peak requests per second, data volume and growth, region restrictions, availability and recovery needs. Show a cost estimate and request approval before ordering resources. Avoid asking free-tier users to forecast traffic.
