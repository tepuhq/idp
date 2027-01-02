# Tepu: Learning Roadmap

## Approach

Learn the resource lifecycle locally before automating it. Floci is the primary environment for initial experiments; a real AWS account is an optional, later validation environment. The sequence is: perform operations manually with AWS CLI, reproduce understood resources with Terraform, compare deployment strategies, then design automation in Go and self-service in Next.js.

Each stage is a learning milestone. Local success proves behavior only for the tested Floci version and configuration. Record that version, the operations exercised, observed results, and cleanup. A future labs document can expand these milestones into command-by-command exercises.

Use a dedicated local CLI profile or shell session with **dummy credentials**, an explicit Floci endpoint, and a chosen test region. Keep real AWS credentials out of local labs and the repository. Verify the endpoint before creating resources; configure Terraform endpoints for every service used. Floci's [quick start](https://floci.io/floci/getting-started/quick-start/) and [Terraform guide](https://floci.io/floci/getting-started/terraform/) describe this setup without an AWS account.

## Stage 1: Local toolchain and endpoint safety

- **Status:** Done (10/21/2026), tested with Floci v2.3.0
- **Learn:** Install and start Floci; install AWS CLI and Terraform; understand Docker, CLI profiles, regions, dummy credentials, and endpoints.
- **Exercise:** Follow Floci's [installation](https://floci.io/floci/getting-started/installation/) and quick start. Make a read-only AWS CLI request to Floci. Initialize a Terraform configuration with local service endpoints, without applying resources.
- **Complete when:** Floci responds, the CLI request uses dummy credentials and its local endpoint, Terraform initializes, and you can explain how to prevent a local command from targeting AWS.
- **Clean up:** Stop Floci and remove temporary CLI profiles or shell variables. Retain installation notes and the tested version.

## Stage 2: Manual resources with AWS CLI

- **Status:** Done (10/30/2026), tested with Floci v2.3.0
- **Learn:** Create, inspect, use, and delete resources individually. Start with S3 objects and an SQS queue; the required operations are documented by Floci for [S3](https://floci.io/floci/services/s3/) and [SQS](https://floci.io/floci/services/sqs/).
- **Exercise:** Create a bucket, upload and retrieve an object; create a queue, send and receive a message; inspect both resources. Record dependencies and cleanup order. The two resources are independent in this lab.
- **Complete when:** You can reproduce the operations from notes, verify the object content and received message, and identify which commands change state.
- **Clean up:** Delete the object before the bucket; acknowledge or remove the message and delete the queue. List the resources afterward to confirm removal.

## Stage 3: Reproduce resources with Terraform

- **Status:** Done (01/01/2027), tested with Floci v2.3.0
- **Learn:** Provider configuration, resources, variables, outputs, local state, plans, drift, and destruction. The [Floci Terraform guide](https://floci.io/floci/getting-started/terraform/) uses dummy credentials and explicit service endpoints.
- **Exercise:** After removing the manual resources, define an equivalent S3 bucket and SQS queue with Terraform and local state. Inspect the plan, apply it to Floci, verify with AWS CLI, and make one intentional configuration change. If the provider calls an unsupported operation, record the exact failure rather than assuming that the service listing guarantees Terraform compatibility.
- **Complete when:** You can explain the plan before applying it, identify tracked resources, and observe the intentional change through CLI inspection.
- **Clean up:** Run `terraform destroy` against Floci and verify removal with AWS CLI. Remove any leftover objects.

## Stage 4: Simplest deployment, a static site

- **Status:** Done (01/01/2027), tested with Floci v2.3.0
- **Learn:** The difference between object storage and website hosting, and the limits of a static deployment.
- **Exercise:** Publish a small page with Floci's [S3 website hosting](https://floci.io/floci/services/s3/). Compare the object API and website addresses, then update the page. Floci documents GET/HEAD website requests, index resolution, and error documents; advanced routing rules are outside this lab.
- **Complete when:** A local HTTP request returns the expected page, an update becomes visible, and you can explain why this strategy does not run a Go server or a dynamic Next.js application.
- **Clean up:** Delete website configuration and objects, then the bucket. Confirm that the site URL no longer serves the page.

## Stage 5: A Go HTTP application on emulated EC2

- **Status:** Done (01/01/2027), tested with Floci v2.3.0
- **Learn:** Server deployment responsibilities: runtime preparation, startup, network reachability, logs, and shutdown.
- **Exercise:** Use a small learning-only Go HTTP application. Provision an EC2 instance manually with AWS CLI, start the application, and inspect its response and logs. Document Docker access and the AMI-to-image mapping required by Floci's [EC2 implementation](https://floci.io/floci/services/ec2/).
- **Complete when:** The endpoint responds locally, you can locate the instance and its logs, and you can explain how a Docker-backed instance differs from an AWS VM. Record the networking mode used and its limitations.
- **Clean up:** Terminate the instance, remove lab-specific network or key resources, and confirm that the application endpoint and instance container are gone.

## Stage 6: Containers with ECR and ECS

- **Status:** Done (01/01/2027), tested with Floci v2.3.0
- **Learn:** Run the same Go application as a local container, then add image storage and task orchestration.
- **Exercise:** Build the image locally, create an emulated ECR repository, push the image, and start an ECS task or service using AWS CLI. Inspect image, task, container, network, and log state. Floci documents a [Docker-backed ECR registry](https://floci.io/floci/services/ecr/) and [Docker-backed ECS tasks](https://floci.io/floci/services/ecs/) in its default execution mode. Confirm Docker access before this lab.
- **Complete when:** The containerized endpoint responds, the image is visible in ECR, and the task's actual running state and logs can be inspected. Compare setup steps, dependencies, update path, and cleanup with stages 4 and 5.
- **Clean up:** Stop tasks; remove any service, task definitions, cluster, and ECR repository in dependency order; remove the local test image and check for remaining Floci-managed containers.

## Stage 7: Automate one workflow with Go

- **Status:** Done (01/02/2027), tested with Floci v2.3.0
- **Learn:** Map a completed manual workflow to backend operations for validation, resource ownership, status reporting, failure recovery, and deletion.
- **Exercise:** Write a short Markdown spec of the operations the Tepu modular monolith must perform for one completed local workflow, then implement that narrow workflow yourself in Go. Its module boundaries, state model, failure handling, and tests become the reference for later workflows. Decide whether Terraform or direct service calls own each resource; do not assign both to the same resource. Keep every local operation pointed at Floci.
- **Complete when:** A request to the Go backend creates and reports a local resource, an invalid request produces an understandable failure, and a deletion request removes the resource. You can trace those outcomes to the previously documented manual operations.
- **Clean up:** Use the Go deletion path, verify removal with AWS CLI, and stop the backend and any temporary processes.

## Stage 8: Build a narrow Next.js self-service flow

- **Status:** Implemented and tested locally (01/02/2027) with Floci v2.3.0. Missing: the workflow on GitHub
- **Learn:** Present an application template and its lifecycle while exposing infrastructure status and errors.
- **Exercise:** Before starting, set up Spec Kit and write its constitution from the patterns established in stage 7. Then build one small user journey with spec-driven development: select a template, submit inputs, inspect progress, view the resulting resource or endpoint, and request deletion. Implement the first screen yourself to establish the frontend patterns. Connect the UI to the Go workflow from stage 7. Keep asynchronous workers an open decision until a concrete workflow requires them.
- **Complete when:** The UI can create, display, and delete one local application or resource through Go; it shows a useful error for an invalid request; and the lifecycle can be traced from the screen to Floci.
- **Clean up:** Delete test resources through the UI, verify removal with AWS CLI, and stop local frontend and backend processes.

## Stage 8.5: Move provisioning to Terraform

- **Learn:** Run Terraform from the Go backend: state ownership, locking, plan review, partial failures, and how long an apply takes compared with direct service calls.
- **Exercise:** First, reproduce the static site by hand with Terraform against Floci: create it, break one resource, apply again, and destroy it. Then write a spec with Spec Kit to migrate the stage 7 workflow. The spec must decide where the state of each site is stored and how it is locked, how Go runs Terraform, who uploads the page, which progress the UI can show when the separate steps become one apply, and what happens to sites created by the SDK version. Keep the HTTP API unless the spec justifies a change, and update the [static site spec](specs/static-site.md) with the new ownership decision. Measure the duration of the operations before deciding whether a worker is needed.
- **Complete when:** The stage 8 UI creates, displays, resumes, and deletes a site whose infrastructure is owned by Terraform; a failed apply is resumed without losing the state or duplicating resources; simultaneous operations on the same site are refused or serialized; and the comparison with the SDK version is recorded.
- **Clean up:** Delete the sites through the UI, verify removal with AWS CLI, confirm that no Terraform state still lists resources, and stop local processes.

## Stage 9: Optional validation on AWS

- **Learn:** Check which local assumptions hold in real AWS, especially identity, networking, runtime behavior, observability, and costs.
- **Exercise:** Only if desired, select the smallest completed workflow and prepare a separate AWS account or environment, credentials, budget, inventory, and teardown procedure. Review expected resources and charges before running it. This stage is never a prerequisite for any earlier stage.
- **Complete when:** The selected workflow has been observed on AWS, differences from Floci are recorded, and every created resource is accounted for.
- **Clean up:** Delete resources in dependency order, inspect for leftovers, and review billing afterward.

## Improvements after stage 8

Stage 8 focuses on the screens and accepts these limits of the stage 7 backend. After it, each improvement is a separate feature with its own Spec Kit spec. Their order relative to stage 8.5 is still open.

| Improvement | Limit accepted in stage 8 | To decide in the spec |
| ----------- | ------------------------- | --------------------- |
| Resume a site without typing the title again | `GET` does not return the title, because Tepu does not store it. The user types it again, and it is ignored if the page was already published | Where to store the title, and if a different title should update a published page |
| List the existing sites | There is no route to list them. The user needs the name or the saved address | How to find only the sites that Tepu manages, and what to show for the incomplete ones |
| Support more than one developer | There is no authentication, the backend and the UI only accept connections from the same machine, and simultaneous changes to the same site are not coordinated | How to authenticate, who owns each site and who can change it, how to coordinate simultaneous changes, and if principle IX of the constitution needs a new reason |

## Emulation limits and trade-offs

Floci's [service matrix](https://floci.io/floci/services/) is a discovery aid, not a guarantee of complete AWS compatibility. Verify the operations and integrations used by each lab against its service documentation and the tested Floci version. Its EC2 instances are Docker containers rather than AWS VMs, and Docker networking does not reproduce every VPC or security group behavior. ECS can run Docker containers, while mock mode reports task state without running them. The local ECR registry and authentication differ from AWS ECR, and S3 website hosting does not implement advanced routing rules. A successful local deployment therefore establishes local behavior, not AWS equivalence. [EC2](https://floci.io/floci/services/ec2/), [ECS](https://floci.io/floci/services/ecs/), [ECR](https://floci.io/floci/services/ecr/), [S3](https://floci.io/floci/services/s3/).

AWS CLI exposes individual calls and dependencies. Terraform makes known infrastructure repeatable but introduces state and change review. Go and Next.js add self-service and must account for partial failures and user feedback. Kubernetes, multiple backend services, and workers should wait for evidence from the simpler workflows.

## Decision status

### Confirmed decisions

- Floci is the primary environment for initial experiments; real AWS validation is optional and later.
- Local labs use dummy credentials and explicit local endpoints.
- Manual AWS CLI work precedes Terraform for the same resource lifecycle; Go and Next.js automation follows the manual labs.
- The first Go workflow (stage 7) is implemented manually. Spec-driven development starts in stage 8, and any new AWS service still gets a manual lab before its spec.
- Terraform is the target for the infrastructure that Tepu provisions. Direct calls with the AWS SDK remain for reading status and handling application content, such as uploading files. The stage 7 workflow keeps its SDK implementation until stage 8.5 migrates it, so that stage 8 changes only the UI.
- The technology direction remains Go, Next.js, AWS-compatible services, and Terraform, with a modular monolith initially.
- The frontend uses Tailwind CSS and shadcn/ui as its default components. Their code is copied to the repository, and a component is added only when a screen needs it.

### Hypotheses to validate

- S3, EC2, and ECS labs provide a useful progression from static hosting to server and container deployments.
- A narrow manual workflow provides enough evidence to design the first Go and Next.js self-service flow.

### Open questions

- Which deployment strategy should become Tepu's first managed application template?
- Which differences between Floci and AWS will matter for that template?
- Where should the Terraform state of each provisioned resource be stored, and how is it locked? Stage 8.5 decides this for local use.
- When does the platform need shared Terraform state, stronger isolation, or an asynchronous worker? The duration of an apply, measured in stage 8.5, is the first evidence for the worker.

The [overview](overview.md) records the project's scope and architectural direction.
