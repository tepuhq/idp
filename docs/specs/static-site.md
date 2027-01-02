# Spec: static site workflow

- **Status:** Draft, to be reviewed before the implementation
- **Manual reference:** [Stage 4 lab](../labs/stage-4.md)

## Goal

A developer sends a name and a title to the Tepu backend and receives the URL of a static site. The developer can check the site and delete it. Tepu performs the operations that stage 4 performed by hand.

Out of scope: authentication, custom files, updating a site, listing sites, a database, background workers and the UI.

## API

The backend listens on `127.0.0.1:8081`, because it has no authentication. Port 8080 is used by the stage 6 tasks.

| Request | Success | Meaning |
| ------- | ------- | ------- |
| `POST /sites` with `{"name": "demo", "title": "Hello"}` | 201 and the site | Create the site, or resume an incomplete one |
| `GET /sites/{name}` | 200 and the site | Report the current state |
| `DELETE /sites/{name}` | 204 | Delete the site and its files |

Site:

```json
{
  "name": "demo",
  "status": "ready",
  "url": "http://tepu-site-demo.s3-website-us-east-1.localhost:4566/",
  "steps": [
    { "name": "bucket", "done": true },
    { "name": "index", "done": true },
    { "name": "website", "done": true }
  ]
}
```

`url` is present only when the status is `ready`. `internal/s3store` builds it from the endpoint and the region:

- Floci: `http://<bucket>.s3-website-<region>.localhost:<port>/`
- AWS: `http://<bucket>.s3-website-<region>.amazonaws.com/`. Newer regions use a dot instead of a dash before the region

Errors:

```json
{
  "error": {
    "code": "step_failed",
    "message": "Could not upload the index page. Send the same request again to resume.",
    "step": "index"
  }
}
```

| Status | `code` | When |
| ------ | ------ | ---- |
| 400 | `invalid_request` | The JSON, name or title is invalid. Nothing is created |
| 404 | `not_found` | The site does not exist, including a repeated delete |
| 409 | `already_exists` | `POST` for a site that is already `ready` |
| 409 | `not_managed` | The bucket exists, but does not have the Tepu tag |
| 500 | `internal_error` | An unexpected error in Tepu, not caused by the request or by S3 |
| 502 | `step_failed` | An S3 operation failed. `step` names it |

`step` is present only in `step_failed`:

| `step` | Operation that failed |
| ------ | --------------------- |
| `inspect` | Reading the state, in any request |
| `bucket` | Creating or deleting the bucket |
| `index` | Uploading `index.html` |
| `website` | Enabling the website |
| `files` | Deleting the objects |

The message is for the user. The original error goes to the log.

## Validation

- `name`: 3 to 40 characters, matching `^[a-z0-9]+(-[a-z0-9]+)*$`
- `title`: 1 to 100 characters, after removing spaces at both ends. Characters are counted, not bytes, so `á` counts as one. It is escaped in the HTML
- The bucket name is `tepu-site-<name>`, within the S3 limit of 63 characters
- Validation is done by Tepu, because Floci accepts names that AWS rejects, such as `Bad_Name`

## Ownership

- Tepu owns the bucket, its website configuration and all of its objects, through direct calls with the AWS SDK for Go. Terraform owns nothing in this workflow
- Reason: this workflow needs to report and resume individual steps. Terraform would add a state file and a process to manage for three resources
- The tag `managed-by=tepu` marks the bucket. Tepu never changes or deletes a bucket without it

## State

The state is read from S3 on every request. Tepu stores nothing, so a restart loses nothing.

| Step | Done when |
| ---- | --------- |
| `bucket` | The bucket exists and has the Tepu tag |
| `index` | The object `index.html` exists |
| `website` | The bucket has a website configuration |

- `ready`: every step is done
- `incomplete`: the bucket exists, but another step is missing
- No bucket: the site does not exist

The HTTP status of the site URL is not used. In stage 4, it returned 200 before the site was configured.

## Create

1. Validate the input
2. Read the state. Stop if the site is `ready` or the bucket is not managed by Tepu
3. Run only the missing steps, in order:
   1. `bucket`: create the bucket with the tag in the same call
   2. `index`: upload `index.html` with `Content-Type: text/html; charset=utf-8`
   3. `website`: set `index.html` as the index document
4. Read the state again and return it

The existence check is required. In `us-east-1`, creating a bucket that the account already owns succeeds, so the create call does not reveal a conflict.

## Delete

1. Read the state. Stop if the bucket does not exist or is not managed by Tepu
2. Delete every object, page by page
3. Delete the bucket. Its website configuration is removed with it

Delete also works on an incomplete site.

## Failures

- Creation stops at the first failed step and keeps the completed ones. There is no automatic rollback
- Sending the same `POST` again resumes from the missing step
- A failed delete can also be repeated

## Target and endpoint safety

`TEPU_TARGET` says where the resources are created:

| `TEPU_TARGET` | `AWS_ENDPOINT_URL` |
| ------------- | ------------------ |
| `floci` (default) | Required. The host must be `localhost`, `127.0.0.1` or `::1` |
| `aws` | Must not be set |

- The backend does not start with any other combination, so it never reaches real AWS by accident
- The target is written to the log at startup
- With `floci`, the checked endpoint is set explicitly on the S3 client, because variables such as `AWS_ENDPOINT_URL_S3` would otherwise replace it

## Module boundaries

| Package | Responsibility | Does not know about |
| ------- | -------------- | ------------------- |
| `internal/config` | Read and check the environment | HTTP, S3 |
| `internal/site` | Validation, state, order of the steps, errors | HTTP, AWS SDK |
| `internal/s3store` | S3 calls | HTTP, order of the steps, site names |
| `internal/httpapi` | JSON, routes, status codes | AWS SDK |
| `internal/flocitest` | Start a temporary Floci for the integration tests | The workflow |

- `internal/site` defines the interface that `internal/s3store` implements. Tests of the workflow use a fake implementation of it
- `internal/site` never imports `internal/s3store`. `cmd/tepu` creates the store and gives it to the service
- `internal/site` converts the site name to the bucket name. `internal/s3store` receives only bucket names
- `internal/site` defines the workflow errors. Only `internal/httpapi` converts them to status codes

## Tests

- Validation: valid and invalid names and titles
- Endpoint check: missing, local and remote endpoints
- Workflow, with the fake: create, a failure in each step followed by a retry, an existing site, a bucket not managed by Tepu, and delete
- HTTP: the status and `code` of each row of the error table
- S3 adapter: create, inspect and delete a bucket in a real Floci, started in a temporary container by testcontainers
- `go test ./...` does not need Docker or Floci. The S3 adapter tests have the build tag `integration` and need Docker: `go test -tags=integration ./...`
- GitHub Actions runs both in separate jobs
- The complete flow, through the HTTP API, is checked against Floci by hand in the lab

## Known limits

- The state does not tell a half-created site from a half-deleted one. Both are `incomplete`
- The cause of a past failure is only in the log
- Two simultaneous requests for the same name are not coordinated
- Bucket names are global on AWS, so `tepu-site-<name>` could already belong to another account
