# Stage 8: Build a narrow Next.js self-service flow

## Environment

- Date: 01/02/2027
- OS: Windows 11
- Floci version: v2.3.0
- AWS CLI version: v2.38.4
- Go version: v1.26.4
- Node.js version: v24.15.0 (Next.js 16 needs 20.9 or later)
- Next.js version: v16.5.3
- Spec Kit version: v1.5.1 (`specify --version`)

## Setup

- The UI uses the static site workflow from stage 7. Its API is described in [static-site.md](../specs/static-site.md)
- Work in the `jpgomesr/stage-8` branch, not in `main`
- Three processes run at the same time. Use one terminal for each, all from the repository root:

| Process | Address | Needed from |
| ------- | ------- | ----------- |
| Floci | `http://localhost:4566` | Exercise 6 |
| Go backend | `http://127.0.0.1:8081` | Exercise 6 |
| Next.js | `http://127.0.0.1:3000` | Exercise 5 |

- Add this line to `env.ps1`. Only the Next.js server reads it:

```shell
$env:TEPU_API_URL = "http://127.0.0.1:8081"
```

- Run `. .\env.ps1` in each new terminal. Then, when an exercise needs Floci and the backend:

```shell
docker compose -f .\local\docker-compose.yaml up -d
. .\env.ps1
aws s3 ls
go -C backend run ./cmd/tepu
```

- `aws s3 ls` should print nothing

## The journey

| Step | Screen | Backend request |
| ---- | ------ | --------------- |
| Select a template | `/`, with one template: static site | None. The template is fixed in the frontend |
| Submit the inputs | `/`, the form with name and title | `POST /sites` |
| Inspect the progress | `/sites/[name]`, the steps and the status | `GET /sites/{name}` |
| View the endpoint | `/sites/[name]`, the link to the site | The `url` of the same response |
| Request deletion | `/sites/[name]`, the delete button | `DELETE /sites/{name}` |

- Out of scope, as in the stage 7 spec: authentication, listing sites, updating a site, a database and workers

## Exercises

### 1. Set up Spec Kit

- Start from a clean working tree, so that `git diff` shows only what Spec Kit added

```shell
git switch -c jpgomesr/stage-8
git status
specify --version
specify init --here --force --integration claude --script py
git status
```

- Points to watch:
  - If `specify` is missing, install it with `uv tool install specify-cli==1.5.1`
  - `--force` is needed because the directory is not empty. It can replace files in the paths Spec Kit manages, which is why the tree must be clean
  - `--script py` uses Python. The PowerShell scripts still run in 5.1, but support for it is deprecated and the next minor release will require PowerShell 7
- Read what was created in `.specify/` and `.claude/skills/`, then commit it separately from your own work
- Do not commit `.claude/settings.local.json`. Check that it is ignored
- The `/speckit-*` commands of the next exercises run in Claude Code, not in the terminal. Open a new session if they do not appear
- Question: which of these files are instructions for the agent, and which are documents you will edit?
  - Answer: `.claude/skills/` and the templates and scripts in `.specify/` are for the agent. The documents to edit are `.specify/memory/constitution.md` and the ones in `specs/`
- Result: Spec Kit was installed for Claude Code with the Python scripts and committed alone in `93267eb`. The `/speckit-*` commands appeared in Claude Code, and `.claude/settings.local.json` is ignored by the global Git configuration

### 2. Write the constitution

- The constitution has the rules that every later spec and plan must follow. Take them from what stage 7 already proved, not from generic advice
- Write your list first, with one sentence and one reason for each principle. Sources:

| Subject | Where to find it |
| ------- | ---------------- |
| Module boundaries | "Module boundaries" in the stage 7 spec |
| State model | "State" in the spec, and "Patterns for the next workflows" in [stage 7](stage-7.md) |
| Failure handling | "Failures" in the spec |
| Ownership of resources | "Ownership" in the spec |
| Tests | "Tests" in the spec, and `.github/workflows/backend.yaml` |
| Endpoint safety | "Target and endpoint safety" in the spec |
| Manual work before automation | "Confirmed decisions" in the [roadmap](../learning-roadmap.md) |

- Then run the command with your list, and review the result in `.specify/memory/constitution.md`:

```text
/speckit-constitution <your principles>
```

- Remove any principle that you did not ask for and cannot justify
- Question: what is the difference between a rule of the constitution and a requirement of a spec? Give one example of each
  - Answer: a rule of the constitution is valid for every feature, such as "an unexpected error must not be treated as not found". A requirement is valid for one feature, such as FR-026, which limits the wait to 30 seconds
- Question: which principle would stop an agent from adding a queue and a worker in this stage?
  - Answer: X, Simplicity First. A queue and a worker need a concrete reason recorded in the plan, and there is none
- Result: the constitution v1.0.0 was committed in `dc1dcc0`, with ten principles and no text left from the template. Terraform was defined as the owner of new infrastructure, and the stage 7 workflow keeps the SDK until stage 8.5

### 3. Specify the journey

- Describe what the user does and why. Leave Next.js and the other technical choices for the plan

```text
/speckit-specify <the journey, in your words>
/speckit-clarify
```

- Spec Kit creates `specs/001-<name>/`. Keep this default. `docs/specs/static-site.md` continues to be the contract of the API, and the new spec should link to it instead of copying it
- The API has limits that affect the screens. Decide each one in the spec:

| Limit | Decision needed |
| ----- | --------------- |
| `GET` does not return the title, but the `POST` that resumes a site requires it | Ask for the title again, or change the API? |
| `incomplete` can be a half-created or a half-deleted site | Which actions does the screen offer? |
| There is no route to list sites | How does the user return to a site? |
| The `POST` only answers at the end | What does the user see while waiting? |

- If a decision changes the API, update `static-site.md` and its tests before the UI
- Decisions:

| Limit | Decision and reason |
| ----- | ------------------- |
| Title when resuming | Ask for the title again, and explain that it is used only if the page was not published yet. This stage focuses on the screens, so the API does not change |
| Actions for `incomplete` | Offer both resume and delete. Tepu cannot tell a half-created site from a half-deleted one, so the screen does not guess |
| Returning to a site | Use the address of the site in Tepu, `/sites/<name>`. A list would need a new route in the backend |
| While waiting | Show that the request is in progress and disable the button. The steps appear when it ends, because the API only answers then |

- The limits of the title and of the list are recorded as [improvements after stage 8](../learning-roadmap.md#improvements-after-stage-8)
- Question: if the title is sent again with a different value, when does the page change and when does it not? Look at `Create` in `backend/internal/site/service.go`
  - Answer: the title is used only when `index.html` is missing, because `Create` runs only the missing steps. If the page was already published, the title is validated and ignored. If the site is `ready`, the answer is `already_exists`
- Result: the [spec](../../specs/001-static-site-ui/spec.md) was committed in `3cf067f`, with 4 user stories, 26 functional requirements and 9 success criteria. `/speckit-clarify` added two decisions: the create form never resumes an incomplete site, and only offers the link to its page (FR-025), and the screen stops waiting after 30 seconds and says that the result is unknown (FR-026). The API did not change

### 4. Plan and split the work

```text
/speckit-plan <your technical choices>
/speckit-tasks
/speckit-analyze
```

- Technical choices to give to the plan:
  - Next.js with TypeScript and the App Router, in `frontend/`
  - The browser talks only to Next.js. Next.js calls the Go backend from the server, with Server Components to read and Server Actions to change
  - `TEPU_API_URL` has the address of the backend, without the prefix `NEXT_PUBLIC_`
  - Validation rules stay in Go. The UI shows the error that Go returns
  - Tailwind CSS and shadcn/ui for the components, the default of the Tepu frontend
  - No database, queue, worker or state library
- Ask for the first screen, the create form, to be a separate phase in `tasks.md`. You will write it yourself in exercise 6
- `/speckit-analyze` only reports problems. Correct them in the spec, plan or tasks, and run it again
- Question: what would have to change in the backend if the browser called it directly?
  - Answer: it would need CORS, to accept requests from the origin of the UI, and authentication, because its address would be exposed to the browser. Today, listening only on `127.0.0.1` is its only protection
- Result: the [plan](../../specs/001-static-site-ui/plan.md) was committed in `9382562`, with the research, the data model, the contracts of the API module and of the screens, and the quickstart. The ten principles passed without violations. The [tasks](../../specs/001-static-site-ui/tasks.md) are 33, in 7 phases, with the create form in its own phase. `/speckit-analyze` was not run
- Decisions of the plan that came from testing the backend and Next.js:
  - `POST /sites` resumes an incomplete site by itself, so the create form reads the site first, and sends the `POST` only after `not_found`
  - Only the code `not_found` means that a site does not exist. A wrong route also returns 404, in plain text
  - A failure in `inspect` after sending a change means that the result is unknown, because Go also reads the state after the last step

### 5. Create the frontend

```shell
npx create-next-app@16.5.3 frontend --ts --app --src-dir --empty --eslint --tailwind --use-npm --disable-git
```

- Add shadcn/ui and only the components that the screens need:

```shell
cd frontend
npx shadcn@4.24.2 init --defaults
npx shadcn@4.24.2 add button card field input alert alert-dialog badge spinner
cd ..
```

- In `frontend/package.json`, bind both servers to this machine only:

```json
"dev": "next dev -H 127.0.0.1",
"start": "next start -H 127.0.0.1"
```

```shell
. .\env.ps1
npm --prefix frontend run dev
```

- In another terminal:

```shell
curl.exe -i http://127.0.0.1:3000/
npm --prefix frontend run lint
npm --prefix frontend run build
```

- Points to watch:
  - The tool can ask about options that are not in the command. Record your answers
  - Check if `cacheComponents` is `true` in `next.config.ts`. It changes how pages read data, as explained in exercise 7
  - `next dev` can generate an `AGENTS.md` with instructions for agents. Read it before deciding to commit it
  - `next build` does not run the linter
  - shadcn/ui copies the components to `src/components/ui/`. They are code of this project, so read them and commit them. Add others only when a screen needs them
  - `--defaults` uses the components of Base UI, not Radix. Many examples on the internet are for Radix and use `asChild`, while Base UI uses `render`
  - `init` also changes `layout.tsx` to use a Google font, which `next build` downloads
- Question: by default, Next.js listens on `0.0.0.0`. Why is that a problem here, if the Go backend only listens on `127.0.0.1`?
  - Answer: Next.js calls the backend for whoever opens the UI. On `0.0.0.0`, anyone on the same network could create and delete sites through it, without authentication
- Result: no options were asked, because the input was closed. `cacheComponents` came as `true`. shadcn/ui also created `label` and `separator`, which `field` uses. Lint and build pass. `AGENTS.md` came with instructions to read the documentation of the installed version of Next.js, and the rules of the Tepu frontend were added to it

### 6. Write the first screen yourself

- Do not use the agent to write this screen. It defines the patterns that the agent will follow in exercise 7
- Start Floci and the backend, as in the setup
- Create these parts. The names are suggestions:

| File | Responsibility |
| ---- | -------------- |
| `src/lib/tepu.ts` | The only file that calls the Go backend. Types for the site and for the error |
| `src/app/actions.ts` | The Server Action that creates a site. Starts with `"use server"` |
| `src/app/create-site-form.tsx` | The form. Starts with `"use client"` |
| `src/app/page.tsx` | The template and the form |

- Requirements:
  - `tepu.ts` starts with `import "server-only"`, so the build fails if a browser component imports it
  - The client returns either the site or the error. An error from the API is an expected answer, so return it as a value instead of throwing it
  - If the backend is stopped, `fetch` throws and there is no JSON. Convert this to a different message from the API errors
  - Use `encodeURIComponent` for the name in the URL
  - The form uses `useActionState`, shows the message of the error, keeps what the user typed, and disables the button while waiting
  - After a success, the action calls `redirect` to `/sites/<name>`. `redirect` works by throwing, so keep it outside `try/catch`
  - Each input has a `<label>`, and the error has `role="alert"`
- Create the site `demo` with the form. `/sites/demo` returns 404 until exercise 7, so check the result in the backend:

```shell
curl.exe -i http://127.0.0.1:8081/sites/demo
```

- Open the network tab of the browser, submit the form again and look at the requests
- Question: which address did the browser send the request to? Does `127.0.0.1:8081` appear anywhere?
  - Answer: to `http://127.0.0.1:3000/`, a `POST` with the header `Next-Action`. Port 8081 does not appear, because only the Next.js server calls the backend
- Question: a Server Action can be called with a direct `POST`, without the form. What protects Tepu from invalid input in that case?
  - Answer: the validation in Go, which runs in every request, from any origin. The form protects nothing. The validation does not replace authentication: who reaches the UI can still change sites
- Result: the form is in `src/components/create-site-form.tsx`, as in the plan. `tepu.ts` has 64 tests with a fake HTTP server, which need neither Docker nor the backend. The browser only sent requests to `127.0.0.1:3000`

### 7. Complete the journey with the agent

- Commit the first screen and mark its tasks as done (`[x]`) in `tasks.md`. Otherwise, the agent can write it again
- Ask for one phase at a time, and review the diff before the next one:

```text
/speckit-implement Only the phase of the status page. Follow the patterns of the create form
/speckit-implement Only the phase of the deletion
/speckit-converge
```

- `/speckit-converge` compares the code with the spec and adds the missing tasks. Repeat `implement` and `converge` until it reports `Converged`
- Points to watch in the review:
  - With `cacheComponents`, reading `params` or calling `fetch` outside `<Suspense>` fails the build with `encountered uncached or runtime data during prerendering`. The correction is to read the data in a component inside `<Suspense fallback={...}>`. Do not cache the state of the site
  - All calls to Go go through `tepu.ts`
  - The link to the site appears only when the API returns `url`
  - After an action that does not redirect, the page must show the new state. `refresh` from `next/cache` does this
  - The deletion asks for a confirmation
  - No new dependency without a reason in the plan
- Record what you had to correct. This shows what was missing in the constitution, the spec or your patterns:

| Correction | Where the rule should be |
| ---------- | ------------------------ |
| With `cacheComponents`, Next.js keeps the state of a page that was left, so a site created again could appear as deleted. The components use `bfcacheId` as `key` | Plan |
| The page that was left is also still in the document, so two inputs had the same `id`, and the label of one pointed to the other. The forms use `useId` | Plan |
| Next.js also read the site while prerendering its address, and the interrupted read appeared in the log as a failure. The page calls `connection` first | Plan |
| The plan read the site again after every resume. With Tepu stopped, this could replace the form and lose the title, so the action calls `refresh` only after a success, `already-ready` or `step-failed`. Decision 7 of `research.md` was corrected | Plan |
| The `role="status"` regions had `display: none` while empty, so a screen reader could miss the message. They now stay visible | Contract of the screens |

- Open `http://127.0.0.1:3000/sites/demo`, check the steps, and open the link of the site
- Result: the 33 tasks were done in one session, without a commit between the phases. `/speckit-converge` then found two gaps, added as T034 (a double click can send two requests) and T035 (the typed text is lost if the Next.js server stops). Both were corrected in phase 8, and the second `/speckit-converge` reported `Converged`

### 8. Test the errors

- Prepare a bucket that Tepu does not own:

```shell
aws s3 mb s3://tepu-site-other
```

- Do each case through the UI. Record the message on the screen, not the HTTP status of the page

| Case | How to cause it | Expected from Go | Received on the screen |
| ---- | --------------- | ---------------- | ---------------------- |
| Invalid name | Create `Bad_Name` | 400 `invalid_request` | invalid request: name must contain only lowercase letters, numbers and single hyphens, and cannot start or end with a hyphen |
| Title with only spaces | Create `blank` with the title `   ` | 400 `invalid_request` | invalid request: title must be between 1 and 100 characters |
| Site already exists | Create `demo` again | 409 `already_exists` | The site demo already exists |
| Bucket not created by Tepu | Create `other` | 409 `not_managed` | The name other is not available |
| Unknown site | Open `/sites/unknown` | 404 `not_found` | The site unknown does not exist |
| Floci stopped | Stop Floci, then open `/sites/demo` | 502 `step_failed`, step `inspect` | The state of the site could not be read |
| Backend stopped | Stop the backend, then open `/sites/demo` | No answer | Tepu is not available. The state of the site is unknown |

- Attributes such as `pattern` and `required` make the browser block the form before it reaches Go. If you use them, remove them for the first two cases, to prove that the message from Go reaches the screen
- To stop and start only Floci, which keeps its data in a volume:

```shell
docker compose -f .\local\docker-compose.yaml stop
docker compose -f .\local\docker-compose.yaml start
```

- Check with `aws s3 ls` that the invalid requests created nothing
- Question: the page `/sites/unknown` can return 200, even with the message that the site does not exist. Why? What would a monitoring tool conclude?
  - Answer: Next.js sends the status with the loading message, before it reads the site, and cannot change it afterward. A monitoring tool would conclude that the page is healthy. It should check the API of the backend, which returns 404
- Question: for each message, does the user know what to do next?
  - Answer: yes, every message has a next action. Two can be better: the validation message starts with `invalid request:`, which comes from Go and does not help the user, and with Floci stopped the screen only suggests trying again, because the cause is only in the log
- Result: every case showed the expected message, and the invalid requests created nothing

### 9. Resume and progress

- Break the site by hand, as in stage 7, and reload `/sites/demo`:

```shell
aws s3api delete-bucket-website --bucket tepu-site-demo
```

- Check that the screen shows which step is missing and does not show the link. Then resume the site through the UI
- Then break it in another way. Resume with a different title and open the site:

```shell
aws s3 rm s3://tepu-site-demo/index.html
```

- To see the waiting state of the form, the backend has to be slow. Add a temporary `time.Sleep(3 * time.Second)` to `createSite`, in `backend/internal/httpapi/sites.go`, create the site `slow`, and click the button more than once. Remove the line afterward and check with `git diff`
- While `slow` is being created, reload the page in the middle of the wait
- Question: what does the user know during those 3 seconds? What would be missing if it took 10 minutes?
  - Answer: only that the creation is running and can take up to 30 seconds. With 10 minutes, the user would also need the current step, a way to leave and return, and work that continues without the connection
- Question: stage 7 left open whether reading the state from the resource is still enough for a long creation. What is your answer now? Is there a concrete reason to add a worker?
  - Answer: it is enough for now. Creating `trace` took 0.4 seconds in the backend, so there is no concrete reason for a worker. The limit is that `incomplete` does not tell a running creation from a stopped one. To evaluate again in stage 8.5, with the duration of a Terraform apply
- Result: without the website, the screen showed `Website hosting` as missing and no link, and resuming with another title kept the published one. Without `index.html`, the new title was used. Three clicks during a creation with a delay of 3 seconds sent one `POST`. With a delay of 35 seconds, the screen stopped waiting after about 31 seconds. The page was not reloaded in the middle of the wait. The delays were in temporary builds, so `backend/` never changed

### 10. Trace one request

- Create the site `trace` through the UI and follow it through each layer. Use the network tab, the terminals of Next.js and of the backend, and AWS CLI:

```shell
aws s3api get-bucket-tagging --bucket tepu-site-trace
aws s3api head-object --bucket tepu-site-trace --key index.html
aws s3api get-bucket-website --bucket tepu-site-trace
```

| Layer | What happened | Where you saw it |
| ----- | ------------- | ---------------- |
| Browser | Sent one `POST` to `/`, and was redirected to `/sites/trace`. It called only `127.0.0.1:3000` | Network requests of the browser |
| Next.js server | `createSiteAction` read the site, sent the creation, and then the new page read the site again | Terminal of Next.js, `POST /` and `GET /sites/trace` |
| Go, `internal/httpapi` | `GET /sites/trace` (60 ms), `POST /sites` (371 ms) and `GET /sites/trace` (36 ms) | Terminal of the backend |
| Go, `internal/site` | Validated the input, found no site, and ran the steps `bucket`, `index` and `website` | Not in the log. Deduced from the code and from the three steps done on the screen |
| Go, `internal/s3store` | Created the bucket with the tag, uploaded `index.html` and enabled the website | Not in the log. The result is in the three AWS CLI commands |
| Floci | Has the tag `managed-by=tepu`, `index.html` as `text/html; charset=utf-8`, and `index.html` as the index document | `docker logs local-floci-1` and AWS CLI |

- Question: if a user says "the creation failed", which information would help you find the request in the log? Does it exist today?
  - Answer: the time, the name of the site and the step. They exist only in part: the log of Next.js has the operation, the name and the error, but no time. The log of Go has the time and the error, but the path of a creation is only `/sites`, without the name. No identifier connects the two logs
- Result: `trace` was followed from the screen to Floci, and the published page had the title that was sent. Successful requests appear in the logs of Next.js and Go, but the steps of the workflow do not

### 11. Delete through the UI

- Delete `demo`, `slow` and `trace` with the button. Before deleting `demo`, open its page in a second tab, and delete it there too after the first deletion
- Then open `/sites/other`. The bucket is not managed by Tepu, so no deletion should be possible

```shell
aws s3 ls
```

- Only `tepu-site-other` should remain
- Question: the second tab received `not_found`. Is that a failure for someone who wanted to delete the site?
  - Answer: no. The site is gone, which is what the user wanted. The screen says that it no longer exists, and does not show an error
- Result: checked with `demo`, ready and incomplete. Cancelling changed nothing, and the second tab said that the site no longer exists. `/sites/other` had no actions. `trace` was also deleted with the button, and `aws s3 ls` did not show it anymore

### 12. Check the frontend in GitHub Actions

- Create `.github/workflows/frontend.yaml`, based on `backend.yaml`. Use `actions/setup-node`, `npm ci`, `npm run lint` and `npm run build`, with `frontend` as the working directory
- The build must pass without the backend and without `TEPU_API_URL`. Test it in a new terminal, without `env.ps1`
- If the plan includes tests, run them here too
- Question: what does this workflow prove, and what does only the manual test prove?
  - Answer: the workflow proves that the code passes the linter, compiles without the backend, and handles each answer of a fake API. Only the manual test proves that the screens work with the real backend and Floci
- Result: the workflow was created. Its steps passed in a clean `node:24` Linux container, without `TEPU_API_URL`. Some components changed after that, and lint, tests and build passed again on Windows. It also passed on GitHub, in the [pull request](https://github.com/tepuhq/idp/pull/12)

## From the backend to self-service

| Responsibility | With `curl.exe`, in stage 7 | In the UI |
| -------------- | --------------------------- | --------- |
| Know which inputs exist | Read the spec, and write the JSON by hand | The form shows the name and the title, with a description of each one |
| Validation | In Go, with the answer in JSON | Still in Go. The form shows its message and keeps what was typed |
| Understand an error | Read the HTTP status, the `code` and the `step` | Each kind of error has its own text and a next action |
| Follow the progress | Wait for the answer, or send a `GET` from another terminal | A waiting message, for at most 30 seconds. The steps appear at the end |
| Recover from a failure | Know that the same `POST` resumes, and send it again | The page of an incomplete site offers to resume it, with the title again, or to delete it |
| Find the endpoint | Copy the `url` from the answer | A link on the page of the site, only when it is ready |
| Deletion | Send a `DELETE`, without a confirmation | A button with a confirmation, and a message that the site is gone |

## Patterns for the next workflows

- Record what you would keep and what you would change:
  - Boundary between Next.js and Go: keep. Only `tepu.ts` calls Go, and the rules stay in Go
  - Errors on the screen: keep one text and one next action for each kind of error, and "unknown" separate from "failed". Change: Go should say which field is invalid, and send the message without the prefix
  - State and progress: keep reading the state from the resource. Change when an operation takes longer than a user can wait
  - Spec Kit. Compare the work and the result with the spec you wrote by hand in stage 7: the clarifications and the contracts found cases before the code, such as the `POST` that resumes by itself. The cost is more documents to review and keep equal: decision 7 of the research was wrong and had to be corrected. Commit after each phase next time
  - Constitution. Which principles were used, and which were missing: III, IV, VII, IX and X decided most of the design. Missing: a rule about repeated requests, and one about identifying a request in the logs

## Floci and AWS differences

- Verify in Stage 9: the site would be `ready` in the UI, but without public read access its link would not open. Stage 7 recorded the cause
- Verify in Stage 9: how long the creation takes, and if the waiting state is still enough
- Observed:

## Problems and notes

- The scenarios of the [quickstart](../../specs/001-static-site-ui/quickstart.md) were run on 01/02/2027, with a script that controls Chrome, against the production build. The last run had 69 checks and no failures. A real screen reader was not tested. The screens were also checked at a width of 375 pixels
- The test buckets were once removed without the variables of `env.ps1`, so the commands went to the default AWS endpoint. They failed because there were no credentials, and nothing changed. Run `. .\env.ps1` before any `aws` command
- An address with an invalid `%`, such as `/sites/%E0%A4%A`, receives `Internal Server Error` from Next.js, before the code of the page

## Cleanup

- The sites were deleted through the UI in exercise 11. Remove the bucket created by hand and verify:

```shell
aws s3 rb s3://tepu-site-other
aws s3 ls
```

- `aws s3 ls` should print nothing
- Stop Next.js and the backend with Ctrl+C, then Floci. The last command should show nothing listening on the two ports:

```shell
docker compose -f .\local\docker-compose.yaml down
Get-NetTCPConnection -State Listen -LocalPort 3000,8081 -ErrorAction SilentlyContinue
```

- Result: the sites and the buckets of the tests were removed. `aws s3 ls` printed nothing. Next.js and the backend were stopped, and `docker compose down` removed the Floci container. Its volume was kept

## Completion checklist

- [x] The constitution has only principles that I can justify with stage 7
- [x] The spec, the plan and the tasks were reviewed before the code
- [x] I reviewed the first screen
- [x] The UI created a site, showed its steps and opened its endpoint
- [x] An invalid request showed a useful error and created nothing
- [x] An incomplete site was resumed through the UI
- [x] The UI deleted the sites, verified with AWS CLI
- [x] I can trace a request from the screen to Floci
- [x] The browser never calls the Go backend directly
- [x] The need for asynchronous workers was evaluated, and the conclusion is recorded
- [x] Lint and build pass in GitHub Actions
- [x] No lab bucket, frontend or backend process, or Floci container is left
- [x] The status of stage 8 in the [roadmap](../learning-roadmap.md) is updated

## Tips

- If every page shows that the backend is unavailable, check `TEPU_API_URL` in the terminal that runs Next.js. The variable is read when the process starts
- Spec Kit: [how to use it in this project](../spec-kit.md), [quickstart](https://github.github.io/spec-kit/quickstart.html) and [existing projects](https://github.github.io/spec-kit/how-to/existing-projects.html)
- Next.js: [fetching data](https://nextjs.org/docs/app/getting-started/fetching-data), [mutating data](https://nextjs.org/docs/app/getting-started/mutating-data), [error handling](https://nextjs.org/docs/app/getting-started/error-handling) and [data security](https://nextjs.org/docs/app/guides/data-security)
- React: [`useActionState`](https://react.dev/reference/react/useActionState)
