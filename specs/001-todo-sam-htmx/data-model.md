# Phase 1 Data Model: Todo App (SAM + HTMX)

**Feature**: `001-todo-sam-htmx`
**Date**: 2026-05-09

## Entities

### Todo

The single domain entity in the system. Represents one item on the global
todo list.

**Fields**:

| Field | Type | Constraints | Source |
|---|---|---|---|
| `ID` | string (ULID, 26 chars) | Server-generated; lexicographic order = creation order | Server, on add |
| `Text` | string | Trimmed; 1..1024 chars after trim; UTF-8 | Visitor input |
| `Done` | bool | Defaults to `false` | Server, on add |
| `CreatedAt` | RFC3339 timestamp string | UTC; equals the time encoded in `ID` | Server, on add |

**Validation rules**:

- `Text`: trim leading/trailing whitespace before validating. Reject if
  the trimmed string is empty (FR-003) or longer than 1024 bytes
  (Spec edge case "extremely long todo"). The 1024 limit is the v1 length
  cap; documented in error messages.
- `ID`: server-generated only; never accepted from the client. Toggle and
  delete endpoints take an `ID` from the URL path and look it up; an
  unknown `ID` results in HTTP 404 plus a fragment that the client can
  swap into a banner.
- `Done`: only the server flips this; the toggle endpoint reads the current
  value and writes the negation in a single `UpdateItem` call.

**State transitions**:

```text
        add (POST /todos)
                │
                ▼
        ┌───────────────┐    toggle (POST /todos/{id}/toggle)
        │     open      │ ─────────────────────────────►  ┌────────┐
        │  (Done=false) │ ◄─────────────────────────────  │  done  │
        └───────────────┘    toggle (POST /todos/{id}/toggle)  │ Done=true │
                │                                              └────────┘
                │ delete (DELETE /todos/{id})                       │
                ▼                                                   │ delete
              (gone)  ◄─────────────────────────────────────────────┘
```

A todo is created in the `open` state, can flip between `open` and `done`
any number of times, and can be deleted from either state. Deletion is
terminal.

**Relationships**:

- None. There is exactly one logical collection (the global list); no
  parent/child or many-to-many relationships exist in v1.

## DynamoDB representation

One table, one item per todo:

| Attribute | Key | Type | Value |
|---|---|---|---|
| `PK` | partition | S | constant `"TODO"` |
| `SK` | sort | S | the todo's `ID` (ULID) |
| `Text` | — | S | the todo text |
| `Done` | — | BOOL | `false` initially |
| `CreatedAt` | — | S | RFC3339 timestamp |

**Read patterns**:

- *List all todos in display order*: `Query` where `PK = "TODO"`, no filter
  expression, `ScanIndexForward = true`. Returns items in ULID-ascending
  (oldest-first) order. The handler reverses this in memory if newest-first
  is desired in the UI.

**Write patterns**:

- *Add*: `PutItem` with `ConditionExpression = "attribute_not_exists(SK)"`
  to defend against ULID collisions (effectively impossible but free).
- *Toggle*: `UpdateItem` with `ConditionExpression =
  "attribute_exists(SK)"` and `UpdateExpression = "SET Done = :v"`. The
  handler reads the current state, computes the negation, and writes it.
  This is two round trips; acceptable at our scale and avoids racing
  toggles producing the wrong end state.
- *Delete*: `DeleteItem` with `ConditionExpression = "attribute_exists(SK)"`
  so the handler can distinguish "deleted now" from "already gone".

**Capacity**:

- Billing mode: `PAY_PER_REQUEST` (on-demand). No capacity planning.
- Backups: not enabled in v1; the data is a public demo and not
  authoritative.

## In-memory representation

For unit tests and local dev, `memoryStore` keeps a `map[string]Todo` keyed
by `ID` plus a `[]string` slice of IDs in insertion order. All operations
are synchronised by a single `sync.RWMutex`.

The in-memory and DynamoDB stores share the same `Store` interface
(documented in `contracts/http-routes.md`'s section on internal contracts),
so swapping between them at startup is a one-liner in `main.go`.
