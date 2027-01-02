# Research: Static Site Self-Service Interface

"Tested" means that it was run in a temporary copy on 2027-01-02, with Node.js 24.15, Next.js 16.5.3 and shadcn 4.24.2.

## 1. Reading the state of a site

- **Decision**: Keep `cacheComponents` enabled. The page reads `params` and the site in a component inside `<Suspense>`, without `"use cache"`.
- **Rationale**: FR-007 requires the current state. `fetch` is not cached by default. Tested: outside `<Suspense>`, the build fails with `encountered uncached or runtime data during prerendering`. Inside, it passes, also without `TEPU_API_URL`.
- **Alternatives considered**: Disabling `cacheComponents`, which moves away from the default of Next.js. Reading from the browser, which principle IX does not allow.
- **Consequence**: The page can answer 200 and then show that the site does not exist. Check the message, not the HTTP status.

## 2. Separating the failures of a call

- **Decision**: Classify by the cause of the error thrown by `fetch`, and by whether a change had been sent.
- **Rationale**: Tested with a fake server:

| Situation | What `fetch` throws |
| --------- | ------------------- |
| Backend stopped | `TypeError` with `cause.code` `ECONNREFUSED` |
| Connection lost | `TypeError` with another cause, such as `UND_ERR_SOCKET` |
| Time limit | `TimeoutError` |

- A refused connection means that nothing was sent. The other two, after a change, mean that the result is unknown.
- **Alternatives considered**: One message for all the cases. It would say that a creation failed when it may have worked.

## 3. Only the code `not_found` means that a site does not exist

- **Decision**: Decide by `error.code` in the JSON, never by the HTTP status alone. An answer that is not the expected JSON is an unexpected error.
- **Rationale**: Tested with the backend: a wrong route returns 404 in plain text. Reading only the status would show a configuration mistake as a missing site, against principle VII.
- **Alternatives considered**: Using the status, which is shorter and wrong in this case.

## 4. Creating without resuming

- **Decision**: Creating reads the site first, and sends the `POST` only after `not_found`. Both share the same 30 seconds.
- **Rationale**: The API resumes an incomplete site by itself, and FR-025 does not allow it in the create form.
- **Exception**: An empty name, `.` and `..` cannot be part of the address of a request. Tested: `GET /sites/` returns 405 without JSON, and `..` reaches another route. For these, send the `POST` directly. Go refuses them in the validation, before any change, and returns its message. This keeps the rule in Go.
- **Alternatives considered**: Changing the API, which is out of scope. Validating the name in the interface, which duplicates a rule.

## 5. A failed step named `inspect`

- **Decision**: In a read, it means that the state is unknown. In a change, it means that the result is unknown.
- **Rationale**: `Create` in Go also reads the state after the last step. A failure there happens with the work already done, so the message cannot say that nothing changed.
- **Alternatives considered**: Showing it as any other failed step, which suggests that the step `inspect` is part of the site.

## 6. Messages

- **Decision**: Show the message of Go for `invalid_request`, without changes. The interface has its own text for all the other kinds.
- **Rationale**: The rules belong to Go. The message of a failed step says "Send the same request again to resume", which is wrong in the create form.
- **Consequence**: The API does not say which field is invalid. The message is shown for the whole form, and not beside a field, because guessing the field would depend on the text.

## 7. Forms and state after an action

- **Decision**: `useActionState`, with actions that return the error and the typed values. The pending state disables the form.
- **Rationale**: React clears the fields of a form after its action, so the typed values must come back from the action to satisfy FR-017. The actions of a page run one at a time.
- **After creating**: `redirect` to the page of the site. It works by throwing, so it stays outside `try/catch`.
- **After resuming**: `refresh` from `next/cache`, only after a success, `already-ready` or `step-failed`, because a failed resume may have completed some steps. After the other errors, such as `unavailable`, reading again could replace the form with an error and lose the typed title (FR-017).
- **After deleting**: no `refresh`. The page would read a missing site and lose the message that it was deleted. `site-view.tsx` replaces the whole content with that message.
- **Alternatives considered**: react-hook-form and a schema library, which would repeat the rules of Go.

## 8. Components

- **Decision**: shadcn/ui with Base UI: `button`, `card`, `field`, `input`, `alert`, `alert-dialog`, `badge` and `spinner`.
- **Rationale**: It is the decision of the maintainer. Tested: installation, lint and build pass. `Alert` already has `role="alert"`, and `Spinner` has `role="status"`.
- **Consequence**: Base UI uses `render`, and the examples with `asChild` are for Radix. The initialization adds a Google font, which the build downloads.
- **Alternatives considered**: Plain CSS, with fewer dependencies, but with the dialog and its accessibility written by hand.

## 9. Tests

- **Decision**: The test runner of Node.js, with a fake HTTP server and a time limit that the test can reduce.
- **Rationale**: No new dependency. Node.js 24 runs TypeScript directly. Tested: `import "server-only"` does not resolve outside Next.js, and a small setup file with `registerHooks` solves it.
- **Consequence**: The imports between tested files need the extension `.ts` and cannot use the alias `@/`. `tsconfig.json` needs `allowImportingTsExtensions`.
- **Alternatives considered**: Vitest, which would work and may be worth it when there are tests of components.
