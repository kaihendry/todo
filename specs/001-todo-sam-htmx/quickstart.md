# Quickstart: Todo App (SAM + HTMX)

**Feature**: `001-todo-sam-htmx`
**Date**: 2026-05-09

This is the developer onboarding doc. After `/speckit-tasks` and
`/speckit-implement`, a new contributor should be able to follow this file
end-to-end and get the app running locally and deployed.

## Prerequisites

- Go 1.22+
- AWS SAM CLI (`brew install aws-sam-cli` or equivalent)
- An AWS account with credentials in `~/.aws/credentials` or equivalent
  (only needed for `make deploy`)
- (Optional) Docker, only required for the integration test against
  `dynamodb-local`

## Local development

```bash
# Run the app locally with the in-memory store. State is lost on restart.
make dev
# equivalent to: PORT=8080 go run .

# In another terminal:
open http://localhost:8080
```

When `TODO_TABLE` is unset the app uses `memoryStore` and you do not need
an AWS connection. To exercise the DynamoDB code path locally, run
`dynamodb-local`:

```bash
docker run -p 8000:8000 amazon/dynamodb-local
aws dynamodb create-table --endpoint-url http://localhost:8000 \
  --table-name TodosLocal --billing-mode PAY_PER_REQUEST \
  --attribute-definitions AttributeName=PK,AttributeType=S AttributeName=SK,AttributeType=S \
  --key-schema AttributeName=PK,KeyType=HASH AttributeName=SK,KeyType=RANGE
PORT=8080 TODO_TABLE=TodosLocal AWS_ENDPOINT_URL=http://localhost:8000 \
  AWS_REGION=us-east-1 AWS_ACCESS_KEY_ID=fake AWS_SECRET_ACCESS_KEY=fake \
  go run .
```

## Tests

```bash
# Unit tests, no docker needed
make test
# equivalent to: go test ./...

# Integration test against dynamodb-local (requires docker)
make test-integration
# equivalent to: go test -tags=integration ./...
```

A passing run satisfies Constitution Principle III for this feature.

## Deploy to AWS

The Makefile mirrors `kaihendry/helloworld`:

```bash
make deploy
```

Under the hood:

1. `sam build` → uses the `build-Hello` Makefile target to cross-compile
   the Go binary to `bootstrap` for `linux/arm64`.
2. `sam deploy` → uploads the built artifact and applies `template.yml`
   to a CloudFormation stack named `todo-sam-htmx`.

Outputs include the API Gateway domain name. Visit it in a browser; you
should see the app.

## Verifying the user stories live

After `make deploy`, hit the deployed URL and walk the three user stories
end-to-end:

1. **US1** — Add and view: type "Buy milk", press enter, see it in the
   list. Reload, see it persist.
2. **US2** — Toggle done: tick the checkbox, see the strikethrough applied
   without a reload, reload, see the strikethrough still applied.
3. **US3** — Delete: click the delete button, watch the row disappear, and
   if it was the last todo see the empty-state hint replace it.

Each step exercises the matching SC-001..SC-006 success criterion from
the spec.

## Cleanup

```bash
make destroy
# aws cloudformation delete-stack --stack-name todo-sam-htmx
```

This removes the function, the API Gateway, the DynamoDB table, and the
CloudWatch log group. There is no other persistent state.

## Common issues

- **`go: no such tool "tool"`** — you are on Go ≤1.21. Upgrade.
- **`error: failed to create changeset`** — first deploy in a region needs
  permission to create CloudFormation stacks. Confirm IAM.
- **HTMX requests return 500** — check `sam logs --stack-name todo-sam-htmx
  --tail`. The slog entries show the underlying error with `action=...
  error=...` fields.
