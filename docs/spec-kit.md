# Using Spec Kit in Tepu

Spec Kit guides the coding agent through written documents before the code: first what to build, then how, then the tasks. This tutorial shows how to use it in this repository, with the [stage 8](labs/stage-8.md) journey as the example.

Installed version: 1.5.1, for Claude Code, with the Python scripts.

## The idea

| Step | Command | Writes | Question it answers |
| ---- | ------- | ------ | ------------------- |
| 1 | `/speckit-constitution` | `.specify/memory/constitution.md` | Which rules apply to every feature? |
| 2 | `/speckit-specify` | `spec.md`, `checklists/requirements.md` | What does the user need, and why? |
| 3 | `/speckit-clarify` | Changes `spec.md` | What is still ambiguous? |
| 4 | `/speckit-plan` | `plan.md`, `research.md`, and when they apply `data-model.md`, `contracts/`, `quickstart.md` | How will it be built? |
| 5 | `/speckit-tasks` | `tasks.md` | In which order? |
| 6 | `/speckit-analyze` | Nothing | Do the spec, plan and tasks agree? |
| 7 | `/speckit-implement` | Code, and marks the tasks as done | |
| 8 | `/speckit-converge` | Only adds tasks to `tasks.md` | Does the code do what the documents say? |

- The constitution is written once and changed rarely. The other steps are repeated for each feature
- The commands run in the Claude Code chat, one at a time. `specify` is a terminal program, used only to install and update
- Your work is between the commands: read what was written and correct it. A mistake in `spec.md` costs one line there, and many files after `implement`

## Where the files are

| Path | What it is | Edit by hand? |
| ---- | ---------- | ------------- |
| `.claude/skills/speckit-*` | The commands, as instructions for the agent | No. An update can replace them |
| `.specify/templates/`, `.specify/scripts/` | Models of the documents and helper scripts | No, for the same reason |
| `.specify/memory/constitution.md` | The rules of the project | Yes |
| `.specify/feature.json` | Which feature is active. Ignored by Git | Only to change feature |
| `specs/NNN-<name>/` | The documents of each feature | Yes |
| `docs/specs/static-site.md` | The stage 7 spec, written without Spec Kit. It is still the contract of the API | Yes |

Commit `.specify/`, `.claude/skills/` and `specs/`.

## Before the first feature

1. Create the branch. Spec Kit does not create one here, because its `git` extension is not installed

   ```shell
   git switch -c jpgomesr/stage-8
   ```

2. Commit the Spec Kit files alone, so that they do not mix with your work

   ```shell
   git add .specify .claude/skills
   git commit -m "chore: add Spec Kit"
   ```

3. Type `/speckit` in Claude Code. The commands should appear. If they do not, open a new session

## Step by step

### 1. Constitution

Write rules that stage 7 already proved. A good principle can be checked in a review and has a reason:

| Weak | Useful |
| ---- | ------ |
| The code must have quality | Only `internal/httpapi` converts workflow errors to HTTP status codes, so the workflow does not depend on HTTP |
| Handle errors well | A failed step keeps the completed ones, and the same request resumes it, because a rollback can also fail |

```text
/speckit-constitution Use only these principles, do not add others:
1. Only internal/httpapi converts workflow errors to HTTP status codes, so the workflow does not depend on HTTP.
2. A failed step keeps the completed ones, and the same request resumes it, because a rollback can also fail.
3. <your other principles>
```

Review:

- No text between brackets, such as `[PRINCIPLE_1_NAME]`, is left
- Every principle came from you. The command can fill gaps with its own suggestions
- Remove the `Sync Impact Report` comment at the top before the commit. It is only for your review

The constitution has real effect: `analyze` and `converge` treat a violation of a `MUST` as critical. Use `MUST` only for what you would really refuse in a review.

### 2. Specify

Describe the user, the actions and the limits. Do not mention Next.js, routes or components:

```text
/speckit-specify A developer creates a static site without using the API directly.
They select the static site template, send a name and a title, see which steps are done,
open the address of the site, and delete it. When something fails, they understand what
happened and what to do next. An incomplete site can be resumed or deleted.
There is only one template. Out of scope: authentication, listing sites, updating a site,
a database and background workers.
The existing API is described in docs/specs/static-site.md. Link to it, do not copy it.
```

It creates `specs/001-<name>/` and makes it the active feature. It can ask up to three questions.

Review in `spec.md`:

- **User stories**: each one has a priority and can be tested alone. They become the phases of `tasks.md`, so their division decides how you will implement
- **Requirements** (`FR-001`): you could prove that each one is false
- **Success criteria** (`SC-001`): remove invented numbers, such as "95% of users"
- **Assumptions**: this is where the agent records what it decided for you. Read every line

### 3. Clarify

```text
/speckit-clarify Focus on resuming an incomplete site and on what the user sees while waiting
```

It asks up to five questions, one at a time, with a recommendation. Answer with the letter, `yes` to accept the recommendation, or your own text. Each answer goes to `spec.md`, in the section `Clarifications`.

Do not accept the recommendation by habit. In stage 8, resuming a site needs a title that `GET` does not return, and one of the options changes the API. That decision is yours.

### 4. Plan

Now the technical choices:

```text
/speckit-plan Next.js 16 with TypeScript and the App Router, in frontend/. The browser talks only
to Next.js. Server Components read and Server Actions change, both calling the Go backend at
TEPU_API_URL, which never uses the NEXT_PUBLIC_ prefix. Validation stays in Go.
No database, queue, worker or state library. Do not change the backend unless the spec requires it.
```

Review:

- `plan.md`, section `Constitution Check`: every principle was really evaluated
- `plan.md`, section `Complexity Tracking`: it lists violations of the constitution. Ideally, it is empty
- `research.md`: each decision has the rejected alternatives
- `contracts/`: it agrees with `docs/specs/static-site.md`. If they differ, the document in `docs/specs/` is right

### 5. Tasks

Tests are optional in Spec Kit. Without a request in the spec or here, they may not be created:

```text
/speckit-tasks Include tests for the API client. Put the create form in its own phase,
because I will write it by hand
```

A task looks like this. `[P]` means it can run in parallel, and `[US1]` is the user story:

```text
- [ ] T012 [P] [US1] Create the API client in frontend/src/lib/tepu.ts
```

Review: each task names a file, and no task does something the spec did not ask for.

### 6. Analyze

```text
/speckit-analyze
```

It changes nothing. Correct each problem in the document where it started, then continue from there:

| Problem in | Correct | Then run again |
| ---------- | ------- | -------------- |
| What to build | `spec.md` | `plan`, `tasks`, `analyze` |
| How to build | `plan.md` | `tasks`, `analyze` |
| Order or missing task | `tasks.md` | `analyze` |

Commit the documents before any code. This separates the decision from the implementation in the history.

### 7. Implement

Without arguments, it tries to do all the tasks. Ask for one phase at a time:

```text
/speckit-implement Only phase 4. Follow the patterns of frontend/src/app/create-site-form.tsx.
Stop at the end of the phase
```

- Mark as `[x]` what you did by hand, such as creating the project and the first screen. Otherwise, the agent can do it again
- If a checklist has unchecked items, it stops and asks before continuing
- It can also change `.gitignore` and similar files. Check this in the diff
- After each phase, read `git diff`, run the lint, the build and the tests, and commit. A task marked `[X]` is a statement of the agent, not a proof

### 8. Converge

```text
/speckit-converge
```

It compares the code with the documents. If something is missing, it adds a phase `Convergence` to `tasks.md`. Run `implement` for that phase and `converge` again, until it reports `Converged`.

`Converged` means that the agent read the code and found no gap. It does not replace opening the screen and checking the resources with AWS CLI.

## When something changes

- **The requirement changed during the implementation**: change `spec.md` first, then `plan.md` and `tasks.md`. If you change only the code, `converge` reports it as a contradiction or as something not requested
- **The agent did something wrong**: ask which document allowed it. If the rule was missing for this feature, correct the spec or plan. If it applies to every feature, correct the constitution
- **A new feature**: run `/speckit-specify` again. It creates `specs/002-<name>/`
- **Go back to another feature**: changing the Git branch does not change the active feature. Edit `.specify/feature.json`:

  ```json
  { "feature_directory": "specs/001-<name>" }
  ```

  Use the editor, because redirecting text to a file in Windows PowerShell 5.1 can change the encoding

## When not to use it

- A small correction, an update of a dependency or a change in the documentation. Make it directly
- An AWS service that you have not used by hand. The [roadmap](learning-roadmap.md) requires a manual lab first
- The labs themselves. Their purpose is to learn by doing

## Common problems

| Problem | Cause and solution |
| ------- | ------------------ |
| `Feature directory not found` | There is no active feature. This is normal in a new clone, because `feature.json` is not in Git. Create it as shown above, or run `/speckit-specify` |
| `tasks.md not found` | `implement` ran before `tasks` |
| The agent ignored a principle | Check that the constitution is not still the template, and that the rule is specific |
| The spec mentions components or routes | Ask to move them to the plan. The spec should survive a change of framework |
| The documents are longer than the feature | Ask for less, and delete what does not help a decision |

## Short version

```text
/speckit-constitution   once per project
/speckit-specify        review, commit
/speckit-clarify        answer, review
/speckit-plan           review
/speckit-tasks          review
/speckit-analyze        correct, commit
/speckit-implement      one phase, review, test, commit, repeat
/speckit-converge       repeat with implement until Converged
```

`/speckit-checklist` is optional. It creates questions about the quality of the requirements for one subject, such as accessibility, and you mark the answers.

## References

- [Spec Kit quickstart](https://github.github.io/spec-kit/quickstart.html)
- [Command reference](https://github.github.io/spec-kit/reference/agentic-sdd.html)
- [Use in an existing project](https://github.github.io/spec-kit/how-to/existing-projects.html)
