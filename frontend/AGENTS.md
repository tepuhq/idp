<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->

# Frontend

Next.js interface of Tepu. What each screen shows is in the [contract of the screens](../specs/001-static-site-ui/contracts/screens.md), and the results of the API module are in [its contract](../specs/001-static-site-ui/contracts/api-module.md).

The blocks above belong to Next.js, which writes them again. Write the rules of Tepu only below them.

## Commands

From the root of the repository:

```shell
npm --prefix frontend run lint
npm --prefix frontend test
npm --prefix frontend run build
```

They need neither Docker, nor the backend, nor `TEPU_API_URL`. GitHub Actions runs all three. `next build` does not run the linter.

## Boundaries

- Only `src/lib/tepu.ts` calls the Go API, and only on the server. Never use the prefix `NEXT_PUBLIC_` for its address
- Validation stays in Go. Do not use `required`, `pattern` or `maxLength`, and do not add a schema library
- `tepu.ts` returns the expected errors as values, never throws them. Only the code `not_found` means that a site does not exist
- "Unknown" is not "failed". After a lost connection or the time limit, never say that nothing was changed
- Each kind of error has its own text and next action, in `src/components/error-message.tsx`

## Next.js in this project

- `cacheComponents` is enabled. Read `params` and the site inside `<Suspense>`, after `await connection()`, and never with `"use cache"`
- A page that was left stays hidden in the document, with its state. Use `useId` for every `id` in a form, and `bfcacheId` as `key` to start again in a new visit
- Call Server Actions inside `try/catch`, with `unstable_rethrow` first, so that `redirect` still works. If the server does not answer, show the result as unknown and keep what was typed
- Block a second submission with a ref. The pending state of React arrives too late for a double click
- Call `refresh` after a resume only after a success, `already-ready` or `step-failed`. Do not call it after a deletion

## Components

- `src/components/ui/` comes from shadcn/ui. Keep it as generated, and add a component only when a screen needs it
- They use Base UI, not Radix: use `render`, not `asChild`. For a link that looks like a button, use `Link` with `buttonVariants`
- Every input has a visible label, and everything works with only the keyboard. Errors use `role="alert"`, and progress uses `role="status"`, in an element that is visible before the message arrives

## Tests

- The tests of `tepu.ts` use the test runner of Node.js and a fake HTTP server
- Files imported by the tests use relative imports with the extension `.ts`, not the alias `@/`
