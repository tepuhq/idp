# Contract: API module

`frontend/src/lib/tepu.ts` is the only module that calls the Go API. The requests, answers and error codes of that API are in the [static site workflow](../../../docs/specs/static-site.md#api), and are not repeated here.

## Operations

| Operation | Receives | Returns | Requests |
| --------- | -------- | ------- | -------- |
| `getSite` | name | Site or error | `GET` |
| `createSite` | name, title | Site or error | `GET`, and `POST` only after `not_found` |
| `resumeSite` | name, title | Site or error | `POST` |
| `deleteSite` | name | Nothing or error | `DELETE` |

- The result says if it worked, and has either the value or a `TepuError`. Expected errors are never thrown.
- The name is encoded before it enters the address of a request.
- `createSite` sends only the `POST` when the name is empty, `.` or `..`, because it cannot be part of an address.
- Each operation takes at most 30 seconds, including both requests of `createSite`. Tests can reduce this limit.
- The module reads `TEPU_API_URL` when it is called, not when it is loaded. Without it, the result is `unavailable`.
- The original error goes to the log of the Next.js server, with the operation and the name of the site.

## Error kinds

| `kind` | When |
| ------ | ---- |
| `invalid` | `invalid_request`. Has the message of Go |
| `not-found` | `not_found` |
| `already-ready` | `already_exists`, or `createSite` found a ready site |
| `already-incomplete` | `createSite` found an incomplete site. Nothing was sent |
| `not-managed` | `not_managed` |
| `step-failed` | `step_failed`, except `inspect`. Has the step |
| `state-unknown` | The state could not be read: `inspect` failed, the connection was lost, or the time limit passed, before any change was sent |
| `result-unknown` | The same causes, after a change was sent |
| `unavailable` | The connection was refused, so nothing was sent |
| `unexpected` | `internal_error`, an unknown code, or an answer that is not the expected JSON |

- An HTTP status without the expected JSON is never `not-found`.
- If the `GET` of `createSite` fails, its error is returned and the `POST` is not sent.

## Tests

With a fake HTTP server, each row of the table above, and also:

- `createSite` sends no `POST` for a ready, incomplete, not managed or unreadable site.
- `createSite` with an empty name sends one `POST` and returns `invalid`.
- A 404 in plain text is `unexpected`.
- A refused connection is `unavailable`, in a read and in a change.
- The time limit is `state-unknown` in a read and `result-unknown` in a change.
- A name with special characters arrives encoded.
