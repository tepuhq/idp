# Stage 5: A Go HTTP application on emulated EC2

## Environment

- Date: 01/01/2027
- OS: Windows 11
- Floci version: v2.3.0 (`curl.exe -s http://localhost:4566/_floci/health` shows `version`)
- AWS CLI version: v2.38.4
- Docker version: v29.10.2
- Go version: v1.26.4

## Setup

- Floci runs each EC2 instance as a Docker container, so it needs the Docker socket. `local/docker-compose.yaml` mounts it and publishes port 9169 for the instance metadata service
- The socket gives Floci full control of the local Docker. This is acceptable only for a local lab
- Run everything from the repository root, in the same PowerShell session. Recreate Floci to apply the compose changes

```shell
docker compose -f .\local\docker-compose.yaml up -d
. .\env.ps1
curl.exe -s http://localhost:4566/_floci/health
docker ps
aws ec2 describe-instances
```

- `describe-instances` should show no reservations. Keep the `docker ps` output to compare after launching the instance

```shell
$ami = "ami-0abcdef1234567891"   # Amazon Linux 2023, x86_64
$key = "$HOME\.ssh\tepu-stage-5" # outside the repository
$bin = "$env:TEMP\tepu-hello"
```

## Exercises

### 1. Write the application

- Create a small Go module in `apps/hello`. Stage 6 reuses it in a container
- Requirements:
  - Listen on `0.0.0.0:8080`. Floci forwards traffic from outside the instance, so `127.0.0.1` would not be reachable
  - `GET /` returns a short text with a version, and `GET /health` returns 200
  - Log startup and each request to stdout
  - On `SIGTERM`, log the shutdown and finish in-flight requests before exiting
- Run it on Windows first and test both routes with `curl.exe`
- Result: tested in a temporary Amazon Linux 2023 container. `/` returned 200 and `Hello from Tepu v1`, `/health` returned 200 and `ok`. `SIGTERM` logged `shutting down` and `stopped`, with exit code 0

### 2. Build for the instance

- Question: why does the binary that ran on Windows not run on the instance?

```shell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go -C apps/hello build -o $bin .
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

- The last line matters: these variables stay in the session and would affect later builds
- Result: a Linux binary of about 8 MB (8222 KB)

### 3. Create the key pair and the security group

- Create the key locally and import only the public part. Saving the output of `create-key-pair` with `>` in PowerShell 5.1 can change the encoding and break the key

```shell
ssh-keygen -t rsa -b 4096 -f $key -N '""'
```

- Write these commands yourself, using `aws ec2 <command> help`:
  1. `import-key-pair`: name `tepu-stage-5`, public key from `fileb://$key.pub`
  2. `create-security-group`: name `tepu-stage-5`. Save the returned ID in `$sg`
  3. `authorize-security-group-ingress`: TCP 8080 from `0.0.0.0/0`, and TCP 22 as AWS would require
  4. `describe-security-groups`: check both rules
- Question: which of these would be too permissive on AWS?
- Commands used:

```shell
aws ec2 import-key-pair --key-name tepu-stage-5 --public-key-material "fileb://$key.pub"
$sg = aws ec2 create-security-group --group-name tepu-stage-5 --description "Stage 5 lab" --query GroupId --output text
aws ec2 authorize-security-group-ingress --group-id $sg --protocol tcp --port 8080 --cidr 0.0.0.0/0
aws ec2 authorize-security-group-ingress --group-id $sg --protocol tcp --port 22 --cidr 0.0.0.0/0
aws ec2 describe-security-groups --group-ids $sg
```

- Result: the key was imported and the security group was created in the default VPC, with both ingress rules and an egress rule that allows everything

### 4. Launch and locate the instance

- Write `run-instances` with `$ami`, type `t3.micro`, the key pair and the security group. Save the instance ID in `$id`
- Use `aws ec2 wait instance-running`, then `describe-instances`
- Compare `docker ps` with the output from the setup, and record:

| Item                                                      | Value |
| --------------------------------------------------------- | ----- |
| Instance ID                                               | `i-ca510c7d5fdc54eda` |
| Instance container name and image                         | `floci-aws-ec2-i-ca510c7d5fdc54eda`, `public.ecr.aws/amazonlinux/amazonlinux:2023` |
| Host port for SSH (expected 2200-2299)                    | 2200 |
| Host port for 8080 (expected 30000-30999)                 | 30000 |
| Container that forwards port 8080 (expected `alpine/socat`) | `floci-aws-ec2-fwd-i-ca510c7d5fdc54eda-8080`, to `172.31.32.10:8080` |
| Docker network of the instance (`docker inspect`)         | `floci-aws-vpc-4566-us-east-1-vpc-default-us-east-1` (172.31.32.10), plus `bridge` and `local_default` |

- Floci's own log also reports the published port: `docker compose -f .\local\docker-compose.yaml logs floci`
- Question: how does the AMI ID relate to the container image?
- Command used:

```shell
$id = aws ec2 run-instances --image-id $ami --instance-type t3.micro --key-name tepu-stage-5 --security-group-ids $sg --query "Instances[0].InstanceId" --output text
```

- Result: the instance reached `running`. Floci maps the AMI ID to a container image, so the AMI is not a real disk image here

### 5. Request the endpoint before starting the application

```shell
$sshPort = 2200
$appPort = 30000
$app = "http://localhost:$appPort"

curl.exe -i "$app/health"
```

- Question: the instance is `running` and the port is open. Is that enough to have an application?
- Result: not recorded on port 30000 before the first start. The first attempt used port 8080 and failed with `(7) Failed to connect`, because nothing listens on that Windows port. Exercise 8 shows the same situation on the right port: instance running, no application

### 6. Copy and start the application

- `UserKnownHostsFile=NUL` avoids host key conflicts when a new instance reuses the same local port. Use it only for this lab

```shell
$opts = "-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=NUL"

scp -i $key -P $sshPort @opts $bin root@localhost:/root/hello
ssh -i $key -p $sshPort @opts root@localhost 'chmod +x /root/hello; nohup /root/hello > /root/hello.log 2>&1 < /dev/null & echo $! > /root/hello.pid'
curl.exe -i "$app/"
curl.exe -i "$app/health"
```

- If `scp` fails because the image has no SFTP server, try `scp -O`
- If the endpoint does not respond, separate the application from the network. Open a tunnel in another terminal with `ssh -L 8080:localhost:8080` and request `http://localhost:8080/health`. If that works, the problem is the published port
- Result: the binary was copied with `scp`, without `-O`. `/` returned 200 and `Hello from Tepu v1`, and `/health` returned 200 and `ok`

### 7. Inspect the logs

- Read `/root/hello.log` through SSH, then run `docker logs` on the instance container
- Question: why are the application logs in one place and not in the other? What would happen to them if the instance were terminated?
- Result: `hello.log` had the startup, both requests and the shutdown. `docker logs` was empty. Docker captures only the output of the main process (PID 1), which here is `tail -f /dev/null`. The application was started through SSH with its output redirected to a file, so Docker never saw it. The file would be lost with the instance

### 8. Stop the application, not the instance

```shell
ssh -i $key -p $sshPort @opts root@localhost 'kill -TERM $(cat /root/hello.pid)'
curl.exe -i "$app/health"
```

- Check the instance state with `describe-instances`, and look for the shutdown message in the log
- Question: who should notice that the application stopped, and who should restart it?
- Result: the log showed `shutting down` and `stopped`, and the endpoint failed with `(52) Empty reply from server`: the forwarding container accepted the connection, but no application was behind it. The instance stayed `running`, and nothing restarted the application

### 9. Optional: start the application without SSH

- Upload the binary to S3 and launch a second instance with a `--user-data` script that downloads and starts it
- Save the script with LF line endings. CRLF breaks the `#!/bin/bash` line
- The script output should be in `/var/log/cloud-init-output.log` inside the instance
- Question: what did this remove from the manual process, and what is still missing?
- Result: not done

## Responsibilities compared with Stage 4

| Responsibility       | Static site on S3 | Go application on EC2 |
| -------------------- | ----------------- | --------------------- |
| Runtime preparation | None, only files | Me: built for Linux and copied the binary |
| Startup and restart | None, there is no process | Me, through SSH. A service such as systemd could do it |
| Network reachability | S3 serves the files. On AWS, public access must also be allowed | Me: open the ports in the security group and listen on `0.0.0.0` |
| Logs | No application logs. On AWS, S3 can record access logs | Me: the application writes them, and I choose where they are stored |
| Update | Upload the new file | Build, copy and restart. Not done in this lab. A pipeline such as GitHub Actions could automate it |
| Shutdown | Nothing to stop. The site is available until the files or the configuration are deleted | Me or a service: stop the process, then terminate the instance |

## How a Docker-backed instance differs from an AWS VM

- Compare the kernel (`uname -r` in the instance and in another container), the init process (PID 1), isolation, boot and storage
- Kernel: `uname -r` returned `6.18.33.1-microsoft-standard-WSL2` in the instance and in an unrelated container. Both share the Docker host kernel. An AWS VM boots its own
- PID 1: `tail -f /dev/null`, which only keeps the container alive. A VM would run an init system such as systemd, which can start and restart services
- Isolation: the container ran in privileged mode, so its isolation from the Docker host is weak. An AWS VM is isolated by a hypervisor

## Networking mode and limitations

- Mode used: a Docker bridge network created by Floci for the default VPC (172.31.0.0/16), with SSH published by the instance container and port 8080 by a separate `socat` container
- To verify, from the Floci documentation:
  - Port 8080 is not available as `localhost:8080`. Floci publishes the TCP ports allowed by the security group on other host ports
  - Security group rules are not enforced by default
  - After stopping and starting an instance, the application port is not published again
- Observed limitations: with Docker Desktop, the instance IP is not reachable from Windows, so only the published ports work

## Commands that change state

| Changes state | Read-only |
| ------------- | --------- |
| `import-key-pair`, `create-security-group`, `authorize-security-group-ingress`, `run-instances`, `terminate-instances`, `delete-security-group`, `delete-key-pair`, and `scp`, `ssh` when they copy, start or stop the application | `describe-instances`, `describe-security-groups`, `describe-key-pairs`, `wait`, `docker ps`, `docker logs`, `docker inspect`, `curl.exe -i` (GET) |

## Floci and AWS differences

- On AWS, the instance is a VM with its own kernel, isolated from other instances. On Floci, it is a container that shares the Docker host kernel
- Port 22 open to `0.0.0.0/0` is the dangerous rule on AWS: it exposes administrative access to every IP address. It should be limited to known addresses. Port 8080 is the application, which is meant to be reached by its users
- This lab connected as `root`. Amazon Linux on AWS uses `ec2-user` by default
- Verify in Stage 9: the application should answer on port 8080 of the instance's public IP, without a different host port, and the security group should block ports that have no rule

## Problems and notes

- Using ports 22 and 8080 from Windows failed with connection refused. In `0.0.0.0:2200->22/tcp`, the left side is the host port, and it is the one to use
- Windows PowerShell 5.1 removes double quotes inside arguments of native commands, which broke a `tr "\0" " "` sent through `ssh`

## Cleanup

- Delete in dependency order: instance, security group, key pair. Write the commands yourself:
  1. `terminate-instances`, then `aws ec2 wait instance-terminated`. Include the second instance if you did the optional exercise
  2. `delete-security-group`
  3. `delete-key-pair`
  4. The S3 object and bucket, if you did the optional exercise
- Question: what happens if you try to delete the security group first?
- Commands used:

```shell
aws ec2 terminate-instances --instance-ids $id
aws ec2 wait instance-terminated --instance-ids $id
aws ec2 delete-security-group --group-id $sg
aws ec2 delete-key-pair --key-name tepu-stage-5
```

- Then remove the local files and verify

```shell
Remove-Item $key, "$key.pub", $bin
curl.exe -i "$app/health"
docker ps
aws ec2 describe-security-groups
aws ec2 describe-key-pairs
```

- The endpoint should fail, and the instance and forwarding containers should be gone. The terminated instance may still appear in `describe-instances` for about an hour
- The default security group is expected to remain
- Result: the endpoint failed with `(7) Failed to connect`, and the instance and forwarding containers were gone. Only the `default` security group remained, and there were no key pairs. A `floci-aws-ec2-volume-helper` container, created by Floci during the cleanup, was still running

- Stop Floci when finished. Do this last, because Floci is what removes the instance containers

```shell
docker compose -f .\local\docker-compose.yaml down
```

## Completion checklist

- [x] The endpoint responded locally
- [x] I can locate the instance, its container and its logs
- [x] I can explain how a Docker-backed instance differs from an AWS VM
- [x] The networking mode and its limitations are recorded
- [x] The endpoint, the instance container and the lab resources are gone

## Tips

- If you open a new terminal, run `. .\env.ps1` and set the variables again
- Floci's documentation for this version: [EC2 at tag 2.3.0](https://github.com/floci-io/floci/blob/2.3.0/docs/services/ec2.md)
