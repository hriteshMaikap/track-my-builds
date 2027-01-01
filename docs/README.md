# How we work on track-my-builds

| Document | What it holds |
|---|---|
| [EPIC-1.md](EPIC-1.md) | What the MVP is, its rules, the acceptance test and epic-wide decisions |
| [data-model.md](data-model.md) | The database tables, their rules and the main queries |
| [mockups/index.html](mockups/index.html) | Clickable mockup of the main screens, with example figures. Open it in a browser |
| [go/F1-T3](go/F1-T3.md), [go/F1-T4-T5](go/F1-T4-T5.md) | Reading guides for the Go code, in order |
| [US-1](stories/US-1-run-a-project.md) | Run a project: plan, items, board |
| [US-2](stories/US-2-keep-the-record.md) | Keep the record: comments, decisions, blockers, effort, commits |
| [US-3](stories/US-3-see-the-numbers.md) | See the numbers: dashboards, burndown, acceptance test |

These files track the work until the tool can do it itself.

## Structure

**Project → Epic → Story → Feature → Task.** Feature numbers run across the whole epic (F1 to F11), so `F7-T3` always means one task.

## Tracking

- **Status:** `backlog` → `ready` → `in_progress` → `in_review` → `done`, or `dropped`.
- **Blocked is not a status.** Put the blocker's ID in the Blocker column and describe it under the feature.
- **Size** is how much work a task involves: S (one small change), M (several connected changes), L (consider splitting).
- **Effort** is the time actually spent, split into yours and the agent's, for example `me 40m, agent 10m`.
- A **feature** is `done` when its acceptance criteria are ticked and its code has been proofread.

## Learning Go: the proofread step

**On hold since 2027-01-01**, so the build can go ahead. The proofread tasks wait in the backlog, and their features stay `in_progress` until then.

Hritesh is new to Go, so every feature ends with a proofread task. It is part of the work, not an extra.

1. **Before the code:** Claude introduces the Go ideas this feature needs, compared with TypeScript where that helps.
2. **Code in small pieces:** each task is small enough to read in one sitting. We use the standard library where we can, so there is less to learn at once.
3. **Read it together:** Hritesh reads the code and asks questions. Anything unclear is rewritten more simply or explained.
4. **Change it:** Hritesh makes one small change without help, and the tests still pass.
5. **Write it down:** new ideas go in `docs/go-notes.md`, in Hritesh's words, checked by Claude.

A feature is not done while there is Go code in it that Hritesh can't explain.

## Templates

Decision numbers run across the whole project, wherever the decision is written.

**Decision:** `D1 · 2026-01-31 · what was decided (task)`, then *Why* and who said it, *Checked*, *Considered*, *Would change it*

**Blocker:** `B1 · F1-T2 · opened 2026-01-31 · what is stopping it · resolved: date and how`

**Comment:** `2026-01-31 · F1-T2 · name · comment`
