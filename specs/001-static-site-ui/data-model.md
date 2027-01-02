# Data Model: Static Site Self-Service Interface

The interface stores nothing. These are the values that pass through it. The fields of the API are defined in the [static site workflow](../../docs/specs/static-site.md#api).

## Template

| Field | Notes |
| ----- | ----- |
| `id` | `static-site`, the only one |
| `name`, `description` | Text shown on the screen |

Fixed in the code of the interface.

## Site

| Field | Notes |
| ----- | ----- |
| `name` | Identifies the site and its page, `/sites/<name>` |
| `status` | `ready` or `incomplete` |
| `steps` | List of `Step`, in the order of the API |
| `url` | Only when `status` is `ready` |

The title is not a field: it is sent, and never read.

## Step

| Field | Notes |
| ----- | ----- |
| `name` | `bucket`, `index` or `website` |
| `done` | True or false |

The interface gives each step a readable label. An unknown name is shown as it came, so that a new step in the API does not break the screen.

## TepuError

| Field | Notes |
| ----- | ----- |
| `kind` | One of the kinds in [api-module.md](./contracts/api-module.md#error-kinds) |
| `message` | Only in `invalid`: the text from Go |
| `step` | Only in `step-failed` |

## State of the page of a site

| State | Actions | Leads to |
| ----- | ------- | -------- |
| Ready | Open the site, delete | Deleted |
| Incomplete | Resume, delete | Ready, incomplete or deleted |
| Does not exist | Create | |
| Not managed by Tepu | None | |
| Unknown | Try again | Any other |
| Deleted | Create another | |

`Deleted` exists only on the screen, after a deletion. After a reload, the site does not exist.
