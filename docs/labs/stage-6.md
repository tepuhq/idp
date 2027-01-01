# Stage 6: Containers with ECR and ECS

## Environment

- Date: 01/01/2027
- OS: Windows 11
- Floci version: v2.3.0 (`curl.exe -s http://localhost:4566/_floci/health` shows `version`)
- AWS CLI version: v2.38.4
- Docker version: v29.10.2

## Setup

- ECS runs each task as Docker containers, and ECR stores images in a real registry container. Both use the Docker socket mounted in stage 5
- `local/docker-compose.yaml` sets `FLOCI_SERVICES_ECS_PUBLISH_AWSVPC_PORTS_TO_HOST`. Without it, a task that uses the `awsvpc` network mode has no port reachable from Windows
- With this option, the task uses the same port on the host: 8080. Only one container can use it at a time
- Run everything from the repository root, in the same PowerShell session

```shell
docker compose -f .\local\docker-compose.yaml up -d
. .\env.ps1
curl.exe -s http://localhost:4566/_floci/health
docker ps
aws ecr describe-repositories
aws ecs list-clusters
```

- There should be no repositories or clusters. Keep the `docker ps` output to compare later

```shell
$name = "tepu-hello"
$app = "http://localhost:8080"
```

## Exercises

### 1. Write the Dockerfile

- Create `apps/hello/Dockerfile`
- Requirements:
  - Two stages: one with the Go toolchain to build, and a small final image with only the binary
  - Build with `CGO_ENABLED=0`, so the binary does not depend on libraries of the final image
  - Accept a build argument `VERSION` (default `v1`) and pass it to `-ldflags "-X main.version=..."`
  - Run as a non-root user
  - Use the exec form, `ENTRYPOINT ["/hello"]`, so the application is PID 1 and receives `SIGTERM` directly
- The module has no dependencies, so there is no `go.sum` to copy
- Question: in stage 5 you set `GOOS` and `GOARCH`. Why are they not needed here?
- Result: the first version ignored `VERSION` and ran as root. After declaring `ARG VERSION` in the build stage and adding `USER 65532:65532`, `v1` and `v2` returned their own versions and the process ran as user 65532. The final image is `scratch` with only the binary. `GOOS` and `GOARCH` are not needed because `go build` runs inside a Linux container with the same architecture as the final image, so the default target is already correct

### 2. Build and run locally

- `--provenance=false` avoids an extra metadata manifest, which would appear in the ECR listing

```shell
docker build --provenance=false -t "${name}:v1" apps/hello
docker build --provenance=false --build-arg VERSION=v2 -t "${name}:v2" apps/hello
docker images $name

docker run -d --name $name -p 8080:8080 "${name}:v1"
curl.exe -i "$app/"
curl.exe -i "$app/health"
docker logs $name
docker stop $name
docker logs $name
docker inspect $name --format '{{.State.ExitCode}}'
docker rm $name
```

- Remove the container before continuing, because the ECS task needs port 8080
- Question: in stage 5, `docker logs` was empty. Why does it show the application now?
- Result: both images were built, with 8.37 MB each. `/` returned 200 and `Hello from Tepu v1`, and `/health` returned 200 and `ok`. `docker logs` showed the startup, both requests and, after `docker stop`, `shutting down` and `stopped`. The exit code was 0. Docker captures the output of PID 1, which is now the application. In stage 5, PID 1 was `tail -f /dev/null` and the application wrote to a file

### 3. Create the repository and push the images

- Write `aws ecr create-repository` yourself, with the name in `$name`. Save `repository.repositoryUri` in `$repo`
- Then log in and push. `$registry` is the part of the URI before the first `/`

```shell
$registry = $repo.Split("/")[0]
aws ecr get-login-password | docker login --username AWS --password-stdin $registry

docker tag "${name}:v1" "${repo}:v1"
docker tag "${name}:v2" "${repo}:v2"
docker push "${repo}:v1"
docker push "${repo}:v2"
```

- Write `aws ecr describe-images` and record the digests. Then run `docker ps` again: which new container appeared?
- Remove the local ECR tags, so that ECS has to pull the image from the registry

```shell
docker rmi "${repo}:v1" "${repo}:v2"
```

- Question: why does the image name contain the registry address?

| Item                        | Value |
| --------------------------- | ----- |
| Repository URI              | `000000000000.dkr.ecr.us-east-1.localhost:4566/tepu-hello` |
| Digest of v1                | `sha256:fde6e63fe488a0d499cc109829e519e4a4224bac5cae72a194a64ce83b28d6ba` |
| Digest of v2                | `sha256:cf2a14bb29a1d87b77e2a7f8312dc711fb120bb6280351f6e7356480e3711c9a` |
| Container that stores images | `floci-aws-ecr-registry` |

- Commands used:

```shell
$repo = aws ecr create-repository --repository-name $name --query repository.repositoryUri --output text
aws ecr describe-images --repository-name $name
```

- Result: both images were pushed. `describe-images` listed `v1` and `v2`, about 2.5 MB each, with the same digests that `docker push` returned. The `v2` push reused one layer and sent only the one with the binary. The image name contains the registry address because Docker uses it to know where to push and pull the image

### 4. Register the task definition

- Create `apps/hello/task-definition.json`. Use a file because Windows PowerShell 5.1 removes the double quotes of inline JSON. Save it as UTF-8 without BOM
- `aws ecs register-task-definition --generate-cli-skeleton` shows every field. You need only these:

| Field | Value |
| ----- | ----- |
| `family` | `tepu-hello` |
| `requiresCompatibilities` | `FARGATE` |
| `networkMode` | `awsvpc`, required by Fargate |
| `cpu` / `memory` | `"256"` / `"512"` |
| `executionRoleArn` | `arn:aws:iam::000000000000:role/tepu-hello-execution`. The role does not exist here, but AWS needs a real one |
| One container: `name`, `image`, `essential` | `hello`, the `v1` URI, `true` |
| `portMappings` | container port 8080, TCP |
| `stopTimeout` | `15`, more than the 10 seconds the application waits during shutdown |
| `logConfiguration` | driver `awslogs`, with the options `awslogs-group` = `/ecs/tepu-hello`, `awslogs-region` = `us-east-1` and `awslogs-stream-prefix` = `ecs` |

- Register revision 1 with `--cli-input-json file://apps/hello/task-definition.json`
- Change only the image tag to `v2` and register again. This creates revision 2
- Question: what is the difference between an image, a task definition and a task?
- Commands used:

```shell
# Validates the structure of the file without registering it
aws ecs register-task-definition --cli-input-json file://apps/hello/task-definition.json --generate-cli-skeleton output

# Run once with the v1 tag and again with the v2 tag
aws ecs register-task-definition --cli-input-json file://apps/hello/task-definition.json
```

- Result: the first version of the file was rejected, because `portMappings` and `stopTimeout` were outside `containerDefinitions` and `requiresCompatibilities` was not a list. After the fix, `tepu-hello:1` (image `v1`) and `tepu-hello:2` (image `v2`) were registered as `ACTIVE`. Registering again created a new revision and did not change the first one. The image is the packaged application, the task definition describes how to run it (image, CPU, memory, ports and logs), and a task is a running copy of a task definition revision

### 5. Run a task

- Write these commands yourself:
  1. `aws ecs create-cluster`: name `tepu`
  2. `aws logs create-log-group`: name `/ecs/tepu-hello`
  3. `aws ec2 create-security-group`: name `tepu-stage-6`. Save the ID in `$sg` and allow TCP 8080
  4. `aws ec2 describe-subnets`: save the ID of one subnet of the default VPC in `$subnet`
- Then run revision 1:

```shell
$net = "awsvpcConfiguration={subnets=[$subnet],securityGroups=[$sg],assignPublicIp=ENABLED}"
$task = aws ecs run-task --cluster tepu --task-definition tepu-hello:1 --launch-type FARGATE --network-configuration $net --query "tasks[0].taskArn" --output text
aws ecs wait tasks-running --cluster tepu --tasks $task
aws ecs describe-tasks --cluster tepu --tasks $task
docker ps
curl.exe -i "$app/"
```

| Item                                                  | Value |
| ----------------------------------------------------- | ----- |
| Task ID                                               | `a642ae91589e4037b52ee53c93e745a8` |
| Image digest. Is it the same as in ECR?               | `sha256:fde6e63fe488a0d499cc109829e519e4a4224bac5cae72a194a64ce83b28d6ba`, the same as `v1` in ECR |
| Private IP of the task network interface              | `172.31.32.10`, in `subnet-default-us-east-1-c` (172.31.32.0/20) |
| Container name                                        | `floci-aws-ecs-a642ae91589e4037b52ee53c93e745a8-hello` |
| Container networks and IPs (`docker inspect`)         | `bridge` (172.17.0.3) and `local_default` (172.21.0.4) |
| Host port                                             | 8080 |

- Question: is the private IP reported by ECS the IP of the container?
- Commands used:

```shell
aws ecs create-cluster --cluster-name tepu
aws logs create-log-group --log-group-name /ecs/tepu-hello
$sg = aws ec2 create-security-group --group-name tepu-stage-6 --description "Stage 6 lab" --query GroupId --output text
aws ec2 authorize-security-group-ingress --group-id $sg --protocol tcp --port 8080 --cidr 0.0.0.0/0
$subnet = aws ec2 describe-subnets --query "Subnets[0].SubnetId" --output text
docker inspect (docker ps --filter name=floci-aws-ecs --format '{{.Names}}') --format '{{json .NetworkSettings.Networks}}'
```

- Result: the task reached `RUNNING` and `/` returned 200 and `Hello from Tepu v1`. The first `run-task` failed with `Network Configuration must be provided`, because `$net` was created before `$subnet` had a value and contained `subnets=[]`. The private IP reported by ECS is not the IP of the container: the container is only in the `bridge` and `local_default` Docker networks, and Windows reaches it through the published port 8080

### 6. Inspect the logs and stop the task

```shell
aws logs tail /ecs/tepu-hello
aws ecs stop-task --cluster tepu --task $task
aws ecs wait tasks-stopped --cluster tepu --tasks $task
aws ecs describe-tasks --cluster tepu --tasks $task --query "tasks[0].[lastStatus,stopCode,stoppedReason,containers[0].exitCode]"
aws logs tail /ecs/tepu-hello
docker ps
```

- Compare `aws logs tail` with `docker logs` while the task is running
- Question: the container no longer exists. Where are its logs, and how is that different from stage 5?
- Question: did anything start the task again?
- Result: `stop-task` sent `SIGTERM`, and the task ended as `STOPPED`, with the reason `Stopped by user` and exit code 0. The container was removed, but CloudWatch Logs still had the startup, the request, `shutting down` and `stopped`, in the stream `ecs/hello/<task ID>`. In stage 5, the log was a file inside the instance and would be lost with it. Nothing started the task again, because `run-task` runs it only once. Later, with the service running, `docker logs` and CloudWatch Logs showed the same application lines: Docker captures the output of PID 1, and Floci sends it to CloudWatch

### 7. Create a service and break it

- Write `aws ecs create-service` yourself: name `hello`, revision 1, desired count 1, Fargate, and the same `$net`
- When the endpoint responds, kill the container and watch what happens for about 30 seconds

```shell
docker kill (docker ps --filter name=floci-aws-ecs --format '{{.Names}}')
curl.exe -i "$app/health"
docker ps
aws ecs list-tasks --cluster tepu
aws ecs list-tasks --cluster tepu --desired-status STOPPED
```

- Question: stage 5 asked who should notice that the application stopped and who should restart it. What is the answer now?
- Question: is the new container the same task?
- Commands used:

```shell
aws ecs create-service --cluster tepu --service-name hello --task-definition tepu-hello:1 --desired-count 1 --launch-type FARGATE --network-configuration $net --query "service.[serviceName,status,desiredCount]"
```

- Result: after `docker kill`, the next request to `/health` already returned 200, so the interruption was not observed. The service noticed that no task was running and started another one to keep the desired count of 1. It is a new task, not the same one: `150fe15867be4cd48d75c70e02eab4e9` became `STOPPED`, and `7cd9946bc13b44188caaf0e0d6d67d4d` replaced it. In stage 5, nothing restarted the application

### 8. Update to v2

- First, try the normal update. Write `aws ecs update-service` with revision 2, wait about 30 seconds, and check the endpoint and the service:

```shell
curl.exe -i "$app/"
aws ecs describe-services --cluster tepu --services hello --query "services[0].[runningCount,desiredCount,deployments[0].rolloutState]"
```

- Question: which version responds? Remember that ECS starts the new task before stopping the old one, and look at the setup notes about port 8080
- Then set the desired count to 0, wait for the container to disappear, and set it back to 1 with revision 2
- Question: what did this cost compared with the normal update? Why would AWS not have this problem?
- Question: how would you go back to v1?
- Commands used:

```shell
# Normal update: blocked by the port conflict
aws ecs update-service --cluster tepu --service hello --task-definition tepu-hello:2 --query "service.[taskDefinition,desiredCount]"

# Workaround: release the port first
aws ecs update-service --cluster tepu --service hello --desired-count 0 --query "service.[taskDefinition,desiredCount]"
aws ecs update-service --cluster tepu --service hello --task-definition tepu-hello:2 --desired-count 1 --query "service.[taskDefinition,desiredCount]"
```

- Result: with the normal update, `v1` was still responding after about a minute and the deployment stayed `IN_PROGRESS`. With the workaround, `/` returned `Hello from Tepu v2` and the deployment became `COMPLETED`. The cost was downtime: the endpoint failed with `(7) Failed to connect` between the two commands. On AWS, each task has its own network interface, so both versions can run at the same time. To go back to `v1`, the same steps would be used with `tepu-hello:1`. This was not tested

## Comparison with stages 4 and 5

| Aspect | Static site on S3 | Go application on EC2 | Go application on ECS |
| ------ | ----------------- | --------------------- | --------------------- |
| Setup steps | Create the bucket, upload the files, enable website hosting | Key pair, security group, instance, then copy the binary and start it through SSH | Build the image, create the repository and push, register the task definition, then create the cluster, log group, security group and service |
| Dependencies | The bucket | AMI, key pair, security group and network | Image in ECR, task definition, cluster, subnet, security group and log group. On AWS, also an execution role |
| Runtime preparation | None, only files | Me: built for Linux and copied the binary to the instance | The image already contains everything the application needs |
| Startup and restart | None, there is no process | Me, through SSH. Nothing restarted it | The service starts the task and replaces it when it stops. A task alone is not restarted |
| Logs | No application logs | A file inside the instance, lost with it | CloudWatch Logs, available after the container is removed |
| Update | Upload the new file, visible on the next request | Build, copy and restart. Not done in this lab | Push a new image, register a revision and update the service. Going back means using the previous revision. Locally, the port conflict required downtime |
| Cleanup | Website configuration, objects, bucket | Instance, security group, key pair | Service, cluster, task definitions, log group, security group, repository, local images and the registry container |

## Commands that change state

| Changes state | Read-only |
| ------------- | --------- |
| `docker build`, `docker run`, `docker stop`, `docker kill`, `docker rm`, `docker tag`, `docker push`, `docker rmi`, `docker login`, `docker logout`, `create-repository`, `delete-repository`, `register-task-definition`, `deregister-task-definition`, `delete-task-definitions`, `create-cluster`, `delete-cluster`, `create-log-group`, `delete-log-group`, `create-security-group`, `authorize-security-group-ingress`, `delete-security-group`, `run-task`, `stop-task`, `create-service`, `update-service`, `delete-service` | `describe-images`, `describe-repositories`, `describe-tasks`, `describe-services`, `describe-subnets`, `list-tasks`, `list-clusters`, `list-task-definitions`, `aws logs tail`, `wait`, `docker ps`, `docker images`, `docker logs`, `docker inspect`, `curl.exe -i` (GET), `register-task-definition` with `--generate-cli-skeleton` |

## Floci and AWS differences

- To verify, from the Floci documentation:
  - The registry accepts any login. AWS ECR requires valid credentials and uses HTTPS
  - Floci creates the log group when it does not exist. AWS does not, unless the task asks for it and has permission
  - Security group rules are not enforced by default
- On AWS, Fargate needs a real execution role to pull the image from ECR and write the logs
- On AWS, each task has its own network interface and IP, so two tasks can both use port 8080
- Observed: the private IP of the task exists only in the API. The container was in the `bridge` and `local_default` Docker networks. In stage 5, the EC2 instance was in a Docker network of the VPC, with its private IP
- Observed: the task ran with an execution role that does not exist
- Verify in Stage 9: the application should answer on port 8080 of the task's own IP, and a normal service update should finish without downtime

## Problems and notes

- Updating the service to a new revision never finished. ECS starts the new task before stopping the old one, but both need port 8080 on the host, because of `FLOCI_SERVICES_ECS_PUBLISH_AWSVPC_PORTS_TO_HOST`. The new task failed about every 5 seconds, and the old one was never stopped:
  - Where to see it: `docker compose -f .\local\docker-compose.yaml logs floci` showed `Bind for 0.0.0.0:8080 failed: port is already allocated`. `describe-services` showed only `IN_PROGRESS`
  - Workaround: set the desired count to 0, wait for the container to disappear, then set it to 1 with the new revision. This causes downtime
  - For the same reason, a service with this port cannot run more than one task locally

## Cleanup

- Question: what happens if you try to delete the cluster first? Or the repository while it has images?
- Delete in dependency order. Write the commands yourself:
  1. `aws ecs update-service` with desired count 0, then `aws ecs delete-service`
  2. `aws ecs delete-cluster`, when no task container is running
  3. `aws ecs deregister-task-definition` for each revision, then `aws ecs delete-task-definitions`
  4. `aws logs delete-log-group` for `/ecs/tepu-hello`, and for `/aws/ecr/registry`, which Floci creates for its registry
  5. `aws ec2 delete-security-group`
  6. `aws ecr delete-repository`. Which option does it need?
- Commands used:

```shell
aws ecs update-service --cluster tepu --service hello --desired-count 0
aws ecs delete-service --cluster tepu --service hello
aws ecs delete-cluster --cluster tepu
aws ecs deregister-task-definition --task-definition tepu-hello:1
aws ecs deregister-task-definition --task-definition tepu-hello:2
aws ecs delete-task-definitions --task-definitions tepu-hello:1 tepu-hello:2
aws logs delete-log-group --log-group-name /ecs/tepu-hello
aws ec2 delete-security-group --group-id $sg
aws ecr delete-repository --repository-name tepu-hello --force

# After removing the registry container, and before stopping Floci
aws logs delete-log-group --log-group-name /aws/ecr/registry
```

- Then remove the local credentials and images, and verify

```shell
docker logout $registry
docker rmi "${name}:v1" "${name}:v2"
docker images

curl.exe -i "$app/health"
aws ecs list-clusters
aws ecs list-task-definitions
aws ecr describe-repositories
aws logs describe-log-groups
aws ec2 describe-security-groups --query "SecurityGroups[].GroupName"
docker ps
```

- If `docker images` still shows the ECR tags, which ECS pulled, remove them with `docker rmi` too
- The `floci-aws-ecr-registry` container keeps running after Floci stops, by design. It also prevents Compose from removing the network. Remove it and its volume only if no repository is left, because the volume holds the images of all repositories

```shell
docker rm -f floci-aws-ecr-registry
docker volume rm floci-aws-ecr-registry-data
docker compose -f .\local\docker-compose.yaml down
docker ps -a --filter name=floci
```

- Result: deleting the cluster first failed with `ClusterContainsServicesException`, and deleting the repository without `--force` failed with `RepositoryNotEmptyException`. In the right order, everything was removed. The endpoint failed with `(7) Failed to connect`, there were no clusters, task definitions, repositories or log groups, and only the `default` security group remained. No Floci container was left. The `registry:2` image, which Floci downloaded, was kept

## Completion checklist

- [x] The containerized endpoint responded locally and through ECS
- [x] The images were visible in ECR
- [x] I can inspect the real state and logs of a task
- [x] I can explain what a service does that a task alone does not
- [x] I compared this deployment with stages 4 and 5
- [x] The service, cluster, task definitions, repository, images and Floci containers are gone

## Tips

- If you open a new terminal, run `. .\env.ps1` and set the variables again
- If a task does not start, check `docker compose -f .\local\docker-compose.yaml logs floci`, and check that nothing else uses port 8080
- Floci's documentation for this version: [ECR](https://github.com/floci-io/floci/blob/2.3.0/docs/services/ecr.md) and [ECS](https://github.com/floci-io/floci/blob/2.3.0/docs/services/ecs.md) at tag 2.3.0
