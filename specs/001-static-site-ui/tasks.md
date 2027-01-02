# Tasks: Static Site Self-Service Interface

**Input**: Design documents from `specs/001-static-site-ui/`

**Prerequisites**: [plan.md](./plan.md), [spec.md](./spec.md), [research.md](./research.md), [data-model.md](./data-model.md), [contracts/](./contracts/), [quickstart.md](./quickstart.md)

**Tests**: Automatic tests only for the API module, as in [api-module.md](./contracts/api-module.md#tests). The screens are checked by hand.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel: different files, and no dependency on an unfinished task
- **[Story]**: The user story of `spec.md` that the task belongs to
- "Contract" means `contracts/api-module.md` or `contracts/screens.md`, in this directory

## Who does each phase

The table is the original plan. On 01/02/2027 the maintainer asked the agent to do every phase, including the maintainer tasks.

| Phase | Stories | Owner |
| ----- | ------- | ----- |
| 1. Create the project | | **Maintainer** |
| 2. API module and its tests | All | **Maintainer** |
| 3. Create form | US1 | **Maintainer** |
| 4. Page of the site | US2 | Agent |
| 5. Deletion | US3 | Agent |
| 6. Resume | US4 | Agent |
| 7. GitHub Actions and the complete journey | All | T031 agent, the others **maintainer** |

**For the agent**: do only the phase that was requested, and never a task of the maintainer, even if `/speckit-implement` runs without arguments. If a previous phase has an open task, stop and say so. Nothing in `backend/` changes.

---

## Phase 1: Setup (Maintainer)

**Purpose**: An empty Next.js project with the default components. The commands are in [exercise 5 of the lab](../../docs/labs/stage-8.md#5-create-the-frontend).

- [X] T001 Create the Next.js 16.5.3 project in `frontend/`, and check that `cacheComponents` is `true` in `frontend/next.config.ts`
- [X] T002 Add shadcn/ui 4.24.2 and the components `button`, `card`, `field`, `input`, `alert`, `alert-dialog`, `badge` and `spinner` in `frontend/src/components/ui/`
- [X] T003 Bind `dev` and `start` to `127.0.0.1` in `frontend/package.json`

**Checkpoint**: `npm --prefix frontend run lint` and `npm --prefix frontend run build` pass, and `http://127.0.0.1:3000` opens.

---

## Phase 2: Foundational, the API module (Maintainer)

**Purpose**: The only module that calls Go, with all its errors. It blocks every story.

- [X] T004 [P] Define `Site`, `Step`, `TepuError` and the result of an operation in `frontend/src/lib/tepu-types.ts`, without `server-only`, because browser components also use them. Follow `data-model.md` for `Site.name`, `Site.status`, `Site.steps`, `Site.url`, `Step.name`, `Step.done`, `TepuError.kind`, `TepuError.message` and `TepuError.step`
- [X] T005 [P] Prepare the tests: a `registerHooks` setup that resolves `server-only` in `frontend/test/setup.mjs`, the script `test` in `frontend/package.json`, and `allowImportingTsExtensions` in `frontend/tsconfig.json` (`research.md`, decision 9)

For each pair below, write the tests first and see them fail. They use a fake HTTP server and a reduced time limit.

- [X] T006 Test `getSite` in `frontend/src/lib/tepu.test.ts`: a ready and an incomplete site; `invalid`, `not-found`, `not-managed`, `state-unknown` (step `inspect`, lost connection and time limit), `unavailable` (refused connection, and no `TEPU_API_URL`) and `unexpected` (`internal_error`, unknown code, 404 in plain text); and a name with special characters that arrives encoded
- [X] T007 Implement `getSite` in `frontend/src/lib/tepu.ts`, with `import "server-only"`, the 30-second limit, the conversion of errors to `TepuError.kind` (`data-model.md`) and the original error in the server log, following the contract
- [X] T008 Test `resumeSite` and `deleteSite` in `frontend/src/lib/tepu.test.ts`: success; `invalid` and `already-ready` in `resumeSite`; `not-found` in `deleteSite`; `not-managed`; `step-failed` with its step; `result-unknown` (step `inspect`, lost connection and time limit); `unavailable`; and `unexpected`
- [X] T009 Implement `resumeSite` and `deleteSite` in `frontend/src/lib/tepu.ts`
- [X] T010 Test `createSite` in `frontend/src/lib/tepu.test.ts`: `POST` only after `not_found`; no `POST` for a ready, incomplete, not managed or unreadable site; an empty name, `.` and `..` each send one `POST`, without `GET`, and return `invalid`; the failures of the `POST`; and one time limit shared by both requests
- [X] T011 Implement `createSite` in `frontend/src/lib/tepu.ts`, using the two requests as in the contract (`research.md`, decision 4)

**Checkpoint**: `npm --prefix frontend test` passes without Docker, the backend or `TEPU_API_URL`. Every row of "Error kinds" in the contract has a test.

---

## Phase 3: User Story 1 - Create a site (Priority: P1) 🎯 MVP (Maintainer)

**Goal**: Create a site with a form, and understand every failure without losing what was typed.

**Independent Test**: Create `demo` in the form and check it with `curl.exe -i http://127.0.0.1:8081/sites/demo`. The page `/sites/demo` does not exist until phase 4, so a 404 after the creation is expected.

- [X] T012 [P] [US1] Create `frontend/src/components/error-message.tsx`: receives a `TepuError` and the name of the site, and shows what happened and the next action for each result of "`/`: create" in `contracts/screens.md`, with `role="alert"`. Only `invalid` shows `TepuError.message` (`data-model.md`). The next phases add their own texts here
- [X] T013 [P] [US1] Add the create action in `frontend/src/app/actions.ts`, with `"use server"`: calls `createSite`, returns the error and the typed values, and calls `redirect` to the encoded address of the site outside `try/catch`
- [X] T014 [US1] Create `frontend/src/components/create-site-form.tsx` with `useActionState`: visible labels, typed values kept after an error, and form disabled with a `role="status"` message while waiting. No `required`, `pattern` or `maxlength` (depends on T012 and T013)
- [X] T015 [US1] Show the template and the form in `frontend/src/app/page.tsx`, with the template fixed in the code as in `data-model.md` (`Template.id`, `Template.name`, `Template.description`), and set the title of the application in `frontend/src/app/layout.tsx`
- [X] T016 [US1] Check scenarios 3, 4, 6 and 11 of `specs/001-static-site-ui/quickstart.md`, and that the network tab of the browser never shows port 8081

**Checkpoint**: The patterns for actions, errors and waiting are defined. Commit, and mark the finished tasks, before the agent starts phase 4.

---

## Phase 4: User Story 2 - Inspect a site (Priority: P2) (Agent)

**Goal**: A page with the current state of a site, at an address that can be saved.

**Independent Test**: With sites created by `curl.exe`, one ready and one made incomplete with AWS CLI, compare `/sites/<name>` with their real state.

- [X] T017 [P] [US2] Add to `frontend/src/components/error-message.tsx` the texts of "`/sites/[name]`: inspect" in `contracts/screens.md`, keeping the create texts
- [X] T018 [P] [US2] Create `frontend/src/components/site-view.tsx`: name, status, steps with readable labels, and the link to the published site. Follow `data-model.md` for `Site.name`, `Site.status`, `Site.steps`, `Site.url`, `Step.name` and `Step.done`. Status and steps use text, not only color or icons
- [X] T019 [US2] Create `frontend/src/app/sites/[name]/page.tsx`: reads `params` and calls `getSite` in a component inside `<Suspense>` with a loading message, without `"use cache"`, and shows the site or the error with its action. Check that a name with special characters is decoded once before `getSite` encodes it (depends on T017 and T018)
- [X] T020 [US2] Check scenarios 1, 2, 5, 8, 9 and 10 of `specs/001-static-site-ui/quickstart.md`, and run lint, tests and build of `frontend/`

**Checkpoint**: US1 and US2 work together: a creation ends in the page of the site.

---

## Phase 5: User Story 3 - Delete a site (Priority: P3) (Agent)

**Goal**: Delete a site after a confirmation, and see that it is gone.

**Independent Test**: With a site created by `curl.exe`, delete it on its page and check with `aws s3 ls` that nothing is left.

- [X] T021 [P] [US3] Add to `frontend/src/components/error-message.tsx` the texts of "`/sites/[name]`: delete" in `contracts/screens.md`
- [X] T022 [P] [US3] Add the delete action in `frontend/src/app/actions.ts`, without `refresh` (`research.md`, decision 7)
- [X] T023 [US3] Create `frontend/src/components/delete-site.tsx`: an `AlertDialog` that names the site, says that the deletion cannot be undone, and offers to cancel or delete, with a `role="status"` message while waiting (depends on T021 and T022)
- [X] T024 [US3] Use it in `frontend/src/components/site-view.tsx` for ready and incomplete sites. `site-view.tsx` keeps the result of the action: deleted and `not-found` replace the whole content, `not-managed` removes the actions, and the other errors keep them
- [X] T025 [US3] Check scenario 13 of `specs/001-static-site-ui/quickstart.md` with one ready and one incomplete site, and the deletion in a second tab of a site that is already deleted. Run lint, tests and build of `frontend/`

**Checkpoint**: Create, inspect and delete work using only the interface (SC-001).

---

## Phase 6: User Story 4 - Resume an incomplete site (Priority: P4) (Agent)

**Goal**: Finish an incomplete site from its page.

**Independent Test**: Remove the website configuration of a ready site with AWS CLI, resume it on its page, and check that it is ready.

- [X] T026 [P] [US4] Add to `frontend/src/components/error-message.tsx` the texts of "`/sites/[name]`: resume" in `contracts/screens.md`
- [X] T027 [P] [US4] Add the resume action in `frontend/src/app/actions.ts`: calls `resumeSite` and returns the error and the typed title. Call `refresh` only after a success, `already-ready` or `step-failed`. See `research.md`, decision 7: after `unavailable` or `result-unknown`, reading again would probably replace the form with an error, and the title would be lost (FR-017)
- [X] T028 [US4] Create `frontend/src/components/resume-site-form.tsx`: asks for the title, explains that it is used only if the page was not published yet, keeps it after an error, and shows a `role="status"` message while waiting (depends on T026 and T027)
- [X] T029 [US4] Use it in `frontend/src/components/site-view.tsx`, only for an incomplete site, beside the deletion and without guessing the cause. While one action runs, both are disabled. `site-view.tsx` keeps the result, so that the message of `already-ready` stays after the form disappears
- [X] T030 [US4] Check scenarios 5 and 7 of `specs/001-static-site-ui/quickstart.md`, a resume without a published page (`aws s3 rm s3://tepu-site-demo/index.html`) with another title, and a resume with the backend stopped, which must keep the title. Run lint, tests and build of `frontend/`

**Checkpoint**: All the stories work.

---

## Phase 7: GitHub Actions and the complete journey

- [X] T031 Agent: create `.github/workflows/frontend.yaml`, based on `.github/workflows/backend.yaml`, with Node.js 24, `npm ci`, lint, tests and build in `frontend/`, and without `TEPU_API_URL`
- [X] T032 Maintainer: run all the scenarios of `specs/001-static-site-ui/quickstart.md`, including 12 and 14 and the message of the unexpected error, and check with `git diff` that no temporary delay is left in `backend/`
- [X] T033 Maintainer: record the results in `docs/labs/stage-8.md` and the status of the stage in `docs/learning-roadmap.md`

**Checkpoint**: The workflow passes on GitHub, and SC-001 to SC-009 were checked. Then run `/speckit-converge`.

---

## Dependencies & Execution Order

```text
Phase 1 -> Phase 2 -> Phase 3 (US1) -> Phase 4 (US2) -> Phase 5 (US3) -> Phase 6 (US4) -> Phase 7
```

- **US1** needs only phase 2. Its result is checked through the Go API until US2 exists.
- **US2** can be tested without US1, but follows its patterns and extends `error-message.tsx`.
- **US3 and US4** need the page of US2. They do not depend on each other, but change the same files (`actions.ts`, `error-message.tsx`, `site-view.tsx`), so they are done one after the other.
- **T031** needs only phase 2, and can be done earlier.

### Parallel tasks

| Phase | Together | Then |
| ----- | -------- | ---- |
| 2 | T004 and T005 | T006 to T011, in order, because they share two files |
| 3 (US1) | T012 and T013 | T014 to T016 |
| 4 (US2) | T017 and T018 | T019 and T020 |
| 5 (US3) | T021 and T022 | T023 to T025 |
| 6 (US4) | T026 and T027 | T028 to T030 |

## Implementation Strategy

1. **MVP**: phases 1 to 3. A site is created by the interface, and checked outside of it.
2. **First complete use**: phase 4. The developer sees the result and opens the site.
3. **Then** phases 5 and 6, one at a time. Review the diff and commit before asking for the next one:

```text
/speckit-implement Only phase 4. Follow the patterns of the create form
```

## Phase 8: Convergence

- [X] T034 Ignore every submission after the first one until it ends, also before React shows the pending state, in `frontend/src/components/site-view.tsx` (a double click on "Delete" sends two `DELETE`, because the dialog is still closing, and two clicks on "Resume" in the same instant send two `POST`) and in `frontend/src/components/create-site-form.tsx` (two `POST` when the first one fails). Check in the browser that each case sends one request per FR-014, SC-006, US3/AC4 (partial)
- [X] T035 Handle a Server Action that fails because the browser cannot reach the Next.js server, in `frontend/src/components/create-site-form.tsx` and `frontend/src/components/site-view.tsx`: show that the result is unknown and what to do next, and keep the typed values, instead of the error page of Next.js. The `redirect` after a creation must still work. Check it with the browser offline per FR-016, FR-017 (partial)
