---

description: "Task list for feature 001-todo-sam-htmx"
---

# Tasks: Todo App (SAM + HTMX)

**Input**: Design documents from `/specs/001-todo-sam-htmx/`
**Prerequisites**: plan.md ✓, spec.md ✓, research.md ✓, data-model.md ✓, contracts/http-routes.md ✓, quickstart.md ✓

**Tests**: Tests are MANDATORY for this feature per Constitution Principle III (Test-First Discipline, NON-NEGOTIABLE). Every story phase includes test tasks that MUST be written and FAIL before the matching implementation task lands.

**Organization**: Tasks are grouped by user story (P1 → P2 → P3) so each story can be implemented, tested, and deployed independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Which user story this task belongs to (US1, US2, US3); omitted for Setup, Foundational, and Polish
- File paths are exact and rooted at the repo (`/Users/hendry/tmp/todo`)

## Path Conventions

Single-project Go layout at the repo root (per `plan.md` Project Structure):

- Source: `main.go`, `handlers.go`, `handlers_test.go`, `store.go`, `store_memory.go`, `store_dynamo.go`, `store_test.go`, `store_dynamo_test.go`
- Static assets: `static/`
- Build/deploy: `Makefile`, `template.yml`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialise the Go module, the SAM template, and the Makefile mirroring `kaihendry/helloworld`. These files are referenced by every later task.

- [X] T001 Initialise the Go module at the repo root: `go mod init github.com/kaihendry/todo`, then `go get github.com/apex/gateway/v2 github.com/oklog/ulid/v2 github.com/aws/aws-sdk-go-v2 github.com/aws/aws-sdk-go-v2/config github.com/aws/aws-sdk-go-v2/service/dynamodb github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue`. Commit `go.mod` and `go.sum`.
- [X] T002 [P] Create `.gitignore` at the repo root containing `/bootstrap`, `/.aws-sam/`, `/vendor/`, and `*.swp`.
- [X] T003 [P] Create `Makefile` at the repo root with targets `dev`, `test`, `test-integration`, `build-Hello`, `deploy`, `destroy`, `sam-tail-logs`, `sync`, `validate`, mirroring `kaihendry/helloworld`'s structure and substituting stack name `todo-sam-htmx`. The `build-Hello` target MUST cross-compile with `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ${ARTIFACTS_DIR}/bootstrap`.
- [X] T004 [P] Create `template.yml` at the repo root declaring (a) one `AWS::Serverless::HttpApi` named `Gateway`, (b) one `AWS::Serverless::Function` named `Todo` with `Runtime: provided.al2`, `Architectures: [arm64]`, `Handler: bootstrap`, `BuildMethod: makefile`, a catch-all `HttpApi` event for `/{proxy+} ANY`, and `Environment.Variables.TODO_TABLE: !Ref TodosTable`, (c) one `AWS::DynamoDB::Table` named `TodosTable` with `BillingMode: PAY_PER_REQUEST` and key schema `PK` (HASH, S) + `SK` (RANGE, S), and (d) an inline `Policies` block on the function granting `dynamodb:Query/PutItem/UpdateItem/DeleteItem/GetItem` on `!GetAtt TodosTable.Arn` only.

**Checkpoint**: `make validate` passes against `template.yml`. The repo compiles (`go build ./...`) once T011 lands.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The `Store` interface, both implementations, the `main.go` startup wiring, and the base template are shared by every user story. Nothing else can begin until this phase is complete.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [X] T005 Create `store.go` at the repo root defining `type Todo struct { ID, Text string; Done bool; CreatedAt time.Time }` and the `Store` interface `{ List(ctx) ([]Todo, error); Get(ctx, id) (Todo, error); Add(ctx, Todo) error; Toggle(ctx, id, done) error; Delete(ctx, id) error }`, plus `var ErrNotFound = errors.New("todo not found")`. Match the contract in `specs/001-todo-sam-htmx/contracts/http-routes.md`.
- [X] T006 [P] Implement `memoryStore` in `store_memory.go` at the repo root: `type memoryStore struct { mu sync.RWMutex; items map[string]Todo }` with all five `Store` methods and a constructor `newMemoryStore()`. List MUST return items sorted by `CreatedAt` ascending; Toggle/Delete on a missing id MUST return `ErrNotFound`.
- [X] T007 [P] Write Store contract test in `store_test.go` at the repo root: a `runStoreContract(t, factory func() Store)` helper that exercises Add → List ordering, Get, Toggle (both directions), Delete, ErrNotFound on Get/Toggle/Delete after delete, and concurrent-safety via `t.Parallel()` subtests. The default `TestMemoryStoreContract` calls `runStoreContract(t, func() Store { return newMemoryStore() })`. These tests MUST fail before T006 is written and pass after.
- [X] T008 Implement `dynamoStore` in `store_dynamo.go` at the repo root: constructor `newDynamoStore(ctx, tableName)` that loads `aws.Config` via `config.LoadDefaultConfig` (so `AWS_ENDPOINT_URL` is honoured for local dev), and all five `Store` methods using `PK = "TODO"` and `SK = id` with conditional expressions per `data-model.md` (`attribute_not_exists(SK)` on Add, `attribute_exists(SK)` on Toggle/Delete). Marshal/unmarshal via `attributevalue` package.
- [X] T009 [P] Write integration test in `store_dynamo_test.go` at the repo root with `//go:build integration` build tag. It connects to `dynamodb-local` at `${DYNAMODB_LOCAL_URL:-http://localhost:8000}`, creates a unique-named table per test run, defers `DeleteTable`, and calls `runStoreContract(t, ...)` with a factory that returns a `dynamoStore`. Document in the Makefile `test-integration` target how to run `dynamodb-local` first.
- [X] T010 Add `slog` setup helper in a new file `logging.go` at the repo root: `func setupLogging()` that picks a `slog.JSONHandler` writing to `os.Stdout` when `os.LookupEnv("AWS_LAMBDA_FUNCTION_NAME")` succeeds, else a `slog.TextHandler`. Set the result via `slog.SetDefault`. Mirrors `kaihendry/helloworld` exactly but uses stdlib `log/slog` instead of `golang.org/x/exp/slog`.
- [X] T011 Wire `main.go` at the repo root: declare `//go:embed static` `var staticFS embed.FS`; in `main()` call `setupLogging()`, build the `Store` (call `newDynamoStore` if `TODO_TABLE` is set, else `newMemoryStore`), construct an `*http.ServeMux` with no routes yet (story phases add them), wrap it with a request-logging middleware that emits `slog` entries with `method`, `path`, `status`, `duration_ms`, then call `gateway.ListenAndServe("", mux)` when `AWS_LAMBDA_FUNCTION_NAME` is set or `http.ListenAndServe(":"+os.Getenv("PORT"), mux)` otherwise. Make the global `*template.Template` parsed from `staticFS` available to handlers (via a package-level `var templates *template.Template = template.Must(template.New("").ParseFS(staticFS, "static/*.html"))`).
- [X] T012 [P] Create the page chrome in `static/index.html` at the repo root: `<!doctype html>` page with `<head>` containing `<meta charset="utf-8">`, `<title>Todos</title>`, a CSS link to `/style.css`, and an HTMX `<script src="https://unpkg.com/htmx.org@2.0.4" integrity="sha384-..." crossorigin="anonymous"></script>` (look up the matching SRI hash for the pinned version). Body contains an `<h1>`, a `<div id="add-error"></div>` slot, an `<form>` for adding (per `contracts/http-routes.md` `POST /todos`), and a `<div id="todos">{{ template "_list.html" . }}</div>` slot.
- [X] T013 [P] Create `static/style.css` at the repo root with minimal styling: form layout, `ul` list reset, `.done` strikethrough, `.empty` empty-state hint, and a delete-button affordance. Embed the file alongside `index.html` so `staticFS` covers it.

**Checkpoint**: `go test ./...` passes (memoryStore contract test green); `go build ./...` succeeds; `go run .` boots locally on `$PORT` and serves the chrome with an empty list area.

---

## Phase 3: User Story 1 — View and add todos (Priority: P1) 🎯 MVP

**Goal**: A visitor sees the existing list of todos and can add a new one via a single input. Adds appear in the list without a full-page reload, persist across reloads, and reject empty/whitespace-only or oversized input.

**Independent Test**: `make dev`, open `http://localhost:8080`, observe an empty list with the empty-state hint, type "Buy milk" and submit, see it appear in the list with no full reload, refresh the browser, see "Buy milk" still listed. Submit whitespace, see it rejected with a visible inline error. Submit text >1024 chars, see it rejected with a length-limit error.

### Tests for User Story 1 ⚠️

> Write these tests FIRST. They MUST fail against `master` before any T015–T020 implementation lands.

- [X] T014 [US1] Add the following tests to `handlers_test.go` at the repo root, all using `httptest.NewRecorder` and a fresh `newMemoryStore()`: `TestIndex_EmptyListShowsEmptyHint`, `TestIndex_RendersExistingTodosInOrder`, `TestAddTodo_AppendsAndReturnsListFragment`, `TestAddTodo_RejectsWhitespaceWith400`, `TestAddTodo_RejectsOver1024CharsWith400`, `TestAddTodo_EscapesHTMLInRenderedFragment` (asserts `<script>alert(1)</script>` ends up as `&lt;script&gt;` in the response body), `TestAddTodo_TrimsLeadingTrailingWhitespace`. Use `t.Helper()` and a small `newTestServer(t)` constructor to share setup.

### Implementation for User Story 1

- [X] T015 [P] [US1] Add the list-fragment template `static/_list.html` at the repo root: when `len . > 0`, render `<ul>{{ range . }}{{ template "_item.html" . }}{{ end }}</ul>`; else render `<p class="empty">No todos yet.</p>`. The template receives `[]Todo` directly.
- [X] T016 [P] [US1] Add the single-item template `static/_item.html` at the repo root: `<li id="todo-{{.ID}}"{{ if .Done }} class="done"{{ end }}><span class="text">{{ .Text }}</span></li>`. (Toggle/delete UI is added in US2/US3 by extending this file — keep the minimal version here.)
- [X] T017 [US1] Implement `indexHandler(store Store) http.HandlerFunc` in `handlers.go` at the repo root: on `GET /`, call `store.List(ctx)`, set `Content-Type: text/html; charset=utf-8`, render `index.html` with the slice as data; on store error, return 500 with the visible failure fragment per FR-009 and log the error with `slog.Error`.
- [X] T018 [US1] Implement `addTodoHandler(store Store) http.HandlerFunc` in `handlers.go` at the repo root: on `POST /todos`, parse the form, trim whitespace, validate length 1..1024, on validation failure return 400 with the inline-error fragment for the `#add-error` slot, on success generate a ULID, build a `Todo`, call `store.Add(ctx, ...)`, then re-list and render `_list.html` as the response (HTMX swaps `#todos`).
- [X] T019 [US1] Wire the routes in `main.go`: `mux.Handle("GET /{$}", indexHandler(store))` and `mux.Handle("POST /todos", addTodoHandler(store))`. (`{$}` matches root only; the catch-all in API Gateway still hits this mux.)
- [X] T020 [US1] Add a `static/_error.html` fragment at the repo root for inline error messages (`<p class="error" id="add-error">{{ . }}</p>`) and have `addTodoHandler` render it on validation failure with the appropriate text.

**Checkpoint**: User Story 1 is fully functional and independently shippable. `go test ./...` is green. Manual smoke: add and reload work end-to-end against both `memoryStore` (no `TODO_TABLE`) and a deployed `dynamoStore`.

---

## Phase 4: User Story 2 — Mark a todo done or open (Priority: P2)

**Goal**: A visitor can toggle a todo between open and done by clicking a checkbox. The visual state updates without a full reload and persists across reloads.

**Independent Test**: With at least one todo present, click its checkbox, see the row gain the `.done` class without a full reload, reload the page, see the row still in the done state. Click again, observe it returns to open and persists.

### Tests for User Story 2 ⚠️

> MUST be written and failing before T022–T024 land.

- [X] T021 [US2] Add to `handlers_test.go`: `TestToggleTodo_FlipsToDone`, `TestToggleTodo_FlipsBackToOpen`, `TestToggleTodo_Returns404OnUnknownID`, `TestToggleTodo_Returns400OnMalformedID`, `TestToggleTodo_PersistsAcrossList` (asserts a fresh `GET /` after a toggle includes `class="done"` on the affected `<li>`). Reuse `newTestServer(t)`.

### Implementation for User Story 2

- [X] T022 [US2] Extend `static/_item.html` at the repo root to include a checkbox before the text: `<input type="checkbox" {{ if .Done }}checked{{ end }} hx-post="/todos/{{.ID}}/toggle" hx-target="closest li" hx-swap="outerHTML">`. Keep the existing structure intact.
- [X] T023 [US2] Implement `toggleTodoHandler(store Store) http.HandlerFunc` in `handlers.go`: parses `id` from `r.PathValue("id")`, validates ULID shape via a regex (26 Crockford-base32 chars), 400 on shape failure; calls `store.Get(ctx, id)`, 404 on `ErrNotFound`; calls `store.Toggle(ctx, id, !current.Done)`; renders `_item.html` for the updated todo as the response.
- [X] T024 [US2] Wire the route in `main.go`: `mux.Handle("POST /todos/{id}/toggle", toggleTodoHandler(store))`.

**Checkpoint**: US1 + US2 both pass independently. The app is now a usable checklist.

---

## Phase 5: User Story 3 — Delete a todo (Priority: P3)

**Goal**: A visitor can delete a todo. It disappears from the visible list immediately and does not return on reload. When the last todo is deleted the empty-state hint reappears.

**Independent Test**: Add a todo, delete it, see it disappear without a full reload, reload the browser, see the list empty with the empty-state hint. Add three, delete one, see the other two stay.

### Tests for User Story 3 ⚠️

> MUST be written and failing before T026–T029 land.

- [X] T025 [US3] Add to `handlers_test.go`: `TestDeleteTodo_RemovesItem`, `TestDeleteTodo_Returns404OnUnknownID`, `TestDeleteTodo_Returns400OnMalformedID`, `TestDeleteTodo_LastItemTriggersEmptyStateOOB` (asserts that when the last todo is deleted the response body contains an `hx-swap-oob` fragment that puts the empty-state hint back into `#todos`).

### Implementation for User Story 3

- [X] T026 [US3] Extend `static/_item.html` at the repo root to include a delete button after the text: `<button hx-delete="/todos/{{.ID}}" hx-target="closest li" hx-swap="outerHTML" hx-confirm="Delete this todo?">×</button>`.
- [X] T027 [US3] Add an empty-state OOB fragment template `static/_empty_oob.html` at the repo root: `<div id="todos" hx-swap-oob="innerHTML"><p class="empty">No todos yet.</p></div>`.
- [X] T028 [US3] Implement `deleteTodoHandler(store Store) http.HandlerFunc` in `handlers.go`: parses + validates `id`, calls `store.Delete(ctx, id)`, on `ErrNotFound` returns 404, on success returns 200 with empty body in the common case; if `store.List(ctx)` after the delete is empty, append `_empty_oob.html` to the response body so HTMX out-of-band-swaps the empty hint into `#todos`.
- [X] T029 [US3] Wire the route in `main.go`: `mux.Handle("DELETE /todos/{id}", deleteTodoHandler(store))`.

**Checkpoint**: All three user stories functional and independently testable. The app fulfils every functional requirement FR-001..FR-011.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Cross-cutting hardening, documentation, and end-to-end validation.

- [X] T030 [P] Add `healthHandler` in `handlers.go` (returns `text/plain` body `ok\n`) and wire `mux.Handle("GET /healthz", healthHandler())` in `main.go`. Add `TestHealthz` to `handlers_test.go`.
- [X] T031 [P] Write `README.md` at the repo root: a one-paragraph summary, a "Quick start" section that points to `specs/001-todo-sam-htmx/quickstart.md`, a "Deploying" section pointing to the Makefile targets, and a link to the constitution (`.specify/memory/constitution.md`).
- [X] T032 [P] Verify `go vet ./...` and `gofmt -l .` are clean across the repo. If `gofmt` reports anything, run `gofmt -w .` once and recommit.
- [X] T033 Run `make test` to confirm every unit test in `handlers_test.go` and `store_test.go` is green.
- [ ] T034 Run the integration test against `dynamodb-local`: start the docker container per `quickstart.md`, then `make test-integration`. Confirm `runStoreContract` passes against `dynamoStore`. **Deferred**: docker daemon (colima) was not running at implement time. Test code is in place (`store_dynamo_test.go`, build tag `integration`); run with `colima start && docker run -d --rm --name ddb-local -p 8000:8000 amazon/dynamodb-local && make test-integration`.
- [X] T035 Manual end-to-end validation per `quickstart.md` "Verifying the user stories live": `make dev`, walk US1 → US2 → US3 in a browser, confirm SC-001..SC-006 hold (especially SC-006: paste `<img src=x onerror=alert(1)>` and confirm it renders as plain text).
- [X] T036 Deploy to AWS via `make deploy`. Visit the resulting domain and re-walk US1 → US2 → US3. Tail logs with `make sam-tail-logs` while exercising each interaction; confirm structured `slog` JSON entries include `action`, `todo_id`, and `result` fields.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: T001 must complete before anything else (Go module init); T002–T004 are `[P]`.
- **Foundational (Phase 2)**: depends on Setup. T005 → T006/T007 (`[P]`) and T005 → T008 → T009. T010, T011, T012, T013 depend on T005 (need the `Todo` type to compile / templates to embed) and are mutually `[P]` across distinct files.
- **User Story 1 (P1)**: depends on Foundational complete. T014 (tests) MUST be written and failing before T015–T020 land. Within US1: T015/T016 are `[P]` (different template files); T017 and T018 share `handlers.go` so are sequential; T019 (main.go wiring) depends on T017 + T018; T020 is `[P]` with T015/T016.
- **User Story 2 (P2)**: depends on Foundational. Independent of US1 *code paths* but reuses the templates and handlers files. T021 (tests) before T022–T024.
- **User Story 3 (P3)**: depends on Foundational. Independent of US1/US2 code paths. T025 (tests) before T026–T029. T026 conflicts with US2's T022 (both edit `_item.html`) — sequence US3 after US2 to avoid the merge.
- **Polish (Phase 6)**: depends on every story phase whose work it validates.

### User Story Dependencies

- **US1 (P1)**: starts immediately after Foundational; produces the deployable MVP.
- **US2 (P2)**: starts after Foundational, ideally after US1 so the manual smoke test for US2 can use real adds. The code paths do not technically depend on US1 (you could test US2 with a hand-seeded store), but pragmatic ordering is US1 → US2.
- **US3 (P3)**: starts after Foundational. Sequenced after US2 because both edit `_item.html`.

### Within Each User Story

- Tests MUST be written and FAIL before implementation lands.
- Models / store methods (if a story adds any beyond Foundational) come before handlers.
- Handlers come before route wiring in `main.go`.
- Route wiring comes before manual smoke testing.
- Story complete before moving to next priority.

### Parallel Opportunities

- Setup: T002, T003, T004 in parallel after T001.
- Foundational: T006 + T007 + T012 + T013 in parallel (different files); T010 in parallel with T008.
- US1: T015 + T016 + T020 in parallel (different files).
- Polish: T030 + T031 + T032 in parallel.

---

## Parallel Example: Foundational

```bash
# After T001 + T005 (sequential), launch in parallel:
Task: "Implement memoryStore in store_memory.go"           # T006
Task: "Write Store contract test in store_test.go"         # T007
Task: "Add slog setup helper in logging.go"                # T010
Task: "Create static/index.html page chrome"               # T012
Task: "Create static/style.css minimal styles"             # T013
```

## Parallel Example: User Story 1 templates

```bash
# After T014 fails:
Task: "Add static/_list.html"                              # T015
Task: "Add static/_item.html"                              # T016
Task: "Add static/_error.html"                             # T020
```

---

## Implementation Strategy

### MVP First (User Story 1 only)

1. Complete Phase 1 (T001–T004).
2. Complete Phase 2 (T005–T013) — DO NOT skip; later stories depend on it.
3. Complete Phase 3 / US1 (T014 first, then T015–T020).
4. **STOP and VALIDATE**: walk US1 in a browser locally and on a deployed stack.
5. The MVP is shippable here.

### Incremental Delivery

1. Setup + Foundational → foundation ready, Lambda boots and serves chrome.
2. US1 → MVP (add + view); deploy and demo.
3. US2 → checklist app; deploy and demo.
4. US3 → full CRUD; deploy and demo.
5. Polish (T030–T036) → harden, document, validate.

### Parallel Team Strategy

Single-developer project; parallelism here is across files within a phase, not across people. Use the Parallel Examples above to keep `[P]` tasks moving while sequential tasks (especially `handlers.go` and `main.go` edits) happen one at a time.

---

## Notes

- `[P]` tasks edit different files and have no incomplete dependencies.
- `handlers.go` and `main.go` are written across many tasks; never mark two tasks editing them as `[P]` in the same wave.
- Verify each test fails before its implementing task lands — Constitution Principle III is non-negotiable.
- After every task or logical group, the auto-commit hook will record progress (`auto_commit.default: true` is set).
- Stop at any checkpoint to ship the current state — every checkpoint produces a deployable, observable, story-complete app.
