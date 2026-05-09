# Feature Specification: Todo App (SAM + HTMX)

**Feature Branch**: `001-todo-sam-htmx`
**Created**: 2026-05-09
**Status**: Draft
**Input**: User description: "Create a todo app using AWS SAM inspired by HTMX and https://github.com/kaihendry/helloworld"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View and add todos (Priority: P1)

A visitor opens the app in a browser, sees the existing list of todos, types a
new task into a single input field, submits it, and immediately sees the new
task appear in the list without the page reloading.

**Why this priority**: This is the smallest end-to-end slice that proves the
app works at all — it exercises rendering, persistence, and the
fragment-update interaction model that the HTMX inspiration calls for. It is
the MVP.

**Independent Test**: Open the app on a fresh device, observe the existing
todos list (possibly empty), submit a new todo via the input, refresh the
page, and confirm the new todo is still listed. Delivers value as a
read/append-only list even before completion or deletion exists.

**Acceptance Scenarios**:

1. **Given** the app has been opened and contains zero todos, **When** the
   visitor types "Buy milk" into the input and submits it, **Then** "Buy
   milk" appears in the visible list within one interaction (no full-page
   reload), and the input is cleared and ready for the next entry.
2. **Given** the app contains three existing todos, **When** the visitor
   reloads the page, **Then** all three todos are shown in a stable order.
3. **Given** the visitor types only whitespace into the input, **When** they
   submit, **Then** no todo is created and the visitor is informed the entry
   is empty.

---

### User Story 2 - Mark a todo done or open (Priority: P2)

A visitor toggles a todo between "open" and "done" by interacting with it
directly in the list (e.g., clicking a checkbox). The visual state updates
immediately and persists across reloads.

**Why this priority**: Toggling completion is the second-most-essential
todo-list capability. It builds on US1's list rendering but is independently
testable: even with delete absent, a user can fully use the app as a
checklist.

**Independent Test**: With at least one todo in the list, toggle it to done,
reload the page, and confirm it is still shown as done. Toggle back to open,
reload, confirm it is open again.

**Acceptance Scenarios**:

1. **Given** a todo "Buy milk" exists in the open state, **When** the visitor
   marks it done, **Then** the todo's visual state changes to "done" without
   a full-page reload, and the change persists across a subsequent reload.
2. **Given** a todo is in the done state, **When** the visitor marks it open
   again, **Then** the todo's visual state changes back to "open" and
   persists across reload.

---

### User Story 3 - Delete a todo (Priority: P3)

A visitor removes a todo from the list. The todo disappears immediately and
does not return on reload.

**Why this priority**: Cleanup is desirable but not required for the app to
deliver value — visitors can already track work via US1 and US2. Deletion
arrives last because it is destructive and non-recoverable.

**Independent Test**: With at least one todo in the list, delete it, confirm
it disappears, reload the page, confirm it is gone.

**Acceptance Scenarios**:

1. **Given** a todo exists in the list, **When** the visitor deletes it,
   **Then** it disappears from the visible list within one interaction (no
   full-page reload) and is no longer present after reload.
2. **Given** the visitor deletes the only todo in the list, **When** the
   list re-renders, **Then** an empty-state hint is shown indicating no
   todos exist yet.

---

### Edge Cases

- The visitor submits text containing HTML or script-like content — the app
  MUST render it as plain text and MUST NOT execute it.
- Two browser tabs are open against the same app: a change made in one tab is
  not automatically reflected in the other until the second tab reloads.
  This divergence is acceptable for v1 and MUST NOT cause data corruption.
- The persistence layer is briefly unavailable when an action is submitted —
  the visitor MUST see a clear failure message rather than a silent loss of
  the action.
- The visitor submits an extremely long todo (e.g., 10 KB of text) — the app
  MUST either accept it intact or refuse it with a clear length-limit
  message; it MUST NOT silently truncate.
- The visitor submits the same todo text twice — both entries are accepted
  as independent todos (duplicates are allowed).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST display the full list of existing todos when the
  app is opened.
- **FR-002**: System MUST allow a visitor to create a new todo by entering
  text and submitting it.
- **FR-003**: System MUST reject an empty or whitespace-only submission and
  inform the visitor.
- **FR-004**: System MUST persist todos so they survive browser refreshes
  and the closure of the underlying serverless compute environment.
- **FR-005**: System MUST allow a visitor to toggle a todo between an "open"
  and a "done" state.
- **FR-006**: System MUST allow a visitor to delete a todo.
- **FR-007**: System MUST update the visible list in response to add,
  toggle, and delete actions without a full-page reload.
- **FR-008**: System MUST escape user-supplied todo text so that HTML or
  script content is rendered as plain text and cannot execute in the
  browser.
- **FR-009**: System MUST surface a visible failure message when an action
  cannot be completed (e.g., persistence unavailable), and MUST NOT leave
  the list in a state that disagrees with persisted truth.
- **FR-010**: System MUST present todos in a stable, predictable order
  across reloads (e.g., by creation time).
- **FR-011**: System MUST display an empty-state hint when no todos exist.

### Key Entities

- **Todo**: A single task entry. Attributes: a unique identifier, the
  visitor-supplied text, a state of "open" or "done", and a creation
  timestamp used for ordering.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A returning visitor sees their existing todos rendered within
  2 seconds of opening the app on a typical broadband connection.
- **SC-002**: After submitting an add, toggle, or delete action, the visible
  list reflects the change within 500 milliseconds on a typical broadband
  connection.
- **SC-003**: 100% of todos created in one session are still present in the
  next session opened from a different browser session, until explicitly
  deleted.
- **SC-004**: A first-time visitor can add, mark done, and delete one todo
  in fewer than 5 distinct interactions total.
- **SC-005**: Zero successful submissions are silently lost: every submitted
  action either appears in the list or surfaces a visible error.
- **SC-006**: No todo text submitted by a visitor is rendered as executable
  HTML or script in any browser session.

## Assumptions

- **Single shared list, no authentication**: Following the
  `kaihendry/helloworld` inspiration, the app is a small public demo. There
  is one global todo list and any visitor with the URL can read and modify
  it. Multi-user accounts and authentication are out of scope for v1.
- **Deployment target**: AWS SAM is the chosen deployment mechanism per the
  user's request. The app is expected to run as serverless compute behind
  a public HTTPS endpoint.
- **Interaction model**: Following the HTMX inspiration, the server returns
  HTML fragments in response to actions and the page swaps them into the
  DOM. There is no SPA framework, no client-side state store, and no
  separate JSON API consumed by client-side JavaScript.
- **Browser support**: Modern evergreen browsers (latest two versions of
  Chrome, Firefox, Safari, Edge). Legacy browsers are out of scope.
- **No offline mode**: The app requires connectivity to add, toggle, or
  delete. Read-only caching of the last-rendered page by the browser is
  acceptable but not a feature commitment.
- **Persistence durability**: A managed AWS data store appropriate for
  serverless workloads will be selected at planning time; durability is
  expected to match standard AWS managed-service guarantees.
- **Rate / abuse**: As a public demo, basic AWS-native throttling is
  sufficient for v1. Rate-limiting by visitor identity is out of scope
  because there is no identity.
