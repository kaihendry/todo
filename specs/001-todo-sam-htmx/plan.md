# Implementation Plan: Todo App (SAM + HTMX)

**Branch**: `001-todo-sam-htmx` | **Date**: 2026-05-09 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-todo-sam-htmx/spec.md`

## Summary

A single-page, server-rendered todo app deployed as an AWS SAM serverless
function. The Go HTTP handler renders a base page with `html/template` and an
embedded `static/` directory; HTMX (loaded from a CDN) issues `POST` and
`DELETE` requests against per-todo URLs, and the server replies with HTML
fragments that HTMX swaps into the DOM. Persistence is DynamoDB (single
table, single partition) so that the global todo list survives Lambda
cold-starts.

The structure deliberately mirrors the `kaihendry/helloworld` pattern: one
Go module at the repo root, `provided.al2` runtime on ARM64, a Makefile that
calls `sam build` and `sam deploy`, and a `template.yml` with a single
`HttpApi` and a single catch-all `Function`.

## Technical Context

**Language/Version**: Go 1.22 (stdlib `slog` is available; matches modern AWS
Lambda `provided.al2` builds)
**Primary Dependencies**: stdlib `net/http`, stdlib `html/template`, stdlib
`embed`, stdlib `slog`; `github.com/apex/gateway/v2` (Lambda → `net/http`
adapter); `github.com/oklog/ulid/v2` (sortable IDs); `github.com/aws/aws-sdk-go-v2`
(DynamoDB client). HTMX is loaded in the browser from `unpkg.com` — not a Go
dependency.
**Storage**: Amazon DynamoDB. One table, on-demand billing. Single logical
partition (`PK = "TODO"`) so all todos for the global list are colocated and
queryable in one `Query` call. Sort key is the ULID, which sorts
lexicographically by creation time and gives a stable order for free.
**Testing**: stdlib `testing` + `net/http/httptest`. Storage is hidden behind
a small `Store` interface; an in-memory `memoryStore` is used by handler
unit tests and by local development. A separate integration test exercises
the DynamoDB implementation against `amazon/dynamodb-local` (run from a
docker container) and is gated behind a build tag so it can be skipped when
docker is unavailable.
**Target Platform**: AWS Lambda, `provided.al2` runtime, `arm64`
architecture, behind `AWS::Serverless::HttpApi`. Local dev: `go run` with a
`PORT` env var (matches helloworld's local-vs-Lambda branch in `main`).
**Project Type**: Single-project Go web service (one module, repo root).
**Performance Goals**: SC-001 (≤2s page load) and SC-002 (≤500ms per
mutation) on a typical broadband connection. With a warm Lambda, both
budgets translate to ~p95 100ms server work; cold start budget is ~1.5s on
ARM64 `provided.al2`, which fits SC-001.
**Constraints**: No SPA framework. Server returns HTML fragments. All user
text MUST be rendered through `html/template` (auto-escaped) — no
`template.HTML` cast on user input. Lambda has no persistent local disk, so
state lives only in DynamoDB.
**Scale/Scope**: Public demo, single shared list, expected ≤10K todos in the
list lifetime, ≤10 concurrent visitors. DynamoDB on-demand handles this with
no capacity planning.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Constitution version checked: **1.0.0** (`.specify/memory/constitution.md`).

| Principle | Compliance | Evidence |
|---|---|---|
| I. Spec-Driven Delivery (NN) | ✅ | This plan derives from `spec.md`; no work begins outside it. |
| II. Simplicity & YAGNI | ✅ | One Go module, stdlib-heavy, two third-party deps + HTMX from a CDN. No ORM, no framework, no client-side build step. |
| III. Test-First Discipline (NN) | ✅ | `Store` interface + in-memory implementation makes handlers unit-testable; tests are written alongside each handler in the same task. Integration test against `dynamodb-local` covers the storage layer. |
| IV. Independently Deliverable Slices | ✅ | US1 (view+add) is shippable on its own — toggle and delete handlers are added in later tasks without touching US1's code paths. |
| V. Observability & Diagnosability | ✅ | `slog` JSON handler in Lambda, text handler locally; every handler logs the action + outcome; errors propagate to the visitor as visible HTML fragments and to logs with the cause attached. |

**Quality Standards** (from constitution):

- Linting/formatting: `gofmt` (always) and `go vet ./...` (CI). Optional
  `golangci-lint` if the user wants stricter coverage — left out of v1 to
  honour Simplicity unless requested.
- Pinned deps: `go.mod` + `go.sum` lockfile.
- Public interfaces documented at declaration: every exported identifier
  gets a Go doc comment (one short line).
- Secrets: SAM parameters for `DomainName`, `ACMCertificateArn`, `Version`.
  Table name is passed via Lambda env var `TODO_TABLE`. Nothing committed
  into source.

**Result**: PASS, no Complexity Tracking entries needed.

## Project Structure

### Documentation (this feature)

```text
specs/001-todo-sam-htmx/
├── plan.md                  # This file
├── spec.md                  # Feature specification
├── research.md              # Phase 0 output
├── data-model.md            # Phase 1 output
├── quickstart.md            # Phase 1 output
├── contracts/
│   └── http-routes.md       # Per-route request/response contract
├── checklists/
│   └── requirements.md      # Spec quality checklist (already passing)
└── tasks.md                 # Phase 2 output (created by /speckit-tasks)
```

### Source Code (repository root)

```text
.
├── main.go                  # entry point, Lambda-vs-local switch, mux wiring
├── handlers.go              # HTTP handlers: index, add, toggle, delete
├── handlers_test.go         # handler unit tests (use memoryStore)
├── store.go                 # Store interface + Todo struct
├── store_memory.go          # in-memory Store (local dev + tests)
├── store_dynamo.go          # DynamoDB Store
├── store_dynamo_test.go     # integration test, build tag `integration`
├── static/
│   ├── index.html           # base template (embeds htmx <script>)
│   ├── _list.html           # fragment: full <ul> of todos
│   ├── _item.html           # fragment: single <li> for one todo
│   └── style.css
├── go.mod
├── go.sum
├── Makefile                 # build, test, deploy, sam-tail-logs
├── template.yml             # SAM template (HttpApi + Function + DynamoDB table)
├── .gitignore
└── README.md
```

**Structure Decision**: Single-project Go layout matching
`kaihendry/helloworld` exactly, plus a `Store` package boundary kept in the
same package (no separate import path) because the project is small and a
sub-package would be premature abstraction. Tests live next to their
implementation files per Go convention.

## Complexity Tracking

> Constitution Check passed without violations; this section intentionally
> left empty.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| (none) | — | — |
