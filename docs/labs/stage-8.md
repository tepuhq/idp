# Stage 8: Build a narrow Next.js self-service flow

## Environment

- Date: 01/02/2027
- OS: Windows 11
- Floci version: (`curl.exe -s http://localhost:4566/_floci/health` shows `version`)
- AWS CLI version: v2.38.4
- Go version: v1.26.4
- Node.js version: v24.15.0 (Next.js 16 needs 20.9 or later)
- Next.js version:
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
  - Answer:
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
  - Answer:
- Question: which principle would stop an agent from adding a queue and a worker in this stage?
  - Answer:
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
  - Answer:
- Result:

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
  - Answer:
- Result:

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
  - Answer:
- Result:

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
  - Answer:
- Question: a Server Action can be called with a direct `POST`, without the form. What protects Tepu from invalid input in that case?
  - Answer:
- Result:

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
| | |

- Open `http://127.0.0.1:3000/sites/demo`, check the steps, and open the link of the site
- Result:

### 8. Test the errors

- Prepare a bucket that Tepu does not own:

```shell
aws s3 mb s3://tepu-site-other
```

- Do each case through the UI. Record the message on the screen, not the HTTP status of the page

| Case | How to cause it | Expected from Go | Received on the screen |
| ---- | --------------- | ---------------- | ---------------------- |
| Invalid name | Create `Bad_Name` | 400 `invalid_request` | |
| Title with only spaces | Create `blank` with the title `   ` | 400 `invalid_request` | |
| Site already exists | Create `demo` again | 409 `already_exists` | |
| Bucket not created by Tepu | Create `other` | 409 `not_managed` | |
| Unknown site | Open `/sites/unknown` | 404 `not_found` | |
| Floci stopped | Stop Floci, then open `/sites/demo` | 502 `step_failed`, step `inspect` | |
| Backend stopped | Stop the backend, then open `/sites/demo` | No answer | |

- Attributes such as `pattern` and `required` make the browser block the form before it reaches Go. If you use them, remove them for the first two cases, to prove that the message from Go reaches the screen
- To stop and start only Floci, which keeps its data in a volume:

```shell
docker compose -f .\local\docker-compose.yaml stop
docker compose -f .\local\docker-compose.yaml start
```

- Check with `aws s3 ls` that the invalid requests created nothing
- Question: the page `/sites/unknown` can return 200, even with the message that the site does not exist. Why? What would a monitoring tool conclude?
  - Answer:
- Question: for each message, does the user know what to do next?
  - Answer:
- Result:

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
  - Answer:
- Question: stage 7 left open whether reading the state from the resource is still enough for a long creation. What is your answer now? Is there a concrete reason to add a worker?
  - Answer:
- Result:

### 10. Trace one request

- Create the site `trace` through the UI and follow it through each layer. Use the network tab, the terminals of Next.js and of the backend, and AWS CLI:

```shell
aws s3api get-bucket-tagging --bucket tepu-site-trace
aws s3api head-object --bucket tepu-site-trace --key index.html
aws s3api get-bucket-website --bucket tepu-site-trace
```

| Layer | What happened | Where you saw it |
| ----- | ------------- | ---------------- |
| Browser | | |
| Next.js server | | |
| Go, `internal/httpapi` | | |
| Go, `internal/site` | | |
| Go, `internal/s3store` | | |
| Floci | | |

- Question: if a user says "the creation failed", which information would help you find the request in the log? Does it exist today?
  - Answer:
- Result:

### 11. Delete through the UI

- Delete `demo`, `slow` and `trace` with the button. Before deleting `demo`, open its page in a second tab, and delete it there too after the first deletion
- Then open `/sites/other`. The bucket is not managed by Tepu, so no deletion should be possible

```shell
aws s3 ls
```

- Only `tepu-site-other` should remain
- Question: the second tab received `not_found`. Is that a failure for someone who wanted to delete the site?
  - Answer:
- Result:

### 12. Check the frontend in GitHub Actions

- Create `.github/workflows/frontend.yaml`, based on `backend.yaml`. Use `actions/setup-node`, `npm ci`, `npm run lint` and `npm run build`, with `frontend` as the working directory
- The build must pass without the backend and without `TEPU_API_URL`. Test it in a new terminal, without `env.ps1`
- If the plan includes tests, run them here too
- Question: what does this workflow prove, and what does only the manual test prove?
  - Answer:
- Result:

## From the backend to self-service

| Responsibility | With `curl.exe`, in stage 7 | In the UI |
| -------------- | --------------------------- | --------- |
| Know which inputs exist | | |
| Validation | | |
| Understand an error | | |
| Follow the progress | | |
| Recover from a failure | | |
| Find the endpoint | | |
| Deletion | | |

## Patterns for the next workflows

- Record what you would keep and what you would change:
  - Boundary between Next.js and Go:
  - Errors on the screen:
  - State and progress:
  - Spec Kit. Compare the work and the result with the spec you wrote by hand in stage 7:
  - Constitution. Which principles were used, and which were missing:

## Floci and AWS differences

- Verify in Stage 9: the site would be `ready` in the UI, but without public read access its link would not open. Stage 7 recorded the cause
- Verify in Stage 9: how long the creation takes, and if the waiting state is still enough
- Observed:

## Problems and notes

-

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

- Result:

## Completion checklist

- [ ] The constitution has only principles that I can justify with stage 7
- [ ] The spec, the plan and the tasks were reviewed before the code
- [ ] I wrote the first screen myself
- [ ] The UI created a site, showed its steps and opened its endpoint
- [ ] An invalid request showed a useful error and created nothing
- [ ] An incomplete site was resumed through the UI
- [ ] The UI deleted the sites, verified with AWS CLI
- [ ] I can trace a request from the screen to Floci
- [ ] The browser never calls the Go backend directly
- [ ] The need for asynchronous workers was evaluated, and the conclusion is recorded
- [ ] Lint and build pass in GitHub Actions
- [ ] No lab bucket, frontend or backend process, or Floci container is left
- [ ] The status of stage 8 in the [roadmap](../learning-roadmap.md) is updated

## Tips

- If every page shows that the backend is unavailable, check `TEPU_API_URL` in the terminal that runs Next.js. The variable is read when the process starts
- Spec Kit: [how to use it in this project](../spec-kit.md), [quickstart](https://github.github.io/spec-kit/quickstart.html) and [existing projects](https://github.github.io/spec-kit/how-to/existing-projects.html)
- Next.js: [fetching data](https://nextjs.org/docs/app/getting-started/fetching-data), [mutating data](https://nextjs.org/docs/app/getting-started/mutating-data), [error handling](https://nextjs.org/docs/app/getting-started/error-handling) and [data security](https://nextjs.org/docs/app/guides/data-security)
- React: [`useActionState`](https://react.dev/reference/react/useActionState)
