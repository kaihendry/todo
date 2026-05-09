# todo

A tiny todo app deployed on AWS SAM, inspired by HTMX and the
[`kaihendry/helloworld`](https://github.com/kaihendry/helloworld) Go-on-Lambda
pattern. The server returns HTML fragments; the browser swaps them into the
DOM via HTMX. There is no SPA framework and no client-side build step.

## Quick start

```bash
make dev      # PORT=8080 go run . — uses an in-memory store
make test     # unit tests
make deploy   # sam build && sam deploy
```

Full developer instructions, including dynamodb-local for the integration
test path, are in [`specs/001-todo-sam-htmx/quickstart.md`](specs/001-todo-sam-htmx/quickstart.md).

## Spec, plan, tasks

This project was built with [Spec Kit](https://github.com/github/spec-kit).
The authoritative documents live under `specs/001-todo-sam-htmx/`:

- [`spec.md`](specs/001-todo-sam-htmx/spec.md) — what the app does and why
- [`plan.md`](specs/001-todo-sam-htmx/plan.md) — tech stack and architecture
- [`tasks.md`](specs/001-todo-sam-htmx/tasks.md) — the task list that produced
  the implementation
- [`research.md`](specs/001-todo-sam-htmx/research.md) — the rationale for
  every technology choice
- [`contracts/http-routes.md`](specs/001-todo-sam-htmx/contracts/http-routes.md)
  — every HTTP route, request shape, and response fragment

The project's
[constitution](.specify/memory/constitution.md) defines the principles the
work must hold to (spec-driven, simple, test-first, independently
deliverable, observable).
