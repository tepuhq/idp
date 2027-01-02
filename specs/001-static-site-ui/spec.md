# Feature Specification: Static Site Self-Service Interface

**Feature Branch**: `jpgomesr/stage-8`

**Created**: 2027-01-02

**Status**: Draft

**Input**: User description: "A developer creates and manages a static site through a web interface, without calling the API directly." The journey, decisions, errors, constraints and scope given with it are in the sections below.

The behavior of the sites, including validation rules, states, steps and errors, is defined in the [static site workflow](../../docs/specs/static-site.md). This document describes only what the developer sees and does. If they differ about that behavior, the workflow document is right.

## Clarifications

### Session 2027-01-02

- Q: What should the screen do when the creation form is used with the name of a site that exists and is incomplete? → A: Do not continue the creation. Say that the site exists and is incomplete, and offer the link to its page, where it can be resumed or deleted.
- Q: How long should the screen wait for a creation, resume or deletion before saying that the result is unknown? → A: 30 seconds.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create a site (Priority: P1)

A developer opens Tepu, selects the static site template, enters a name and a title, and sends them. While Tepu works, the screen shows that the creation is in progress. When it ends, the developer is taken to the page of the new site.

**Why this priority**: Without creation there is nothing to inspect, delete or resume. It is the smallest part that gives value alone.

**Independent Test**: Create a site through the interface and check, outside of it, that the site exists with the title that was sent.

**Acceptance Scenarios**:

1. **Given** no site named `demo`, **When** the developer selects the template and sends the name `demo` and the title `Hello`, **Then** the site is created and the developer is taken to the address of its page.
2. **Given** a creation in progress, **When** the developer tries to send it again, **Then** no second request is sent, and the screen shows that the first one is in progress.
3. **Given** the form, **When** the developer sends an invalid name or title, **Then** the screen shows which rule was broken, keeps both values, and nothing is created.
4. **Given** a ready site named `demo`, **When** the developer tries to create `demo` again, **Then** the screen says that it already exists, offers a way to open its page, and keeps what was typed.
5. **Given** a name used by something that Tepu did not create, **When** the developer sends that name, **Then** the screen says that the name is not available and asks for another one, and nothing is changed.
6. **Given** a step that fails during the creation, **When** the request ends, **Then** the screen names the step, keeps what was typed, and offers the page of the site, where the creation can be resumed if something was created.
7. **Given** an incomplete site named `demo`, **When** the developer sends the name `demo` in the creation form, **Then** the screen says that the site exists and is incomplete, offers the link to its page, keeps what was typed, and nothing is changed.

---

### User Story 2 - Inspect a site (Priority: P2)

A developer opens the page of a site, directly after creating it or later with its saved address. The page shows if the site is ready, which steps are done, which are missing, and the address of the published site when it is ready.

**Why this priority**: The developer needs to know if the creation worked and where the site is.

**Independent Test**: With sites prepared outside the interface, one ready and one incomplete, open the page of each and compare it with their real state.

**Acceptance Scenarios**:

1. **Given** a ready site, **When** the developer opens its page, **Then** it shows the ready status, every step done, and a link that opens the published site.
2. **Given** an incomplete site, **When** the developer opens its page, **Then** it shows the incomplete status, which steps are done and which are missing, and no link to the published site.
3. **Given** a name without a site, **When** the developer opens the address of its page, **Then** the screen says that the site does not exist and offers the creation.
4. **Given** a name used by something that Tepu did not create, **When** the developer opens the address of its page, **Then** the screen explains that Tepu does not manage it and offers no action on it.
5. **Given** that Tepu is unavailable, **When** the developer opens the page of any site, **Then** the screen says that Tepu is unavailable and that the state of the site is unknown, and offers to try again.
6. **Given** a site that changed outside the interface, **When** the developer reloads its page, **Then** it shows the current state.

---

### User Story 3 - Delete a site (Priority: P3)

A developer deletes a site that is no longer needed. Tepu asks for a confirmation, because the deletion cannot be undone, and then shows that the site is gone.

**Why this priority**: It closes the lifecycle and prevents forgotten resources, but it needs an existing site.

**Independent Test**: With a site prepared outside the interface, delete it through its page and check, outside of it, that nothing is left.

**Acceptance Scenarios**:

1. **Given** a ready or incomplete site, **When** the developer requests the deletion and confirms it, **Then** the site is deleted and the screen says that it is gone.
2. **Given** the confirmation, **When** the developer cancels it, **Then** nothing is deleted and the page stays the same.
3. **Given** the confirmation, **When** the developer reads it, **Then** it names the site and says that the deletion cannot be undone.
4. **Given** a deletion in progress, **When** the developer tries to request it again, **Then** no second request is sent, and the screen shows that the first one is in progress.
5. **Given** a site already deleted in another window, **When** the developer confirms the deletion, **Then** the screen says that the site no longer exists, and does not present this as a failure to solve.
6. **Given** a step that fails during the deletion, **When** the request ends, **Then** the screen names the step and says that the deletion can be requested again.

---

### User Story 4 - Resume an incomplete site (Priority: P4)

A developer finds a site incomplete and wants to finish its creation. The developer enters the title again and resumes it on the page of the site, without repeating what is already done.

**Why this priority**: It is the recovery from a failure. It is less common, and deleting and creating again is an alternative.

**Independent Test**: Make a ready site incomplete from outside the interface, resume it through its page, and check that it is ready again.

**Acceptance Scenarios**:

1. **Given** an incomplete site, **When** the developer opens its page, **Then** it offers both resuming and deleting, without saying if the site was being created or deleted.
2. **Given** an incomplete site, **When** the developer is about to resume it, **Then** the screen asks for the title and explains that it is used only if the page was not published yet.
3. **Given** an incomplete site without a published page, **When** the developer resumes it with a title, **Then** the site becomes ready and its page has that title.
4. **Given** an incomplete site with a published page, **When** the developer resumes it with another title, **Then** the site becomes ready and its page keeps the previous title.
5. **Given** an incomplete site, **When** resuming fails again in a step, **Then** the screen names the step, shows the current steps, keeps the title that was typed, and lets the developer try again.

---

### Edge Cases

- **The creation failed before anything was created**: the page of the site says that it does not exist and offers the creation. Sending the form again is also possible.
- **The state of the site cannot be read before a creation**: the creation is not sent, because the site could be incomplete. The screen says that the state is unknown and offers to try again.
- **Tepu becomes unavailable while a request runs, or does not answer in 30 seconds**: the result is unknown. The screen says so and recommends opening the page of the site before trying again, without saying that the request failed or that nothing was changed.
- **The page is opened while the site is still being created or deleted**: it shows the state of that moment, which can be incomplete. Tepu cannot tell that another request is running.
- **The site became ready before the resume was sent**: the screen says that it is already complete and shows its current state.
- **The site was deleted before the resume was sent**: the workflow creates it again with the title that was sent.
- **The address contains a name that is not valid**: the screen shows the broken rule and offers the creation, and does not say that a site with that name could exist.
- **The state of the site cannot be read**: Tepu answers, but the reading fails. The screen says that the state is unknown and offers to try again. It does not say that the site does not exist.
- **The title contains HTML**: it appears as plain text wherever the interface shows it.

## Requirements *(mandatory)*

### Functional Requirements

**Creation**

- **FR-001**: The interface MUST present the available templates and let the developer select one. There is exactly one: static site.
- **FR-002**: The interface MUST let the developer send a name and a title to create a site from the selected template.
- **FR-003**: After a successful creation, the interface MUST take the developer to the page of the site.
- **FR-025**: The creation form MUST NOT resume an incomplete site. It MUST say that the site exists and is incomplete, and offer the link to its page, which is the only place to resume it.

**Inspection**

- **FR-004**: Each site MUST have a page with its own stable address, based on its name, that can be saved and opened later.
- **FR-005**: The page MUST show the status of the site and every step, each one marked as done or missing.
- **FR-006**: The page MUST show the link to the published site only when the site is ready.
- **FR-007**: The page MUST show the state read when it is opened or reloaded, never one saved from before.

**Deletion**

- **FR-008**: The interface MUST let the developer delete a ready or an incomplete site.
- **FR-009**: The interface MUST ask for a confirmation that names the site and says that the deletion cannot be undone.
- **FR-010**: After a deletion, the interface MUST say that the site is gone and offer no action on it.

**Resuming**

- **FR-011**: The page of an incomplete site MUST offer both resuming and deleting, and MUST NOT state why the site is incomplete.
- **FR-012**: Resuming MUST ask for the title, and explain that it is used only if the page was not published yet.
- **FR-013**: After resuming, the page MUST show the new state of the site.

**Progress and failures**

- **FR-014**: While a creation, deletion or resume runs, the interface MUST show that it is in progress and MUST prevent sending it again.
- **FR-026**: The interface MUST wait at most 30 seconds for a creation, deletion or resume. After that, it MUST say that the result is unknown, recommend opening the page of the site, and allow sending again. What was already done is kept.
- **FR-015**: The steps MUST be shown when the request ends. The interface MUST NOT show an estimated or simulated progress.
- **FR-016**: Every failure MUST say what happened and what the developer can do next.
- **FR-017**: After a failure, the interface MUST keep everything that the developer typed.
- **FR-018**: The interface MUST distinguish these situations: invalid name or title, site that already exists and is ready, site that already exists and is incomplete, site that does not exist, name not managed by Tepu, step that failed, unexpected error in Tepu, Tepu unavailable, and result unknown.
- **FR-019**: When Tepu is unavailable or the state cannot be read, the interface MUST say that the state is unknown, and MUST NOT say that the site does not exist.
- **FR-020**: When a step fails, the interface MUST name the step.
- **FR-021**: The interface MUST NOT offer any action on something that Tepu does not manage.
- **FR-022**: The interface MUST NOT show internal details of a failure, such as the original error.

**Rules and use**

- **FR-023**: The validation rules MUST stay in the existing workflow. The interface MUST show the errors it returns and MUST NOT define rules of its own.
- **FR-024**: The whole journey MUST be usable with only the keyboard, every input MUST have a visible label, and messages of progress and failure MUST be announced by screen readers.

### Key Entities

- **Template**: what the developer chooses to create. It has a name and a description. There is only one, and it is fixed.
- **Site**: has a name, a status (ready or incomplete), its steps and, when it is ready, the address where it is published. Its title is sent at creation and cannot be read afterward.
- **Step**: a part of the creation of a site. It has a name and is either done or missing.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A developer creates a site, opens the published page, and deletes the site using only the interface.
- **SC-002**: After a creation, the published page shows the title that was sent. After a deletion, a check outside the interface finds nothing left of that site.
- **SC-003**: Each situation of FR-018 shows a different message, with a next action. All of them can be caused by hand, except the unexpected error, which is checked with a simulated answer.
- **SC-004**: After an invalid request, a check outside the interface finds nothing created.
- **SC-005**: A site made incomplete from outside is shown with the right missing step, and becomes ready after a single resume.
- **SC-006**: Repeated attempts to send during a slow request result in only one request.
- **SC-007**: With Tepu stopped, the page of an existing site never says that the site does not exist.
- **SC-008**: The address of the page of a site, opened in a new browser window, shows the same state.
- **SC-009**: With a creation made slower than 30 seconds, the screen stops waiting at 30 seconds, says that the result is unknown, and the page of the site shows its real state.

## Assumptions

**Scope**

- Out of scope: authentication, updating a site, more than one template, notifications, a database and background workers.
- Listing sites and resuming without the title are also out of scope. They are planned in [Improvements after stage 8](../../docs/learning-roadmap.md#improvements-after-stage-8).
- The existing workflow does not change in this feature.

**Dependencies**

- The static site workflow of stage 7 is available and behaves as its document describes.

**Decided here, because the description did not say**

- The interface is in English, like the messages of the workflow and the rest of the project.
- In this feature, only one developer uses the interface, on the same machine where Tepu runs. Simultaneous changes to the same site are not coordinated, which is a known limit of the workflow. Support for more developers needs its own spec, and is planned in [Improvements after stage 8](../../docs/learning-roadmap.md#improvements-after-stage-8).
- The page of a site does not update itself. The developer reloads it to see changes made elsewhere.
- The confirmation of the deletion is a simple confirm or cancel. The developer does not have to type the name of the site.
- The page of a site does not show its title, because the workflow does not return it.
- The basic accessibility of FR-024 is included, although the description did not ask for it.
