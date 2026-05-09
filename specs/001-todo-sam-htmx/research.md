# Phase 0 Research: Todo App (SAM + HTMX)

**Feature**: `001-todo-sam-htmx`
**Date**: 2026-05-09

This document records the technology decisions made during Phase 0 planning,
the rationale for each, and the alternatives considered. There were no
`NEEDS CLARIFICATION` markers in the spec; the entries below document
choices the planner made on behalf of the spec's Assumptions.

## Decision: Language and runtime — Go 1.22 on `provided.al2` ARM64

**Chosen**: Go 1.22 compiled to a static `bootstrap` binary, deployed on
the `provided.al2` Lambda runtime, ARM64 architecture.

**Rationale**:
- Matches `kaihendry/helloworld` exactly, which the spec names as
  inspiration. Reusing the same build target removes a class of unknowns
  (SAM `BuildMethod: makefile`, `CGO_ENABLED=0`, ARM64 cross-compile).
- Go's stdlib covers HTTP, HTML templating with auto-escaping, and
  embedding of static assets. The non-stdlib surface area shrinks to the
  Lambda adapter and the AWS SDK.
- ARM64 on Lambda is ~20 % cheaper and faster cold-start than x86_64 for
  this workload size.
- Go 1.22 brings `slog` into stdlib (was `golang.org/x/exp/slog` at the
  time helloworld was written), removing one dependency.

**Alternatives considered**:
- Python 3.12 on `python3.12` runtime — faster to write but slower cold
  start, more dependency management, no obvious upside given the helloworld
  precedent.
- Node.js — would pull in a bundler step; HTMX needs no JS framework so the
  ergonomics gain is minimal.
- Rust — overkill for a v1 demo; longer build times in SAM `BuildMethod:
  makefile`.

## Decision: HTTP layer — stdlib `net/http` + `apex/gateway/v2`

**Chosen**: Standard library `http.ServeMux` for routing, with
`github.com/apex/gateway/v2` as the Lambda → `net/http` adapter. Local
development uses `http.ListenAndServe` directly.

**Rationale**:
- Mirrors helloworld's `main.go` so the local-vs-Lambda branch is identical
  and well-tested.
- `ServeMux` got method-aware patterns in Go 1.22 (`POST /todos`,
  `DELETE /todos/{id}`), so we don't need a third-party router.
- Adapter is ~300 lines and stable — no surprise behaviour vs. raw API
  Gateway events.

**Alternatives considered**:
- `aws-lambda-go-api-proxy` — more featureful but heavier and not what
  helloworld uses.
- `chi`, `gin`, `echo` — third-party routers that would violate Simplicity
  for negligible gain.

## Decision: Persistence — DynamoDB single-table, on-demand

**Chosen**: One DynamoDB table provisioned by `template.yml` with on-demand
billing. Schema:

- Partition key `PK` (string), value always `"TODO"` for v1.
- Sort key `SK` (string), value is the todo's ULID.
- Attributes: `Text` (string), `Done` (boolean), `CreatedAt` (string,
  RFC3339).

All reads use `Query` with `PK = "TODO"`. Writes use `PutItem`. Toggles use
`UpdateItem` with a `Done = :v` `SET`. Deletes use `DeleteItem`.

**Rationale**:
- Native to AWS SAM (`AWS::DynamoDB::Table` resource), no extra
  infrastructure.
- On-demand billing means no capacity planning for a demo; cost is
  effectively zero at low traffic.
- Single-table-single-partition is acceptable for v1 because the
  Assumption explicitly states a single shared list. If multi-user is added
  later, the partition key becomes the user identifier and existing
  queries continue to work.
- ULID sort key gives time-ordered reads for free (FR-010), without an
  additional index.

**Alternatives considered**:
- S3 single JSON file — concurrent updates would need optimistic locking
  via `If-Match` ETags, which is more code than DynamoDB conditional
  updates. Rejected.
- SQLite on EFS — adds an EFS mount, VPC, and cold-start latency. Rejected.
- In-memory only — fails FR-004 (durability across cold starts). Rejected.

## Decision: Templating and HTML escaping — stdlib `html/template`

**Chosen**: `html/template` with templates parsed once at startup from an
`embed.FS` rooted at `static/`. User-supplied todo text is interpolated via
`{{.Text}}` and is auto-escaped by the templating engine.

**Rationale**:
- Auto-escaping satisfies FR-008 (no HTML/script execution from user
  input) by default — there is no opt-in needed.
- Embedding the templates means the deployed `bootstrap` binary is the
  only artifact; no separate template directory to package.
- One-time `template.Must(template.ParseFS(...))` at init time means each
  request only does the (cheap) `Execute` step.

**Alternatives considered**:
- Hand-written `fmt.Fprintf` of HTML — bypasses auto-escaping, dangerous
  for FR-008, rejected.
- A third-party templating engine (`pongo2`, `quicktemplate`) — extra
  dependency, no autoescape better than stdlib, rejected.

## Decision: HTMX delivery — CDN `<script>` tag

**Chosen**: HTMX is loaded into `index.html` via a single `<script
src="https://unpkg.com/htmx.org@2.0.x">` tag, with a Subresource Integrity
hash pinned in v1.

**Rationale**:
- Zero build pipeline. No npm, no bundler, no static-asset versioning.
- HTMX 2.0 line is stable; we pin the patch version + SRI hash so the
  script content cannot drift silently.
- Caching is handled by the CDN.

**Alternatives considered**:
- Embedding `htmx.min.js` into `static/` and serving it from the Lambda —
  fewer external requests, but adds 50 KB to every cold-start binary
  bundle and forces us to manage updates manually. Acceptable but not
  preferred; can be flipped easily later.

## Decision: ID generation — ULID

**Chosen**: `github.com/oklog/ulid/v2`, generated server-side at todo
creation.

**Rationale**:
- Lexicographically sortable by creation time, satisfying FR-010 with no
  secondary index.
- 26 chars in canonical form — short enough for URLs (`/todos/{id}`) and
  Crockford-base32 keeps them URL-safe by default.
- Single small dependency, well maintained, no runtime dependencies of
  its own.

**Alternatives considered**:
- UUIDv4 — no time ordering, would force a `CreatedAt` GSI for ordered
  reads. Rejected on Simplicity grounds.
- DynamoDB-generated `UUID()` via expression attribute — not a primitive;
  would need application-side support anyway.
- Auto-incrementing integer — would require either an atomic counter row
  in DynamoDB (race-prone) or a sequence service. Rejected.

## Decision: Logging — stdlib `slog`

**Chosen**: `log/slog` from stdlib. JSON handler when
`AWS_LAMBDA_FUNCTION_NAME` is set (so CloudWatch picks up structured
fields); text handler otherwise.

**Rationale**:
- Same Lambda-vs-local switch as helloworld but using the stdlib version
  available in Go 1.22.
- Structured fields (`action=add`, `todo_id=...`, `result=ok|error`) make
  Constitution Principle V trivially satisfied.

**Alternatives considered**:
- `zerolog`, `zap` — faster but adds a dependency for negligible benefit
  at our scale. Rejected.

## Decision: Local development — `go run .` with in-memory store

**Chosen**: `main.go` selects `memoryStore` when `TODO_TABLE` is unset and
`dynamoStore` when it is set. `make dev` runs `PORT=8080 TODO_TABLE=
go run .`.

**Rationale**:
- No DynamoDB Local required for routine dev — a fresh `go run` is
  sufficient.
- Mirrors how Lambda discovers its own environment: presence/absence of
  the relevant env var.
- Integration tests still cover the DynamoDB path (see Testing decision).

**Alternatives considered**:
- Always require DynamoDB Local — slower dev loop, rejected.
- SAM CLI `sam local start-api` — possible but slower than `go run`;
  optional for the developer.

## Decision: Tests — stdlib + `httptest`, integration build tag

**Chosen**:
- Unit tests for handlers use `httptest.NewRecorder` + `memoryStore`. Run
  with plain `go test ./...`.
- Integration test for the DynamoDB store lives in
  `store_dynamo_test.go` with `//go:build integration` and connects to
  `amazon/dynamodb-local` on `localhost:8000`. Run with
  `go test -tags=integration ./...`.

**Rationale**:
- Honors Constitution Principle III without forcing every contributor to
  run docker.
- Build tag isolation prevents the integration test from running in
  default `go test` and from accidentally being run against production.

**Alternatives considered**:
- Mocking the AWS SDK — produces tests that pass while the real
  integration is broken. Rejected per the spirit of Constitution
  Principle III.
- testcontainers-go for DynamoDB Local — heavier dep; can be added later
  if the manual docker step is too painful.
