# HTTP Route Contract: Todo App (SAM + HTMX)

**Feature**: `001-todo-sam-htmx`
**Date**: 2026-05-09

This document is the authoritative contract for every HTTP route the app
exposes and for the internal `Store` interface that both the in-memory and
DynamoDB implementations satisfy. Any task that adds a route or a store
method MUST update this file in the same change.

## External contract: HTTP routes

All routes are served by a single Lambda. Routes use Go 1.22 method-aware
`ServeMux` patterns. Responses are HTML — never JSON — because every
client interaction is mediated by HTMX.

The `index.html` `<head>` includes the HTMX script tag and a CSS reset.
Every fragment-returning route sets `Content-Type: text/html; charset=utf-8`.

### `GET /`

**Purpose**: Render the full page (US1). Used on first load and on full
reload.

**Request**: no body, no query parameters.

**Response**:

- `200 OK`, `Content-Type: text/html; charset=utf-8`.
- Body: the rendered `index.html` template, which contains the page chrome
  plus the result of `_list.html` rendered with the current set of todos.
  When the set is empty the template emits an empty-state hint
  (`<p class="empty">No todos yet.</p>`) — FR-011.

**Failure modes**:

- Storage unavailable: respond `500 Internal Server Error` with a minimal
  HTML body that includes the visible message "Could not load todos. Try
  again." FR-009 requires this be visible to the user; the slog entry
  records the underlying error.

### `POST /todos`

**Purpose**: Add a new todo (US1).

**Request**:

- `Content-Type: application/x-www-form-urlencoded`
- Form field `text`: the todo text, before any server-side processing.
- HTMX-emitted headers (`HX-Request: true`, etc.) are not required by the
  server but signal a fragment response.

**Server processing**:

1. `text = strings.TrimSpace(form["text"])`.
2. If `len(text) == 0`: return `400 Bad Request` with a fragment
   containing an inline error (FR-003). HTMX swaps it into the
   `#add-error` slot.
3. If `len(text) > 1024`: return `400 Bad Request` with the inline message
   "Todo too long (max 1024 chars)".
4. Otherwise: generate a ULID, set `Done = false`, set `CreatedAt = now`,
   call `Store.Add`. Return the freshly rendered `_list.html` fragment so
   that HTMX swaps the entire list (`hx-target="#todos" hx-swap="innerHTML"`).
   The response also clears the input via an out-of-band swap of the form.

**Response on success**: `200 OK`, body is the `_list.html` fragment.

**Failure modes**:

- Conditional put collision (effectively never): `500` with the generic
  failure fragment.
- Storage unavailable: `500` with the generic failure fragment.

### `POST /todos/{id}/toggle`

**Purpose**: Flip a todo's `Done` state (US2).

**Request**: no body. The `{id}` is the ULID.

**Server processing**:

1. Validate the path-`id` looks like a ULID (cheap regex). On failure,
   `400` with the generic failure fragment.
2. Read the current todo via `Store.Get`. On `not found`, return `404`
   with the fragment "This todo no longer exists. Reload."
3. Call `Store.Toggle(id, !currentDone)`.
4. Return the freshly rendered `_item.html` fragment for the single
   updated todo. HTMX swaps the `<li>` whose `id="todo-{id}"`.

**Response on success**: `200 OK`, body is the `_item.html` fragment for
the updated todo only.

### `DELETE /todos/{id}`

**Purpose**: Delete a todo (US3).

**Request**: no body. HTMX issues `DELETE` from
`hx-delete="/todos/{id}" hx-target="closest li" hx-swap="outerHTML"`.

**Server processing**:

1. Validate the path-`id`.
2. Call `Store.Delete(id)`. On `not found`, return `404`; the client
   already shows it gone.
3. On success, the visible list shrinks by one. If the list is now empty
   the response body is the empty-state fragment with an out-of-band swap
   that updates `#todos` to show the empty hint.

**Response on success**: `200 OK` with an empty body in the common case
(HTMX with `hx-swap="outerHTML"` removes the matched element). When the
list becomes empty the body carries an out-of-band fragment that adds the
empty-state hint into `#todos`.

### `GET /healthz`

**Purpose**: Liveness probe for ad-hoc curl during deployment.

**Response**: `200 OK`, `Content-Type: text/plain`, body `ok\n`.
Does not touch DynamoDB.

## Fragment templates

| Fragment | Template file | Used by |
|---|---|---|
| Full page | `static/index.html` | `GET /` |
| Whole list | `static/_list.html` | `GET /` (embedded), `POST /todos` |
| Single item | `static/_item.html` | `POST /todos/{id}/toggle` |
| Empty state | `static/_list.html` (else branch) | `GET /`, last `DELETE` |

`_item.html` renders one `<li id="todo-{{.ID}}">` containing a checkbox
(with `hx-post="/todos/{{.ID}}/toggle" hx-target="closest li"
hx-swap="outerHTML"`), the escaped text, and a delete button (with
`hx-delete="/todos/{{.ID}}"`).

## Internal contract: `Store`

```go
// Store is the persistence interface for todos. Both memoryStore and
// dynamoStore implement it.
type Store interface {
    // List returns todos in CreatedAt-ascending order.
    List(ctx context.Context) ([]Todo, error)

    // Get returns the todo with the given id or ErrNotFound.
    Get(ctx context.Context, id string) (Todo, error)

    // Add persists a new todo. The caller has set ID, Text, Done=false,
    // and CreatedAt.
    Add(ctx context.Context, t Todo) error

    // Toggle sets Done to the supplied value. Returns ErrNotFound if no
    // such todo exists.
    Toggle(ctx context.Context, id string, done bool) error

    // Delete removes the todo. Returns ErrNotFound if no such todo
    // exists.
    Delete(ctx context.Context, id string) error
}

var ErrNotFound = errors.New("todo not found")
```

**Contract rules**:

- All methods accept a `context.Context` and MUST honour cancellation —
  the Lambda runtime cancels the context when its deadline approaches.
- Errors other than `ErrNotFound` are surfaced to the handler unchanged
  and logged with `slog`.
- Implementations MUST be safe for concurrent use; `memoryStore` uses a
  `sync.RWMutex` and `dynamoStore` is naturally concurrent-safe via the
  AWS SDK client.

## SAM template contract

The `template.yml` MUST declare:

- A single `AWS::Serverless::HttpApi` (no custom domain in v1; can be
  added later via parameters analogous to helloworld).
- A single `AWS::Serverless::Function` with `Handler: bootstrap`,
  `Runtime: provided.al2`, `Architectures: [arm64]`,
  `Events.CatchAll: HttpApi /{proxy+} ANY`, and `Environment.Variables.TODO_TABLE = !Ref TodosTable`.
- A `AWS::DynamoDB::Table` named `TodosTable` with `BillingMode: PAY_PER_REQUEST`,
  hash key `PK` (S), range key `SK` (S).
- IAM: the function's role gets `dynamodb:Query`, `PutItem`, `UpdateItem`,
  `DeleteItem`, `GetItem` on `TodosTable.Arn` only — least privilege per
  Constitution Quality Standards.
