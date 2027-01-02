# Tepu IDP

Internal Developer Platform, and a learning project: every automated operation was first done by hand in a lab.

| Path | Content |
| ---- | ------- |
| `backend/` | Go API. Read [backend/AGENTS.md](backend/AGENTS.md) before changing it |
| `frontend/` | Next.js interface. Read [frontend/AGENTS.md](frontend/AGENTS.md) before changing it |
| `infra/` | Terraform of the labs |
| `local/` | Docker Compose of Floci, the local AWS emulator |
| `docs/` | [Overview](docs/overview.md), [roadmap](docs/learning-roadmap.md), labs, and the [contract of the API](docs/specs/static-site.md) |
| `specs/` | Spec Kit documents of each feature |
| `.specify/memory/constitution.md` | The principles every change must follow |

## Rules

- Read the [constitution](.specify/memory/constitution.md) first. Its principles win over this file
- Work only against Floci. Never set `TEPU_TARGET=aws` unless the maintainer asks for it
- Load the local variables in the same command that uses them: `. .\env.ps1` in PowerShell. Without them, `aws` and `terraform` can reach real AWS
- Delete only the resources you created. The data of Floci is in a Docker volume, so never run `docker compose down -v`
- `.specify/scripts/`, `.specify/templates/` and `.claude/skills/speckit-*` come from Spec Kit. Do not edit them
- Do not answer the `Answer:` questions of the labs, unless the maintainer asks for it. They are learning exercises
- A new dependency, service, worker or queue needs a reason recorded in the plan of the feature

## Run locally

From the root, one PowerShell terminal for each process:

```shell
docker compose -f .\local\docker-compose.yaml up -d
. .\env.ps1; go -C backend run ./cmd/tepu
. .\env.ps1; npm --prefix frontend run dev
```

Floci uses port 4566, the backend 8081 and the frontend 3000. Both servers listen only on `127.0.0.1`, because there is no authentication.

## Conventions

- Code, documents and commits are in simple English, with short sentences
- Commits follow Conventional Commits, such as `feat:`, `docs:` and `chore:`
- Work in a branch, never directly in `main`. Commit and push only when the maintainer asks
- If a requirement changes, change the spec before the code
