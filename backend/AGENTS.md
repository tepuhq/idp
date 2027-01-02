# Backend

Go API that creates, reads and deletes static sites. The requests, errors and states are in the [contract of the API](../docs/specs/static-site.md). If the code changes one of them, change the contract too.

## Commands

From the root of the repository:

```shell
go -C backend vet -tags=integration ./...
go -C backend test ./...
go -C backend test -tags=integration -count=1 -timeout 5m ./...
```

The last one needs Docker: it starts its own temporary Floci. The others do not. GitHub Actions runs all three.

## Modules

| Package | Responsibility | Must not know about |
| ------- | -------------- | ------------------- |
| `cmd/tepu` | Starts the server and connects the packages | |
| `internal/config` | Reads and checks the environment | HTTP, S3 |
| `internal/site` | Validation, states, order of the steps, errors | HTTP, AWS SDK |
| `internal/s3store` | S3 calls | HTTP, order of the steps, site names |
| `internal/httpapi` | JSON, routes, status codes | AWS SDK |
| `internal/flocitest` | Temporary Floci for the integration tests | The workflow |

## Rules

- `internal/site` defines the interface `Store`, and `internal/s3store` implements it. `internal/site` never imports `internal/s3store`
- All the validation is here. The frontend only shows the message of `invalid_request`, so write it for the user
- Only `internal/httpapi` converts errors to status codes. Check the errors of `internal/site` with `errors.Is` and `errors.As`
- The original error goes only to the log. An unexpected error is never `not_found`
- A failed step stops the workflow and keeps what was done. The same request resumes it, and there is no rollback
- The state is read from S3 in every request. Do not store a copy
- Never change or delete a bucket without the tag `managed-by=tepu`
- Keep the check of `TEPU_TARGET` and `AWS_ENDPOINT_URL` in `internal/config`. It prevents reaching real AWS by accident

## Tests

- The workflow is tested with a fake `Store`, with a failure in each step
- The S3 adapter is tested against a real Floci, in files with `//go:build integration`
