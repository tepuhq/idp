# Stage 3: Reproduce resources with Terraform

## Environment

- Date: 01/01/2027
- OS: Windows 11
- Floci version: v2.3.0
- AWS CLI version: v2.38.4
- Terraform version: v1.16.6
- AWS provider version: v6.69.1 (`~> 6.0`, pinned in `.terraform.lock.hcl`)

## Setup

- Floci running and the session configured as in Stage 1 (dummy credentials, endpoint through `AWS_ENDPOINT_URL`)
- The manual Stage 2 resources were already deleted
- The provider in `infra/provider.tf` points every used service to `var.endpoint` and skips credential, metadata and account ID checks. `s3_use_path_style` is on
- Values come from `terraform.tfvars` (copied from `terraform.tfvars.example`): region `us-east-1`, endpoint `http://localhost:4566`, dummy keys. `access_key` and `secret_key` are marked `sensitive`
- Local state only (`terraform.tfstate` in `infra/`)

```shell
. .\env.ps1
aws s3 ls
cd infra
terraform init
```

## Exercises

### 1. Plan

- Commands: `terraform plan`
- Resources defined in `infra/main.tf`: `aws_s3_bucket.app`, `aws_sqs_queue.jobs`, `aws_dynamodb_table.items`, `aws_ssm_parameter.environment`
- Result: `Plan: 4 to add, 0 to change, 0 to destroy.` Every resource was marked `+ create`, since the state was empty
- Values set in the configuration appear literally: bucket `floci-terraform-example`, queue `floci-terraform-jobs`, table `floci-terraform-items` (`PAY_PER_REQUEST`, hash key `id`), parameter `/floci/environment`. Everything else is `(known after apply)`, such as ARNs and IDs
- The SQS defaults were filled in by the provider: `visibility_timeout_seconds = 30`, `message_retention_seconds = 345600`, `max_message_size = 262144`
- The SSM `value` is shown as `(sensitive value)`, so a later change to it would not show the old and new values in the plan

```shell
terraform plan
```

### 2. Apply and verify with AWS CLI

- Commands: `terraform apply`, then AWS CLI read-only calls to confirm the resources exist
- Result: `Apply complete! Resources: 4 added, 0 changed, 0 destroyed.` Creation times: S3 bucket and SSM parameter 1s, DynamoDB table 7s, SQS queue 26s
- The CLI showed all four resources:
  - `aws s3 ls` listed `floci-terraform-example`
  - `aws sqs list-queues` returned `http://floci:4566/000000000000/floci-terraform-jobs`
  - `aws dynamodb list-tables` returned `floci-terraform-items`
  - `aws ssm get-parameter` returned `Value: "local"`, `Version: 1`, and the ARN `arn:aws:ssm:us-east-1:000000000000:parameter/floci/environment`

```shell
terraform apply
terraform state list
aws s3 ls
aws sqs list-queues
aws dynamodb list-tables
aws ssm get-parameter --name /floci/environment
```

### 3. Intentional change

- Change made: `visibility_timeout_seconds` of `aws_sqs_queue.jobs` in `main.tf`, from the default of 30 to 60
- Plan result: `~ update in-place`, `visibility_timeout_seconds = 30 -> 60`, `Plan: 0 to add, 1 to change, 0 to destroy.` The other three resources were only refreshed. The plan was not saved with `-out`, so Terraform warned that `apply` could run different actions. The `apply` planned again and showed the same change
- Apply result: `Apply complete! Resources: 0 added, 1 changed, 0 destroyed.` The modification took 25s
- Observed through the CLI: `aws sqs get-queue-attributes --attribute-names VisibilityTimeout` returned `"VisibilityTimeout": "60"`

```shell
terraform plan
terraform apply
aws sqs get-queue-attributes --queue-url http://localhost:4566/000000000000/floci-terraform-jobs --attribute-names VisibilityTimeout
```

### 4. Destroy

- Commands: `terraform destroy`
- Result: `Plan: 0 to add, 0 to change, 4 to destroy.` and after confirming, `Destroy complete! Resources: 4 destroyed.` The S3 bucket, SSM parameter and DynamoDB table took 0s. The SQS queue took 43s
- The destroy plan listed the attributes the provider had read back, such as `visibility_timeout_seconds = 60 -> null`, `sqs_managed_sse_enabled = true` and the bucket's default `AES256` encryption. These were not in `main.tf`

```shell
terraform destroy
```

## Tracked resources

- `terraform state list` shows what Terraform owns. Resources created by hand with the CLI are not in the state and Terraform does not see them
- `terraform state list` after the apply showed four addresses: `aws_dynamodb_table.items`, `aws_s3_bucket.app`, `aws_sqs_queue.jobs`, `aws_ssm_parameter.environment`

## Problems and notes

- The apply had no provider errors
- The SQS queue took 26s to create, against 1s for S3 and SSM. Terraform printed `Still creating...` at 10s and 20s before finishing
- `aws s3 list` and `aws sqs queue-list` failed with `ParamValidation: Found invalid choice`. The commands are `aws s3 ls` and `aws sqs list-queues`
- The queue ID and URL use the host `floci`, not `localhost`, as in Stage 2
- The SQS queue was the slowest resource in every operation: 26s to create, 25s to modify and 43s to destroy
- The destroy had no provider errors

## Cleanup

```shell
terraform destroy
aws s3 ls
aws sqs list-queues
aws dynamodb list-tables
aws ssm get-parameter --name /floci/environment
```

- `aws s3 ls` printed nothing, `list-queues` returned `"QueueUrls": []` and `list-tables` returned `"TableNames": []`
- `aws ssm get-parameter` failed with `ParameterNotFound`, which confirms the parameter is gone
- `terraform.tfstate`, `terraform.tfvars` and `.terraform/` are local files and should not be committed

## Tips

- Run `aws s3 ls` before `terraform apply` to confirm the endpoint is Floci
- Read the plan before applying. The `+`, `~` and `-/+` markers show create, update in place and replace
- A change shown as `-/+` destroys the resource and creates it again, so data inside it is lost
