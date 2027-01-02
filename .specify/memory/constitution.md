# Tepu IDP Constitution

## Core Principles

### I. Local by Default

Every local operation MUST target Floci with dummy credentials. Real AWS MUST require an explicit
`TEPU_TARGET=aws`.

**Reason**: a mistake must not create paid resources.

### II. Manual Before Automated

A new AWS service MUST have a manual lab in `docs/labs` before its spec.

**Reason**: we only automate operations we understand.

### III. Clear Module Boundaries

- Workflow packages MUST NOT import HTTP, the AWS SDK or Terraform code. They define the interfaces
  that adapters implement.
- Only `internal/httpapi` converts errors to HTTP status codes.

**Reason**: how resources are provisioned can change without changing the workflow.

### IV. One Source of Truth for Each Question

- For infrastructure provisioned with Terraform, its state says what Tepu owns.
- For existing SDK workflows, the `managed-by=tepu` tag says what Tepu owns.
- In both cases, the real resource says if it works.
- Tepu MUST NOT keep another copy of this information.

**Reason**: copies become wrong when something changes outside Tepu.

### V. Terraform Owns the Infrastructure

- New workflows MUST create, change and delete infrastructure through Terraform.
- The AWS SDK MAY only read status or handle application content, such as uploading files.
- Existing SDK workflows stay valid until a spec migrates them.
- Each resource MUST have one owner. Tepu MUST NOT change or delete what it does not own.

**Reason**: one reviewable and repeatable definition of the infrastructure.

### VI. Failures Are Resumable

- A workflow MUST stop at the first failure, name what failed, keep what was completed, and continue
  when the same request is repeated. There is no automatic rollback.
- Terraform state MUST be kept after a failure, and two operations MUST NOT use the same state at
  the same time.

**Reason**: a rollback can also fail, and losing the state means losing track of real resources.

### VII. Useful Errors

- The user MUST receive what failed and what to do next.
- The original error MUST go only to the log.
- An unexpected error MUST NOT be treated as "not found".

**Reason**: a wrong "not found" can hide or overwrite existing resources.

### VIII. Tests at the Right Level

- Workflows MUST be tested with a fake, including failures.
- Adapters, including Terraform configurations, MUST be tested against a real Floci.
- Unit tests MUST run without Docker.

**Reason**: fast tests for the rules, real tests for the integration.

### IX. Go Owns the Rules

- Validation and workflow rules MUST live in the Go backend.
- The browser MUST NOT call the backend directly, only through the Next.js server.

**Reason**: one place for the rules, and the backend has no authentication.

### X. Simplicity First

Workers, queues, databases, new services and new dependencies MUST have a concrete need recorded in
the plan.

**Reason**: each one adds failures and maintenance.

## Governance

- **Amendments**: change this file in a pull request that explains the reason for the change.
- **Versioning**: MAJOR removes or redefines a principle, MINOR adds or expands one, and PATCH only
  clarifies the text.
- **Compliance**: the `Constitution Check` of each plan evaluates every principle. A violation is
  either corrected or justified in the `Complexity Tracking` section of the plan.

**Version**: 1.0.0 | **Ratified**: 2027-01-02 | **Last Amended**: 2027-01-02
