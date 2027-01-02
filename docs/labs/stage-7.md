# Stage 7: Automate one workflow with Go

## Environment

- Date:
- OS: Windows 11
- Floci version: (`curl.exe -s http://localhost:4566/_floci/health` shows `version`)
- AWS CLI version:
- Go version:

## Setup

- The workflow is the static site from stage 4. The spec is [static-site.md](../specs/static-site.md)
- Work in the `jpgomesr/stage-7` branch, not in `main`
- Floci is needed only from exercise 4. Run everything from the repository root, in the same PowerShell session

```shell
docker compose -f .\local\docker-compose.yaml up -d
. .\env.ps1
curl.exe -s http://localhost:4566/_floci/health
aws s3 ls
$api = "http://127.0.0.1:8081"
```

- `aws s3 ls` should print nothing

## Exercises

### 1. Review the spec

- Read the spec and change what you do not agree with. When you are satisfied, change its status to `Accepted`
- Map each operation to the stage 4 command that did the same:

| Operation | Stage 4 command | SDK for Go |
| --------- | --------------- | ---------- |
| Create the bucket | `aws s3 mb` | `CreateBucket` |
| Upload the page | `aws s3 cp` | `PutObject` |
| Enable the website | `aws s3 website` | `PutBucketWebsite` |
| Check the bucket and its tag | Not done | `HeadBucket`, `GetBucketTagging` |
| Check the page | `aws s3 ls` | `HeadObject` |
| Check the website configuration | `aws s3api get-bucket-website` | `GetBucketWebsite` |
| Delete the files | `aws s3 rm --recursive` | `ListObjectsV2`, `DeleteObject` |
| Delete the bucket | `aws s3 rb` | `DeleteBucket` |

- Question: why does the spec not use Terraform here, if stage 3 already created a bucket with it?
- Question: why is there no automatic rollback when a step fails?
- Result:

### 2. Create the module and check the endpoint

```shell
mkdir backend
cd backend
go mod init github.com/tepuhq/idp/backend
cd ..
```

- Create `internal/config`, with a function that reads `AWS_ENDPOINT_URL` and returns an error if the endpoint is missing or not local
- Create `cmd/tepu/main.go`, which loads the configuration and starts an HTTP server on `127.0.0.1:8081`. Reuse the graceful shutdown from `apps/hello`
- Write a table test with at least: missing, `http://localhost:4566`, `http://127.0.0.1:4566`, `https://s3.amazonaws.com` and `http://localhost.example.com`
- Compare the host with `url.Parse` and `Hostname()`, not with a text search. The last case shows why

```shell
go -C backend test ./...
go -C backend run ./cmd/tepu
```

- Question: what would the SDK do if the endpoint were missing and the program started anyway?
- Result:

### 3. Validate the input

- In `internal/site`, write the validation of the name and the title, with a table test
- Include the limits (2, 3, 40 and 41 characters), `Bad_Name`, `-demo`, `demo-`, `a--b`, and a title with only spaces
- Write the function that generates the page with `html/template`, and test it with the title `<script>alert(1)</script>`
- Question: why not let S3 reject the invalid names?
- Result:

### 4. Write the S3 adapter

- In `internal/site`, define the interface the workflow needs. Use the terms of the workflow, not of the SDK. A possible start:

```go
type Store interface {
	Inspect(ctx context.Context, name string) (Inspection, error)
	CreateBucket(ctx context.Context, name string) error
	UploadIndex(ctx context.Context, name string, page []byte) error
	EnableWebsite(ctx context.Context, name string) error
	DeleteFiles(ctx context.Context, name string) error
	DeleteBucket(ctx context.Context, name string) error
}
```

- `Inspection` says if the bucket exists, if Tepu manages it, and if the page and the website configuration exist
- Implement it in `internal/s3store`:

```shell
go -C backend get github.com/aws/aws-sdk-go-v2/config github.com/aws/aws-sdk-go-v2/service/s3
```

- Points to watch:
  - Set `UsePathStyle = true` and `BaseEndpoint` in the options of `s3.NewFromConfig`
  - `PutObject` does not guess the content type, unlike `aws s3 cp`. Without it, the page is served as `application/octet-stream`
  - "Missing" is a normal answer, not a failure. `HeadBucket` and `HeadObject` return `*types.NotFound`. The website and the tags return the codes `NoSuchWebsiteConfiguration` and `NoSuchTagSet`, which you can read with `errors.As` and `smithy.APIError`
  - Any other error must be returned, never treated as "missing"
  - The tags go in `CreateBucketConfiguration.Tags`, in the same call that creates the bucket
  - `ListObjectsV2` returns up to 1000 objects per page. Use `s3.NewListObjectsV2Paginator`
- Question: what could happen if a network error were treated as "the bucket does not exist"?
- Result:

### 5. Create and report a site

- In `internal/site`, write the `Create` and `Get` operations over the interface. In `internal/httpapi`, write the routes
- Convert workflow errors to HTTP status codes only in `internal/httpapi`. Limit the body size with `http.MaxBytesReader`
- In Windows PowerShell 5.1, the double quotes inside the JSON need a backslash

```shell
go -C backend run ./cmd/tepu
```

- In another terminal, after `. .\env.ps1` and `$api`:

```shell
curl.exe -i -X POST "$api/sites" -H "Content-Type: application/json" -d '{\"name\":\"demo\",\"title\":\"Hello\"}'
curl.exe -i "$api/sites/demo"
curl.exe -i "http://tepu-site-demo.s3-website-us-east-1.localhost:4566/"
```

- Then compare the answer of the backend with AWS CLI. Write the commands that show the bucket, its tag, the object with its content type, and the website configuration
- Commands used:

```shell

```

- Result:

### 6. Test the errors

```shell
curl.exe -i -X POST "$api/sites" -H "Content-Type: application/json" -d '{\"name\":\"Bad_Name\",\"title\":\"Hello\"}'
curl.exe -i -X POST "$api/sites" -H "Content-Type: application/json" -d '{\"name\":\"demo\",\"title\":\"Hello\"}'
curl.exe -i "$api/sites/unknown"

aws s3 mb s3://tepu-site-other
curl.exe -i -X POST "$api/sites" -H "Content-Type: application/json" -d '{\"name\":\"other\",\"title\":\"Hello\"}'
```

| Case | Expected | Received |
| ---- | -------- | -------- |
| Invalid name | 400 `invalid_request` | |
| Site already exists | 409 `already_exists` | |
| Unknown site | 404 `not_found` | |
| Bucket not created by Tepu | 409 `not_managed` | |

- Check with `aws s3 ls` that the invalid request created nothing
- Result:

### 7. Fail and resume

- First with the fake: for each step, make it fail once, check that the error names the step and that the previous steps are kept, then repeat the `Create` and check that only the missing steps ran
- Then with Floci, break a site by hand:

```shell
aws s3api delete-bucket-website --bucket tepu-site-demo
curl.exe -i "$api/sites/demo"
curl.exe -i "http://tepu-site-demo.s3-website-us-east-1.localhost:4566/"
```

- Question: what is the HTTP status of the site URL, and what does Tepu report? Which one is right?
- Send the `POST` again and check that the site is `ready`
- Stop Floci, send a request, and look at the response and at the log of the backend. Start Floci again afterward. Its data is kept in a volume
- Result:

### 8. Restart the backend

- Stop the backend with Ctrl+C, start it again, and request the site
- Question: where was the state? What would be different if it were in a variable of the program?
- Result:

### 9. Delete the site

- Write the `Delete` operation and its route
- Before deleting, add a second file, to check that Tepu deletes everything it owns

```shell
aws s3 cp README.md s3://tepu-site-demo/extra.md
curl.exe -i -X DELETE "$api/sites/demo"
curl.exe -i -X DELETE "$api/sites/demo"
curl.exe -i "$api/sites/demo"
curl.exe -i -X DELETE "$api/sites/other"
aws s3 ls
```

- `tepu-site-other` must still exist, because Tepu did not create it
- Result:

## From the manual operation to the backend

| Responsibility | By hand, in stage 4 | In the backend |
| -------------- | ------------------- | -------------- |
| Validation | | |
| Order of the steps | | |
| Ownership | | |
| Status | | |
| Recovery from a failure | | |
| Deletion | | |

## Patterns for the next workflows

- Stage 8 starts from the patterns defined here. Record what you would keep and what you would change:
  - Module boundaries:
  - State model:
  - Failure handling:
  - Tests:

## Floci and AWS differences

- Floci accepted the bucket name `Bad_Name`. AWS rejects it
- Verify in Stage 9: if the bucket can be created with its tag in one call, and which permissions it needs
- Verify in Stage 9: on AWS, the site also needs public read access. Block Public Access blocks it by default
- Observed:

## Problems and notes

-

## Cleanup

- Delete the site through the backend, then the bucket created by hand, and verify with AWS CLI

```shell
aws s3 rb s3://tepu-site-other
aws s3 ls
```

- Stop the backend with Ctrl+C, then Floci

```shell
docker compose -f .\local\docker-compose.yaml down
```

- Result:

## Completion checklist

- [ ] The spec was reviewed and accepted
- [ ] A request to the backend created a site and reported its state
- [ ] An invalid request returned an understandable error and created nothing
- [ ] A failed creation was resumed
- [ ] A deletion request removed the site, and only what Tepu owns
- [ ] `go test ./...` passes without Floci
- [ ] I can trace each backend operation to a stage 4 command
- [ ] No lab bucket, backend process or Floci container is left

## Tips

- If the backend does not start because of the endpoint, run `. .\env.ps1` in that terminal
- `go -C backend vet ./...` finds common mistakes
- AWS SDK for Go v2: [developer guide](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/) and [S3 package](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3)
- Floci's documentation for this version: [S3 at tag 2.3.0](https://github.com/floci-io/floci/blob/2.3.0/docs/services/s3.md)
