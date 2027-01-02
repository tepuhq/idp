# Contract: screens

What each screen shows for each result of the [API module](./api-module.md). The texts are in English and can change in the implementation, but each one must say what happened and what to do next. No two kinds have the same text.

## `/`: create

- The template, already selected because it is the only one, and the form with name and title.
- While waiting: the form is disabled, and the button and a status message say that the site is being created.

| Result | What it says | Next action |
| ------ | ------------ | ----------- |
| Site | | Goes to `/sites/<name>` |
| `invalid` | The message of Go | Correct and send again |
| `already-ready` | The site already exists | Link to its page |
| `already-incomplete` | The site exists and is incomplete. Nothing was changed | Link to its page, to resume or delete it |
| `not-managed` | The name is used by something that Tepu did not create | Choose another name |
| `step-failed` | The step that failed | Link to the page of the site, to see what was done |
| `state-unknown` | The state could not be read, and the creation was not sent | Try again |
| `result-unknown` | The creation was sent, but its result is unknown | Open the page of the site before trying again |
| `unavailable` | Tepu is not available, and nothing was sent | Check that Tepu is running, and try again |
| `unexpected` | Something unexpected happened in Tepu | Open the page of the site, and look at the log |

`not-found` is not possible here. After every error, the name and the title stay in the form.

## `/sites/[name]`: inspect

| Result | What it shows | Actions |
| ------ | ------------- | ------- |
| Site `ready` | Status, steps, and the link to the published site | Delete |
| Site `incomplete` | Status, steps done and missing, without the link and without guessing the cause | Resume, delete |
| `invalid` | The message of Go | Create a site |
| `not-found` | The site does not exist | Create a site |
| `not-managed` | Something with this name exists, but Tepu does not manage it | None |
| `state-unknown`, `unavailable`, `unexpected` | The reason, and that the state of the site is unknown | Try again |

- While reading, a loading message.
- Status and steps use text, not only color or icons.
- The name in the address is shown as text, never as HTML.

## `/sites/[name]`: delete

- A dialog names the site and says that the deletion cannot be undone, with the options to cancel and to delete.
- While waiting: both actions of the page are disabled, and a status message says that the site is being deleted.

| Result | What it shows |
| ------ | ------------- |
| Deleted | The site is gone. Replaces the whole content, with a link to create another |
| `not-found` | The site no longer exists. Same presentation as deleted, not as an error |
| `not-managed` | Tepu does not manage it. The actions are removed |
| `step-failed` | The step that failed, and that the deletion can be requested again |
| `result-unknown` | The result is unknown. Reload the page before trying again |
| `unavailable` | Nothing was sent. Try again |
| `unexpected` | Something unexpected happened. Reload the page, and look at the log |

## `/sites/[name]`: resume

- Only for an incomplete site. Asks for the title, and explains that it is used only if the page was not published yet.
- While waiting: both actions of the page are disabled, and a status message says that the creation is being resumed.

| Result | What it shows |
| ------ | ------------- |
| Site | The new state |
| `invalid` | The message of Go |
| `already-ready` | The site is already complete, with its current state |
| `not-managed` | Tepu does not manage it. The actions are removed |
| `step-failed` | The step that failed, the current steps, and that it can be resumed again |
| `result-unknown` | The result is unknown. Reload the page before trying again |
| `unavailable` | Nothing was sent. Try again |
| `unexpected` | Something unexpected happened. Reload the page, and look at the log |

After every error, the title stays in the form.

## All screens

- Every input has a visible label, and everything works with only the keyboard.
- Errors use `role="alert"`, and progress uses `role="status"`.
- The form does not use `required`, `pattern` or `maxlength`, so that Go answers every validation.
