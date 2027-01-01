# Stage 5: A Go HTTP application on emulated EC2

> Guide for a lab that has not been run yet. Fill in every `TODO`, and correct anything that behaves differently from what is described here.

## Environment

- Date: TODO
- OS: Windows 11
- Floci version: TODO (`curl.exe -s http://localhost:4566/_floci/health` shows `version`)
- AWS CLI version: TODO
- Docker version: TODO
- Go version: TODO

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
- Result: TODO

### 2. Build for the instance

- Question: why does the binary that ran on Windows not run on the instance?

```shell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go -C apps/hello build -o $bin .
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

- The last line matters: these variables stay in the session and would affect later builds
- Result: TODO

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
- Commands used: TODO
- Result: TODO

### 4. Launch and locate the instance

- Write `run-instances` with `$ami`, type `t3.micro`, the key pair and the security group. Save the instance ID in `$id`
- Use `aws ec2 wait instance-running`, then `describe-instances`
- Compare `docker ps` with the output from the setup, and record:

| Item                                                      | Value |
| --------------------------------------------------------- | ----- |
| Instance ID                                               | TODO  |
| Instance container name and image                         | TODO  |
| Host port for SSH (expected 2200-2299)                    | TODO  |
| Host port for 8080 (expected 30000-30999)                 | TODO  |
| Container that forwards port 8080 (expected `alpine/socat`) | TODO  |
| Docker network of the instance (`docker inspect`)         | TODO  |

- Floci's own log also reports the published port: `docker compose -f .\local\docker-compose.yaml logs floci`
- Question: how does the AMI ID relate to the container image?
- Result: TODO

### 5. Request the endpoint before starting the application

```shell
$sshPort = 0 # TODO
$appPort = 0 # TODO
$app = "http://localhost:$appPort"

curl.exe -i "$app/health"
```

- Question: the instance is `running` and the port is open. Is that enough to have an application?
- Result: TODO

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
- Result: TODO

### 7. Inspect the logs

- Read `/root/hello.log` through SSH, then run `docker logs` on the instance container
- Question: why are the application logs in one place and not in the other? What would happen to them if the instance were terminated?
- Result: TODO

### 8. Stop the application, not the instance

```shell
ssh -i $key -p $sshPort @opts root@localhost 'kill -TERM $(cat /root/hello.pid)'
curl.exe -i "$app/health"
```

- Check the instance state with `describe-instances`, and look for the shutdown message in the log
- Question: who should notice that the application stopped, and who should restart it?
- Result: TODO

### 9. Optional: start the application without SSH

- Upload the binary to S3 and launch a second instance with a `--user-data` script that downloads and starts it
- Save the script with LF line endings. CRLF breaks the `#!/bin/bash` line
- The script output should be in `/var/log/cloud-init-output.log` inside the instance
- Question: what did this remove from the manual process, and what is still missing?
- Result: TODO

## Responsibilities compared with Stage 4

| Responsibility       | Static site on S3 | Go application on EC2 |
| -------------------- | ----------------- | --------------------- |
| Runtime preparation  | TODO              | TODO                  |
| Startup and restart  | TODO              | TODO                  |
| Network reachability | TODO              | TODO                  |
| Logs                 | TODO              | TODO                  |
| Update               | TODO              | TODO                  |
| Shutdown             | TODO              | TODO                  |

## How a Docker-backed instance differs from an AWS VM

- Compare the kernel (`uname -r` in the instance and in another container), the init process (PID 1), isolation, boot and storage
- TODO

## Networking mode and limitations

- Mode used: TODO
- To verify, from the Floci documentation:
  - Port 8080 is not available as `localhost:8080`. Floci publishes the TCP ports allowed by the security group on other host ports
  - Security group rules are not enforced by default
  - After stopping and starting an instance, the application port is not published again
- Observed limitations: TODO

## Commands that change state

| Changes state | Read-only |
| ------------- | --------- |
| TODO          | TODO      |

## Floci and AWS differences

- TODO
- Verify in Stage 9: TODO

## Problems and notes

- TODO

## Cleanup

- Delete in dependency order: instance, security group, key pair. Write the commands yourself:
  1. `terminate-instances`, then `aws ec2 wait instance-terminated`. Include the second instance if you did the optional exercise
  2. `delete-security-group`
  3. `delete-key-pair`
  4. The S3 object and bucket, if you did the optional exercise
- Question: what happens if you try to delete the security group first?
- Commands used: TODO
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
- Result: TODO

- Stop Floci when finished. Do this last, because Floci is what removes the instance containers

```shell
docker compose -f .\local\docker-compose.yaml down
```

## Completion checklist

- [ ] The endpoint responded locally
- [ ] I can locate the instance, its container and its logs
- [ ] I can explain how a Docker-backed instance differs from an AWS VM
- [ ] The networking mode and its limitations are recorded
- [ ] The endpoint, the instance container and the lab resources are gone

## Tips

- If you open a new terminal, run `. .\env.ps1` and set the variables again
- Floci's documentation for this version: [EC2 at tag 2.3.0](https://github.com/floci-io/floci/blob/2.3.0/docs/services/ec2.md)
