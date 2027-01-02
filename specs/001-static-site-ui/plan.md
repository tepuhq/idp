# Implementation Plan: Static Site Self-Service Interface

**Branch**: `jpgomesr/stage-8` | **Date**: 2027-01-02 | **Spec**: [spec.md](./spec.md)

## Summary

A web interface to create, inspect, delete and resume a static site. The browser talks to a Next.js server, which calls the existing Go API. The backend does not change. Decisions and their reasons are in [research.md](./research.md).

## Technical Context

**Language/Version**: TypeScript 5, Node.js 24 (Next.js needs 20.9, and the tests need 22.18 or later)

**Primary Dependencies**: Next.js 16.5 (App Router), React 19, Tailwind CSS 4, shadcn/ui with Base UI

**Storage**: N/A. The state of a site is always read from the Go API

**Testing**: Test runner of Node.js with a fake HTTP server. The complete journey by hand, against Floci

**Target Platform**: Local machine, only on `127.0.0.1`

**Project Type**: Web application: new `frontend/`, existing `backend/`

**Performance Goals**: None. The only limit is the 30 seconds of FR-026

**Constraints**: The browser never calls Go. The build passes without `TEPU_API_URL`. No change in `backend/`

**Scale/Scope**: One developer, two screens, three actions

## Constitution Check

*Evaluated before the research and again after the design. Result: no violations.*

| Principle | Evaluation |
| --------- | ---------- |
| I. Local by Default | Pass. Both servers listen on `127.0.0.1`. The target is still decided by the Go backend |
| II. Manual Before Automated | Pass. No new AWS service |
| III. Clear Module Boundaries | Pass. `backend/` does not change. In the frontend, only `tepu.ts` knows the Go API |
| IV. One Source of Truth | Pass. The state is read on every request and never cached |
| V. Terraform Owns the Infrastructure | Pass. The interface creates no infrastructure. It uses the existing SDK workflow, valid until stage 8.5 |
| VI. Failures Are Resumable | Pass. Resuming uses the same `POST`, and nothing is undone after a failure or a time limit |
| VII. Useful Errors | Pass. Each error kind has a message and a next action. The original error goes only to the server log. Only the code `not_found` means that a site does not exist |
| VIII. Tests at the Right Level | Pass. The API module is tested with a fake, without Docker. There is no new AWS adapter. The journey is checked against Floci |
| IX. Go Owns the Rules | Pass. Validation stays in Go. Reading before creating is a choice of the screen, not a rule of the workflow: the API still resumes as before |
| X. Simplicity First | Pass. The new dependencies have their need recorded below |

### New dependencies

| Dependency | Need |
| ---------- | ---- |
| Next.js, React | The frontend framework of the project. Its server keeps the Go API away from the browser |
| Tailwind CSS | Required by shadcn/ui |
| shadcn/ui (`shadcn`, `@base-ui/react`, `class-variance-authority`, `cn`, `lucide-react`, `tw-animate-css`) | The default components of the Tepu frontend, a decision recorded in the [roadmap](../../docs/learning-roadmap.md). They give the confirmation dialog the keyboard and screen reader behavior that FR-024 needs |

## Project Structure

### Documentation (this feature)

```text
specs/001-static-site-ui/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── api-module.md    # Results of tepu.ts
│   └── screens.md       # What each screen shows for each result
└── tasks.md             # Created by /speckit-tasks
```

### Source Code (repository root)

```text
frontend/
├── src/
│   ├── app/
│   │   ├── layout.tsx
│   │   ├── page.tsx                  # Template and create form
│   │   ├── actions.ts                # Create, resume and delete
│   │   └── sites/[name]/page.tsx     # Reads the site inside <Suspense>
│   ├── components/
│   │   ├── ui/                       # shadcn/ui, kept as generated
│   │   ├── create-site-form.tsx
│   │   ├── site-view.tsx             # Status, steps, link and actions
│   │   ├── delete-site.tsx
│   │   ├── resume-site-form.tsx
│   │   └── error-message.tsx         # Text and next action of each error kind
│   └── lib/
│       ├── tepu.ts                   # The only module that calls Go
│       ├── tepu.test.ts
│       ├── tepu-types.ts             # Types, also used by browser components
│       └── utils.ts                  # Created by shadcn/ui
├── test/setup.mjs                    # Makes `server-only` resolve in the tests
└── package.json
.github/workflows/frontend.yaml
```

**Structure Decision**: `frontend/` beside `backend/`, each with its own workflow in GitHub Actions. The lab suggests `create-site-form.tsx` in `src/app/`. It goes to `src/components/` with the other components.

## Order of the work

| Phase | Stories | Who |
| ----- | ------- | --- |
| 1. Create the project | | Maintainer, exercise 5 of the lab |
| 2. API module and its tests | All | Maintainer |
| 3. Create form | US1 | Maintainer |
| 4. Page of the site | US2 | Agent |
| 5. Deletion | US3 | Agent |
| 6. Resume | US4 | Agent |
| 7. GitHub Actions and the complete journey | All | Agent writes the workflow, maintainer checks the journey |

`error-message.tsx` is created in phase 3 and reused by the next ones. Until phase 4, a successful creation leads to a page that does not exist yet, so its result is checked through the Go API.

## Accepted risks

- The site can change between the read and the `POST` of a creation. In that interval, the API could resume an incomplete site.
- Giving up after 30 seconds closes the connection, and Go stops in the middle of the work. What was done is kept, and the page of the site shows what is missing.

## Complexity Tracking

No violations.
