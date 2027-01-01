# US-1: Run a project

| | |
|---|---|
| **Epic** | [The MVP](../EPIC-1.md) |
| **Status** | in_progress |
| **Pages** | `/`, `/p/:key`, `/p/:key/plan`, `/i/:id` |
| **Features** | 3, with 17 tasks |

## User story

> As a developer with several projects, I want to break each one into pieces and move them through clear stages, so I always know what I am building and what comes next.

## Outcomes

- [ ] I can add a project and break it into epics, stories, features and tasks.
- [ ] I can see every piece of work in the bucket for its status, and move it.
- [ ] I can tell what "finished" means for a feature before I start it.
- [ ] Everything is still there after a restart.
- [ ] I can explain the Go code behind all of it.

## Sample scenarios and ideal outputs

### A. First visit
**I do:** open the tool with nothing in it.
**Ideal output:** one line on what it is for, and one action: add a project. No empty charts.

### B. Entering a plan
**I do:** type the six tasks of a feature, one after another.
**Ideal output:** Enter saves a task and starts the next. I never leave the keyboard or open a form for each one.

### C. Finishing too early
**I do:** move a feature to done while two of its criteria are unticked.
**Ideal output:** it stays where it was, and I am told which two are left.

## Not in this story

- Comments, blockers, effort and commits (US-2)
- Charts and totals (US-3)

## Progress

| Feature | Needs | Status | Tasks done |
|---|---|---|---|
| F1 Add and see projects | none | in_progress | 6 / 7 |
| F2 Build the plan | F1 | in_progress | 5 / 6 |
| F3 Move work on a board | F2 | in_progress | 3 / 4 |

---

## F1: Add and see projects

**Goal:** the thinnest working version of the whole system: screen, Go program and database, in the agreed look.

**Acceptance criteria**
- [ ] One command starts the tool and opens it in the browser.
- [ ] I can add a project with a name and a unique key of 2 to 5 letters, such as `LOOM`. Description, repo folder and target date are optional.
- [ ] A duplicate key is refused with a clear message.
- [ ] Projects are listed on the landing page and survive a restart.
- [ ] I can archive a project and bring it back.
- [ ] The look matches the agreed mockups.

**The look**
- **Reading comes first:** near-white text on dark panels, 18px for most text and never under 16px. Nothing is drawn behind words.
- **Pinball** is the cabinet: dark, neon-edged, with the scoreboard, lamps and arched lanes.
- **Nokia** is an accent: blocky green progress and burndown, plus one LCD-green panel for the thing to do next.
- **Less at once:** three headline numbers per page. Details sit one click away.
- **Type:** Consolas for everything I read. A pixel font only for titles and big numbers, because it is hard to read when small.
- **Numbers** look like a pinball scoreboard. **Statuses** look like cabinet lamps, always with their name, never colour alone.
- **Motion** is short and rewards progress, such as a flash when a feature is delivered. It respects the computer's reduced-motion setting.
- It borrows the style only: no Nokia logos, fonts or sounds.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F1-T1 | Design the data model for the whole MVP | Tested on a temporary database and written in [data-model.md](../data-model.md) | M | | done | |
| F1-T2 | Mock up the main dashboard, project dashboard and item page: [mockup](../mockups/index.html) | Hritesh agrees the look and the layout | M | | done | |
| F1-T3 | Install Go and set up the project | One command starts a page saying it works | S | | done | |
| F1-T4 | Create the database and handle later changes to its structure | A new and an existing database both start correctly | M | | done | |
| F1-T5 | API to add, list, edit and archive projects | Tested, including duplicate and invalid keys | S | | done | |
| F1-T6 | Landing page with "Add project" | Scenario A works, and a new project appears without a reload | M | | done | |
| F1-T7 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** packages and modules, functions, structs, errors as values, a small web server, talking to a database.

**Decisions**

**D7 · 2026-12-26 · One table for epics, stories, features, tasks and bugs** (F1-T1)
- *Why:* they share nearly every field, so the board, history, comments and totals are written once. Proposed by Claude.
- *Considered:* a table for each type, which would need five versions of comments, effort and history.
- *Would change it:* the types growing very different fields.

**D8 · 2026-12-26 · Totals are calculated, never stored** (F1-T1)
- *Why:* a stored total can disagree with what is below it. Proposed by Claude.
- *Checked:* with 5,000 tasks and 30,000 events, the main dashboard query took 3 ms and the burndown 29 ms on this machine.
- *Would change it:* a dashboard that feels slow in real use.

**D9 · 2026-12-26 · Items are dropped, never deleted, and history can't be changed** (F1-T1)
- *Why:* deleting would quietly rewrite past numbers. Proposed by Claude.
- *Result:* a mistyped item is edited or dropped. Sample data gets its own database file, because it couldn't be removed from the real one.

**D10 · 2026-12-26 · A project's key and an item's type can't change** (F1-T1)
- *Why:* old commit messages contain the key, and changing a type would break the items below it. Proposed by Claude.
- *Considered:* keeping a list of old keys, which can be added later if needed.

**D13 · 2026-12-29 · `modernc.org/sqlite` connects Go to SQLite** (F1-T4)
- *Why:* it is written in Go, so building needs no C compiler on Windows. Proposed by Claude.
- *Considered:* `mattn/go-sqlite3`, widely used, but it needs a C compiler.
- *Cost:* the first build is slow, because it compiles all of SQLite. It took about 3 minutes here together with the tests.

**Blockers:** none

**Comments**
- 2026-12-26 · F1-T1 · Claude · Drafted 12 tables and ran 58 checks on a temporary SQLite database: valid and invalid parents, items across projects, fixed values, dates, blockers, effort, refreshing commits twice, protected history, and the dashboard, effort and burndown queries against answers worked out by hand. All passed. The burndown was tested with a task reopened, one dropped and one added midway.
- 2026-12-26 · F1-T1 · Hritesh · Accepted the data model, including D7 to D10.
- 2026-12-26 · F1-T2 · Claude · Built one clickable page with the three screens and the first visit. The pixel letters are drawn for this project, so there is no font to download or license. Checked in the browser at 1440 and 1280 wide: moving cards, refusing an unfinished feature, asking for effort, and totals and burndown following each change. Editing fields, raising a blocker and showing dropped items are not in the mockup.
- 2026-12-26 · F1-T2 · Hritesh · The green makes it very hard to read, and there is too much information. Try larger text, displayed better.
- 2026-12-26 · F1-T2 · Claude · Second version: larger text, dark panels, no texture behind words. The project page is split into Board and Progress tabs, cards show less, and recent activity is folded away.
- 2026-12-26 · F1-T2 · Hritesh · Accepted the second version.
- 2026-12-26 · F1-T3 · Claude · Installed Go 1.27.5 from go.dev (checksum verified). `go run .` starts the program, opens the browser and shows a React page that gets its answer from Go. It accepts connections from this computer only. Tested: 5 server checks, starting it twice, and the page when Go is not running. Only the Go standard library is used. Reading guide: [F1-T3](../go/F1-T3.md).
- 2026-12-29 · F1-T4 · Claude · The database is created on first start from numbered SQL files. Each file runs once, and a failed one leaves nothing behind. A database from a newer version is refused.
- 2026-12-29 · F1-T5 · Claude · Projects can be added, listed, edited, archived and brought back. Every change is written to the history. Requests from other websites are refused.
- 2026-12-29 · F1-T6 · Claude · The landing page in the accepted look, with add, edit and archive. The scoreboard shows only active projects for now, because effort, features and blockers can't be recorded yet. Checked in the browser at 1440 and 1280 wide. Reading guide: [F1-T4 and F1-T5](../go/F1-T4-T5.md).
- 2026-12-29 · F1-T4 to F1-T6 · Hritesh · Accepted.
- 2026-12-29 · F1-T3 · Hritesh · Accepted. Proofread started with the first guide.
- 2027-01-01 · F1-T7 · Hritesh · Learning is set aside for now, to focus on the build. The proofreads wait in the backlog.

---

## F2: Build the plan

**Goal:** turn an idea into epics, stories, features, tasks and bugs.

**Acceptance criteria**
- [ ] Items only go under a valid parent: epic → story → feature → task. A bug goes under the feature it broke.
- [ ] Each item gets the project's next ID, and IDs are never reused.
- [ ] I can add several items in a row using only the keyboard.
- [ ] An item has a title, description, status, priority, size and area tags. Epics, stories and features also have acceptance criteria. A task has a "done when".
- [ ] I can edit, reorder and move items. Dropping one keeps its history.
- [ ] Every change is recorded with who and when.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F2-T1 | API to create, edit, reorder and move items, with history | Tested, including invalid parents | M | | done | |
| F2-T2 | API for acceptance criteria | Can be added, ticked and removed | S | | done | |
| F2-T3 | Plan page as a tree, with fast entry | Scenario B works from start to finish | M | | done | |
| F2-T4 | Item page | Every field can be read and edited, and its link works after a refresh | M | | done | |
| F2-T5 | Load loomis US-1 as a sample project | One command opens it in its own database file, so it never mixes with my real numbers | S | | done | |
| F2-T6 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** methods, slices and maps, custom types for fixed values, database transactions, writing tests.

**Decisions**

**D11 · 2026-12-26 · Every project uses all the levels, at first** (F2-T1)
- *Why:* numbers then mean the same in every project. Proposed by Claude, agreed by Hritesh.
- *Would change it:* small projects feeling like too much typing.

**D14 · 2027-01-01 · Dropping an item drops the unfinished work inside it** (F2-T1)
- *Why:* otherwise its open tasks would keep counting as work to do. Finished work stays done, because it happened. Proposed by Claude.
- *Result:* the page asks first. Each item is brought back separately, from the top down.
- *Considered:* refusing until everything inside is finished or dropped, which means many clicks to abandon a feature.
- *Would change it:* dropping things by mistake often enough to need "bring back everything".

**D15 · 2027-01-01 · The sample project runs on its own port, 7411** (F2-T5)
- *Why:* it can be open beside the real one, and the address shows which is which. Proposed by Claude.

**Blockers:** none

**Comments**
- 2027-01-01 · F2-T1 · Claude · Items can be added, edited, reordered, moved and dropped, and every change is in the history. Tested with 12 kinds of invalid item. Status can be changed here too, because the item page needs it, so a feature with unmet criteria is already refused. F3-T1 covers the remaining status rules.
- 2027-01-01 · F2-T2 · Claude · Criteria can be added, ticked and removed. The text can't be edited: remove it and add it again. A finished feature can't get a new or unticked criterion.
- 2027-01-01 · F2-T3 · Claude · Scenario B works with the keyboard alone: Enter saves and starts the next item, Shift+Enter goes one level in. Checked in the browser at 1280 wide.
- 2027-01-01 · F2-T4 · Claude · Every field can be edited, and links work after a refresh. The history is recorded but not shown yet: that is F4-T2.
- 2027-01-01 · F2-T5 · Claude · `./start.sh -sample` opens loomis US-1 with its real statuses: 6 features and 29 tasks, 12 done. Its history starts on the day it is loaded, so the burndown examples in F10 need dates of their own.
- 2027-01-01 · F2-T1 to F2-T5 · Hritesh · Accepted.

---

## F3: Move work on a board

**Goal:** see work in buckets by status, and move it.

**Acceptance criteria**
- [ ] The project page has a bucket for each status. Dropped items are hidden until I ask for them.
- [ ] I can move an item by dragging, from a menu, or with the keyboard.
- [ ] A move that breaks a rule is refused with the reason, and the card goes back.
- [ ] I can switch the board between tasks, features and stories, and filter it by story or feature.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F3-T1 | API to change status, applying the rules | Tested for every rule in the epic that affects status | M | | done | |
| F3-T2 | Board with drag, menu and keyboard | Scenario C works from start to finish | M | | done | |
| F3-T3 | Switch level and filter | The chosen view survives a refresh | S | | done | |
| F3-T4 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** interfaces, keeping rules separate from the web and database code.

**Decisions**

**D16 · 2027-01-01 · Nothing moves on its own: the board suggests it** (F3-T1)
- *Why:* whether a feature or story is finished is a judgement, and the history should only hold moves someone made. Suggested in the plan, built by Claude.
- *Result:* when the last item inside something is finished, the board offers to move it to In review.
- *Would change it:* always saying yes.

**Blockers:** none

**Comments**
- 2027-01-01 · F3-T1 · Claude · The API from F2-T1 already changed status, so this task added tests for the rest: moving forwards, backwards and past a status, one event for each move, and nothing moving on its own. A feature can be done while tasks inside it are open, because the epic has no rule against it.
- 2027-01-01 · F3-T2 · Claude · Cards move by dragging, from a menu, or with [ and ]. Scenario C works: a feature dragged to Done too early goes back, and the board says what is left. Dropping asks first. Checked in the browser at 1280 wide. Cards can't be reordered here: the plan sets the order, and priority comes first.
- 2027-01-01 · F3-T3 · Claude · Tasks, features or stories, filtered by story or feature. The choice is kept in the address, so it survives a refresh and can be bookmarked. Bugs appear with the tasks.
- 2027-01-01 · F3-T1 to F3-T3 · Hritesh · Accepted.
- 2027-01-01 · F3-T2 · Hritesh · Pointing at a card made it grow and the board jitter.
- 2027-01-01 · F3-T2 · Claude · Fixed. Each card has a ⋯ button that opens its actions on top of the board, so cards never change size. Measured in the browser: nothing moves on hover, focus or with the menu open.
