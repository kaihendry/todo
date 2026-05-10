STACK = todo-sam-htmx
VERSION = $(shell git rev-parse --abbrev-ref HEAD)-$(shell git rev-parse --short HEAD)
SAM_CLI_TELEMETRY = 0

DDB_LOCAL_URL = http://localhost:8000
TODO_TABLE_LOCAL = TodosLocal

dev:
	PORT=8080 go run .

# Run with a local DynamoDB (start it first: docker run -p 8000:8000 amazon/dynamodb-local).
# Idempotently creates the table on first run.
dev-ddb:
	@nc -z localhost 8000 || (echo "[dev-ddb] dynamodb-local not on localhost:8000 — start with: docker run -p 8000:8000 amazon/dynamodb-local" && exit 1)
	@AWS_ACCESS_KEY_ID=fake AWS_SECRET_ACCESS_KEY=fake AWS_REGION=us-east-1 \
	  aws dynamodb describe-table --endpoint-url $(DDB_LOCAL_URL) --table-name $(TODO_TABLE_LOCAL) >/dev/null 2>&1 || \
	 AWS_ACCESS_KEY_ID=fake AWS_SECRET_ACCESS_KEY=fake AWS_REGION=us-east-1 \
	  aws dynamodb create-table --endpoint-url $(DDB_LOCAL_URL) \
	    --table-name $(TODO_TABLE_LOCAL) --billing-mode PAY_PER_REQUEST \
	    --attribute-definitions AttributeName=PK,AttributeType=S AttributeName=SK,AttributeType=S \
	    --key-schema AttributeName=PK,KeyType=HASH AttributeName=SK,KeyType=RANGE >/dev/null
	PORT=8080 TODO_TABLE=$(TODO_TABLE_LOCAL) AWS_ENDPOINT_URL_DYNAMODB=$(DDB_LOCAL_URL) \
	  AWS_REGION=us-east-1 AWS_ACCESS_KEY_ID=fake AWS_SECRET_ACCESS_KEY=fake \
	  go run .

test:
	go test ./...

test-integration:
	@echo "Make sure dynamodb-local is running: docker run -p 8000:8000 amazon/dynamodb-local"
	go test -tags=integration ./...

build-Todo:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o $(ARTIFACTS_DIR)/bootstrap

deploy:
	rm -f ./todo ./bootstrap
	sam build
	sam deploy --no-progressbar --resolve-s3 \
	 --stack-name $(STACK) --parameter-overrides Version=$(VERSION) \
	 --no-confirm-changeset --no-fail-on-empty-changeset --capabilities CAPABILITY_IAM

validate:
	sam validate --lint

destroy:
	aws cloudformation delete-stack --stack-name $(STACK)

sam-tail-logs:
	sam logs --stack-name $(STACK) --tail

sync:
	sam sync --watch --stack-name $(STACK)

sam-list-endpoints:
	sam list stack-outputs --stack-name $(STACK)
