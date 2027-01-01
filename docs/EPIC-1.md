# Epic 1: the MVP

| | |
|---|---|
| **Project** | track-my-builds |
| **Status** | in_progress |
| **Contents** | 3 stories, 11 features, 49 tasks |
| **Finished when** | Hritesh signs off the acceptance test below |

> As a developer building several projects in my spare time, I want one place to plan them, record what happens and see where my effort goes, so I can build with a process instead of only texting an agent.

It runs on one computer, for one person. It is not an AI application: it never calls a model.

## Stories, in build order

| Story | What I can do afterwards | Features | Tasks | Status |
|---|---|---|---|---|
| [US-1 Run a project](stories/US-1-run-a-project.md) | Add projects, break them down, move work across a board | F1–F3 | 17 | in_progress |
| [US-2 Keep the record](stories/US-2-keep-the-record.md) | Log comments, decisions, blockers and effort, and link commits | F4–F7 | 16 | in_progress |
| [US-3 See the numbers](stories/US-3-see-the-numbers.md) | See all projects at a glance, and each one's burndown | F8–F11 | 16 | in_progress |

## Screens

| Screen | Purpose |
|---|---|
| **Main dashboard** `/` | All projects: effort spent, features delivered, blockers, what to pick up next |
| **Project dashboard** `/p/LOOM` | One project: its numbers, burndown and board |
| **Plan** `/p/LOOM/plan` | The project's epics, stories, features, tasks and bugs as a tree |
| **Item** `/i/LOOM-12` | One item: details, criteria, comments, decisions, blockers, effort, commits, history |

## Rules the tool enforces

1. Every change is kept in a history that is never edited, with who made it and when. The burndown depends on this.
2. Blocked is not a status. An item is blocked while it has an open blocker, and can't be done until it is resolved.
3. A feature can't be done until its acceptance criteria are met.
4. Totals are always calculated from the items below. They are never typed in.
5. IDs such as `LOOM-12` are never reused.

## Fixed values

| Field | Values |
|---|---|
| Item type | epic, story, feature, task, bug |
| Status | backlog, ready, in_progress, in_review, done, dropped |
| Priority | urgent, high, medium, low |
| Size | S, M, L |
| Bug severity | critical, major, minor |
| Blocker kind | decision, dependency, technical, external, time |
| Who | me, agent |
| Area tag | ui, backend, database, testing, docs, tooling (can be extended) |

## Acceptance test (UAT)

Hritesh runs this by hand, using this project's own plan as the data. The MVP passes when every line does.

| # | I do | It passes when | Result |
|---|---|---|---|
| 1 | Start the tool with one command | The main dashboard opens | |
| 2 | Add track-my-builds and enter US-1 with its features and tasks | The plan matches the document, and entering it wasn't a chore | |
| 3 | Move a task from backlog to done on the board | The board, both dashboards and the history agree | |
| 4 | Log effort on that task | It takes under 10 seconds, and the totals above it change | |
| 5 | Add a comment and a decision, then find the decision a day later | I find it without remembering which item it was on | |
| 6 | Raise a blocker, then resolve it | It shows on both dashboards while open; the time blocked is recorded | |
| 7 | Commit with an item's ID in the message | The commit appears on that item and opens on GitHub once pushed | |
| 8 | Compare three dashboard numbers with a count by hand | All three match | |
| 9 | Read the burndown | I can say whether the project is ahead or behind, and why the line moved | |
| 10 | Restart, then restore a backup | Nothing is lost | |
| 11 | Use it for one week of real work | I would rather keep it than go back to these documents | |

### Rehearsal

Claude went through the test on 2027-01-01 with a throwaway copy, to find failures early. It entered this whole plan: 3 stories, 11 features, 49 tasks and 51 criteria. **It doesn't count as the test.** No failures were found.

| # | Rehearsed | Left for Hritesh |
|---|---|---|
| 1–4 | They work. The totals changed on the feature, the story and both dashboards | Whether entering the plan is a chore, and whether logging takes under 10 seconds |
| 5 | The decision is found without knowing its item | Finding it a day later |
| 6 | It works, and both times are recorded | |
| 7 | A commit with an ID was linked, and the pushed commits of this project have links to GitHub | |
| 8 | Features, tasks left and time match a count | Counting by hand |
| 9 | Only the first day, which has no chart yet | Reading the chart, from the second day |
| 10 | The plan, decisions, history and numbers were the same after a restart, and after a restore | |
| 11 | | A week of real work |

## After the MVP

1. **MCP connection**, so a coding agent can read and update the plan. It starts only after the acceptance test passes.
2. **Automatic capture** of agent sessions, time and tokens.
3. Later, perhaps: a public stats page and two-way GitHub sync.

Not planned: several users, sign-in, sprints.

## Decisions

**D1 · 2026-12-26 · SQLite is the database**
- *Why:* one user on one computer, and nothing to install or keep running. Proposed by Claude, agreed by Hritesh.
- *Result:* the file lives in `~/.track-my-builds/`, outside OneDrive, because syncing a database while it is in use can corrupt it.
- *Would change it:* hosting the tool for other people.

**D2 · 2026-12-26 · Go for the backend, React and TypeScript for the screens**
- *Why (Hritesh):* wants to use Go, and is happy to learn it and proofread every feature.
- *Checked:* Go is not on this machine's PATH, so F1 includes installing it.
- *Considered:* C (much more work for no gain here); TypeScript throughout (faster to build, but nothing new learned).
- *Would change it:* proofreading becomes the thing that stops us delivering.

**D3 · 2026-12-26 · MCP comes after the acceptance test**
- *Why (Hritesh):* the tool must first work for managing projects by hand.
- *Result:* effort is typed in during the MVP, so logging it has to be very quick (F6).

**D4 · 2026-12-26 · loomis is sample data, not a deliverable**
- *Why (Hritesh):* it is a prototype to check that everything works.
- *Result:* its US-1 plan is used as the sample project. Nothing in this epic depends on loomis being finished.

**D5 · 2026-12-26 · Stories contain features**
- *Why:* it matches the loomis documents. Claude's first draft had it the other way round.

**D6 · 2026-12-26 · The look: pixels, Consolas, early-2000s Nokia, retro-futuristic pinball**
- *Why (Hritesh):* this is the character the tool should have.
- *Result:* described in [F1](stories/US-1-run-a-project.md#f1-add-and-see-projects), with mockups agreed before any screen is built.
