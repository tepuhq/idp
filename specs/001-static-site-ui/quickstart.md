# Quickstart: validating the interface

The detailed steps are in exercises 5 to 12 of the [stage 8 lab](../../docs/labs/stage-8.md). This is the short version, in PowerShell, from the repository root.

## Automatic checks

They need neither Docker, nor the backend, nor `TEPU_API_URL`:

```shell
npm --prefix frontend run lint
npm --prefix frontend test
npm --prefix frontend run build
```

Expected: all three pass.

## Start

One terminal for each process, after `. .\env.ps1`:

```shell
docker compose -f .\local\docker-compose.yaml up -d
go -C backend run ./cmd/tepu
npm --prefix frontend run dev
```

Open `http://127.0.0.1:3000`.

## Scenarios

| # | Do | Expected | Proves |
| - | -- | -------- | ------ |
| 1 | Create `demo` with the title `Hello`, and open the published site | The page of the site is `ready`, and the published page says `Hello` | SC-001, SC-002 |
| 2 | Open `/sites/demo` in a new window | The same state | SC-008 |
| 3 | Create `Bad_Name`, then a site without a name, then one with a title of only spaces | The message of Go each time, with the typed values kept. `aws s3 ls` shows nothing new | SC-003, SC-004 |
| 4 | Create `demo` again | It already exists, with the link | SC-003 |
| 5 | `aws s3api delete-bucket-website --bucket tepu-site-demo`, then reload the page | `incomplete`, with `website` missing and without the link | SC-005 |
| 6 | Create `demo` in the form | It is incomplete, with the link, and it stays incomplete | FR-025 |
| 7 | Resume it with another title | `ready`, and the published page still says `Hello` | SC-005 |
| 8 | `aws s3 mb s3://tepu-site-other`, then create `other` and open `/sites/other` | Not managed by Tepu, without actions | SC-003 |
| 9 | Stop Floci, and open `/sites/demo` | The state is unknown | SC-003, SC-007 |
| 10 | Stop the backend, and open `/sites/demo` | Tepu is not available. It never says that the site does not exist | SC-007 |
| 11 | With a temporary delay of 3 seconds in the backend, create `slow` and click several times | Only one `POST` in the log of the backend | SC-006 |
| 12 | With a temporary delay of 35 seconds, create `late` | After 30 seconds, the result is unknown. The page of the site shows the real state | SC-009 |
| 13 | Delete each site, cancelling once | Cancelling changes nothing. After deleting, `aws s3 ls` does not show the bucket | SC-001, SC-002 |
| 14 | Do 1 and 13 with only the keyboard | Everything can be reached, and the focus is visible | FR-024 |

- Scenarios 11 and 12: put the delay at the start of `createSite`, in `backend/internal/httpapi/sites.go`. Remove it afterward, and check with `git diff`.
- The unexpected error cannot be caused by hand. The tests of the API module cover its result, and its message is checked by pointing `TEPU_API_URL` to an address that answers something else, such as `http://localhost:4566`.

## Clean up

`aws s3 rb s3://tepu-site-other`, then stop the processes, as in the lab.
