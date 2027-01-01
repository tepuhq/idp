# Stage 4: Simplest deployment, a static site

## Environment

- Date: 01/01/2027
- OS: Windows 11
- Floci version: v2.3.0 (`curl.exe -s http://localhost:4566/_floci/health` shows `version`)
- AWS CLI version: v2.38.4

## Setup

- Floci running and the session configured as in Stage 1 (dummy credentials, endpoint through `AWS_ENDPOINT_URL`)
- The Stage 3 resources were already destroyed, so `aws s3 ls` should print nothing
- Run everything from the repository root, in the same PowerShell session. The variables below are used in all exercises

```shell
. .\env.ps1
aws s3 ls

$bucket = "my-site"
$api = "http://localhost:4566/$bucket"
$site = "http://$bucket.s3-website-us-east-1.localhost:4566"
```

- Use `curl.exe`, not `curl`. In Windows PowerShell 5.1, `curl` is an alias for `Invoke-WebRequest`

## Exercises

### 1. Create and upload the page

- Commands: `aws s3 mb`, `aws s3 cp --recursive`, `aws s3 ls`

```shell
New-Item -ItemType Directory site
'<!doctype html><title>Tepu</title><h1>Version 1</h1>' | Out-File -Encoding ascii site\index.html
'<!doctype html><title>Not found</title><h1>Custom 404</h1>' | Out-File -Encoding ascii site\error.html

aws s3 mb s3://$bucket
aws s3 cp site s3://$bucket/ --recursive
aws s3 ls s3://$bucket --recursive
```

- Result: the bucket was created and both objects were listed, `error.html` (60 bytes) and `index.html` (54 bytes)

### 2. Request the site before configuring it

- Question: the files are already in the bucket. Is that enough to have a website?

```shell
curl.exe -i "$site/"
```

- Result: no. The status was 200, but the body was an XML `ListBucketResult` (`Content-Type: application/xml`), not the page

### 3. Enable website hosting

- Commands: `aws s3 website`, `aws s3api get-bucket-website`

```shell
aws s3 website s3://$bucket/ --index-document index.html --error-document error.html
aws s3api get-bucket-website --bucket $bucket
curl.exe -i "$site/"
Start-Process "$site/"
```

- Result: `aws s3 website` printed nothing. `get-bucket-website` showed `index.html` as the index document and `error.html` as the error document. The site returned 200, `Content-Type: text/html` and `Version 1`

### 4. Compare the object API and website addresses

```shell
curl.exe -i "$api/"
curl.exe -i "$site/"

curl.exe -i "$api/index.html"
curl.exe -i "$site/index.html"

curl.exe -i "$api/nope"
curl.exe -i "$site/nope"
```

| Request       | Object API              | Website                     |
| ------------- | ----------------------- | --------------------------- |
| `/`           | 200, XML object listing | 200, `index.html`           |
| `/index.html` | 200, the page           | 200, the page               |
| `/nope`       | 404, XML `NoSuchKey`    | 404, HTML from `error.html` |

- `/index.html` returned the same body and `ETag` at both addresses. They differ only at the root and on a missing key
- Website hosting adds two things to object storage: a custom error page for missing keys, and an index document for the root. The root is not an HTTP redirect: `/` returned 200 with the content of `index.html`

### 5. Update the page

- Note the `ETag` before and after the upload

```shell
curl.exe -I "$site/"
'<!doctype html><title>Tepu</title><h1>Version 2</h1>' | Out-File -Encoding ascii site\index.html
aws s3 cp site\index.html s3://$bucket/index.html
curl.exe -i "$site/"
```

- Result: `Version 2` was visible on the next request, without restarting anything. The `ETag` changed from `bffe2e300cf6b0e3275a078a22ddc99f` to `1beb22a6c565538fa1dd4063baa5fc68`. `Content-Length` stayed at 54, so the size alone would not have shown the update

### 6. Find the limits of a static deployment

```shell
curl.exe -i -X POST "$site/"
```

- Result: 400 `InvalidArgument`, `POST on bucket requires ?delete parameter.` S3 itself answered, treating the POST as a bucket operation. No application code received it

## Why this does not run a Go server or a dynamic Next.js application

- S3 only stores and returns static files. It has no compute to run a server process
- A dynamic Next.js application needs a Node.js server running to handle requests, so it would not work here. Only a static export, which is plain HTML, CSS and JavaScript files, could be hosted this way
- A Go server has the same problem. A compiled binary uploaded to the bucket would be returned as a file to download, and nothing would execute it or listen on a port

## Commands that change state

| Changes state                                                                                                                              | Read-only                                                                   |
| ------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
| `aws s3 mb`, `aws s3 cp` (upload), `aws s3 website`, `aws s3api delete-bucket-website`, `aws s3 rm`, `aws s3 rb` | `aws s3 ls`, `aws s3api get-bucket-website`, `curl.exe -i` (GET), `curl.exe -I` (HEAD) |

## Floci and AWS differences

- Floci served the site to anonymous requests with no bucket policy. On AWS, the objects need public read access, and Block Public Access blocks it by default
- Verify in Stage 9: how AWS answers a website request when the bucket has no website configuration, and which status it returns for a POST

## Problems and notes

- A 200 status does not prove the site is working. Before the website configuration, the same URL returned 200 with the object listing
- The lab ran from `infra/` instead of the repository root, so the local folder was created at `infra/site`

## Cleanup

- Remove the website configuration first and look at the response body

```shell
aws s3api delete-bucket-website --bucket $bucket
aws s3api get-bucket-website --bucket $bucket
curl.exe -i "$site/"
```

- Result: `get-bucket-website` failed with `NoSuchWebsiteConfiguration`. The URL **still returned 200**, but with the XML listing again. Check the body, not only the status

- Then delete the objects and the bucket, in that order

```shell
aws s3 rm s3://$bucket --recursive
aws s3 rb s3://$bucket
curl.exe -i "$site/"
aws s3 ls
```

- Result: the site URL returned 404 `NoSuchBucket` and `aws s3 ls` printed nothing

- Delete the local `site` folder, which is not in `.gitignore`. Run this from the directory where it was created (`infra/` in this run)

```shell
Remove-Item -Recurse site
```

- Stop Floci when finished

```shell
docker compose -f .\local\docker-compose.yaml down
```

## Completion checklist

- [x] A local HTTP request returned the expected page
- [x] The update became visible
- [x] I can explain why this strategy does not run a Go server or a dynamic Next.js application
- [x] The site URL no longer serves the page and no bucket is left

## Tips

- The website address depends on the bucket name and region: `<bucket>.s3-website-<region>.localhost:4566`
- If you open a new terminal, run `. .\env.ps1` and set `$bucket`, `$api` and `$site` again
- If the browser shows an old version, compare with `curl.exe` before blaming the deployment
