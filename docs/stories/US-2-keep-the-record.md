# US-2: Keep the record

| | |
|---|---|
| **Epic** | [The MVP](../EPIC-1.md) |
| **Status** | in_progress |
| **Pages** | `/i/:id`, `/p/:key` |
| **Features** | 4, with 16 tasks |

## User story

> As a developer who comes back to a project after days away, I want the reasons, problems, time and commits kept next to the work, so I don't have to rebuild the story from memory or old chats.

## Outcomes

- [ ] I can find why something was decided without searching a chat.
- [ ] I can see what is stuck, why, and for how long.
- [ ] I know how much of my time and the agent's went into any piece of work.
- [ ] I can go from an item to its commits, and from a commit to its item.

## Sample scenarios and ideal outputs

### A. Coming back after a week
**I do:** open the item I was working on.
**Ideal output:** the latest comments, decisions, effort and commits in one timeline, newest first.

### B. Finishing a task
**I do:** move a task to done.
**Ideal output:** a small prompt asks how long it took. I type `45m`, press Enter, and it is gone. I can also skip it.

### C. A commit without an ID
**I do:** commit "fix typo".
**Ideal output:** it appears under "Not linked" in the project, and I can attach it to an item in two clicks.

## Not in this story

- Measuring time automatically
- Creating or changing anything on GitHub

## Progress

| Feature | Needs | Status | Tasks done |
|---|---|---|---|
| F4 Comments and decisions | F2 | in_progress | 3 / 4 |
| F5 Blockers | F3 | in_progress | 2 / 3 |
| F6 Effort | F3 | in_progress | 3 / 4 |
| F7 Commits | F2 | in_progress | 4 / 5 |

---

## F4: Comments and decisions

**Goal:** keep the thinking next to the work.

**Acceptance criteria**
- [ ] I can add a dated comment to any item, by me or on behalf of the agent.
- [ ] A decision records what was chosen and why. What was checked, considered and would change it are optional.
- [ ] All of a project's decisions can be listed and searched in one place.
- [ ] A replaced decision stays visible and points to the new one.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F4-T1 | API for comments and decisions | Tested, including replacing a decision | S | | done | |
| F4-T2 | Timeline on the item page | Comments, decisions and history appear in one order | M | | done | |
| F4-T3 | Decision list for the project | A decision can be found by a word in it | S | | done | |
| F4-T4 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** optional values, combining results from several queries.

**Decisions**

**D17 · 2027-01-01 · Editing a decision corrects it, replacing it changes it** (F4-T1)
- *Why:* fixing a typo shouldn't need a new decision, and changing your mind shouldn't hide what you thought before. Proposed by Claude.
- *Result:* nothing stops an edit from changing the meaning, but the old wording stays in the history. Comments work the same way. Neither can be deleted.
- *Would change it:* edits being used to change decisions quietly.

**Blockers:** none

**Comments**
- 2027-01-01 · F4-T1 · Claude · Comments and decisions can be added and edited, by me or the agent. A decision can only be replaced once: after that, replace the newer one. No database change was needed.
- 2027-01-01 · F4-T2 · Claude · Comments, decisions and history are in one list, newest first, 12 at a time. Changes can be hidden. Later edits to a comment or decision are saved in the history, but the page only marks an edited comment as "edited". Checked in the browser at 1280 and 400 wide.
- 2027-01-01 · F4-T3 · Claude · A Decisions tab on each project. It finds words in any part of a decision, a number such as D3, or an item's ID. The search is kept in the address.
- 2027-01-01 · F4-T1 to F4-T3 · Hritesh · Accepted.

---

## F5: Blockers

**Goal:** know what is stuck, why, and what it cost.

**Acceptance criteria**
- [ ] I can raise a blocker on any item, with a kind and a reason. It can point to the item that causes it.
- [ ] A blocked item is marked wherever it appears, and keeps its status.
- [ ] Resolving one records how and when. The time it was open is calculated.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F5-T1 | API to raise and resolve blockers | Tested, including several on one item | S | | done | |
| F5-T2 | Raise, show and resolve on the item page and board | A blocked card is obvious without opening it | S | | done | |
| F5-T3 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** dates and durations.

**Decisions**

**D18 · 2027-01-01 · An item can't be done while it has an open blocker** (F5-T1)
- *Why:* finished work that is still stuck makes no sense, and resolving it records what it took. Suggested in the plan, built by Claude.
- *Result:* every other move is allowed. Only the item's own blockers count, not those inside it. Finished or dropped work can't be blocked.
- *Would change it:* resolving blockers only to get past the rule.

**D19 · 2027-01-01 · Dropping an item resolves its blockers** (F5-T1)
- *Why:* otherwise its blockers would stay open, and the time blocked would grow for ever. Proposed by Claude.
- *Result:* each is recorded as "LOOM-12 was dropped." Bringing the item back doesn't open them again.
- *Would change it:* often bringing back items that are still blocked.

**Blockers:** none

**Comments**
- 2027-01-01 · F5-T1 · Claude · Blockers can be raised and resolved, several on one item. The cause can be an item in any project. The time open is calculated, never stored. A blocker's text can't be edited yet: resolve it and raise it again. No database change was needed.
- 2027-01-01 · F5-T2 · Claude · Red marks on the board, the plan, the item page and its "Inside" list. A feature or story says how many are blocked inside it. B and R on the board block and resolve. The board resolves the oldest blocker first; the item page can resolve any. Checked in the browser at 1280 wide, and the item page at 400 wide too.
- 2027-01-01 · F5-T1 and F5-T2 · Hritesh · Accepted.

---

## F6: Effort

**Goal:** record time so easily that I actually do it.

**Acceptance criteria**
- [ ] Logging effort takes under 10 seconds: `45m` or `1h 30m`, me or agent, today by default.
- [ ] Moving a task to done asks for effort if none is logged. I can skip it.
- [ ] Effort can go on tasks and bugs. Features, stories, epics and projects show the total from below.
- [ ] My time and the agent's are always shown separately.
- [ ] I can correct an entry, and the history shows that I did.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F6-T1 | API to log and correct effort | Tested, including odd input such as `90` or `1.5h` | S | | done | |
| F6-T2 | Quick entry on the item, card and when finishing | Scenario B works from start to finish | S | | done | |
| F6-T3 | Totals for everything above a task | Totals match a count by hand on the sample project | S | | done | |
| F6-T4 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** reading text into values, table-driven tests.

**Decisions**

**D20 · 2027-01-01 · A number alone is minutes, and one entry is a day at most** (F6-T1)
- *Why:* `90` is quick to type and can hardly mean hours. Anything over 24 hours is a typing mistake. Proposed by Claude.
- *Result:* `1.5` alone is refused, because it isn't clear. A day that hasn't come yet is refused too.

**D21 · 2027-01-01 · Time on dropped work still counts** (F6-T3)
- *Why:* it was really spent, and leaving it out would hide what changing my mind costs. Proposed by Claude.
- *Would change it:* wanting to compare only finished work, which the dashboards could then show apart.

**D22 · 2027-01-01 · A time entry can be removed** (F6-T1)
- *Why:* an entry on the wrong task can't be corrected to zero. Proposed by Claude.
- *Result:* it is the one part of the record that can be removed, apart from criteria. What it said stays in the history.

**Blockers:** none

**Comments**
- 2027-01-01 · F6-T1 · Claude · Reads `45m`, `1h 30m`, `1h30`, `90`, `1.5h` and words such as `2 hours`. Tested with 17 good and 18 odd inputs. No database change was needed.
- 2027-01-01 · F6-T2 · Claude · Scenario B works with the keyboard alone: finish a task, type `45m`, press Enter. It only asks if nothing is logged yet. E logs time at any moment, on the board and the item page. Checked in the browser at 1280 wide, and the item page at 400 wide too.
- 2027-01-01 · F6-T3 · Claude · Totals show on the item page, on feature and story cards, at the top of a project and on the homepage. On the sample project, 28 entries gave the same totals as a separate count on all 37 items and the project.
- 2027-01-01 · F6-T1 to F6-T3 · Hritesh · Accepted.

---

## F7: Commits

**Goal:** connect the plan to the code that was written.

**Acceptance criteria**
- [ ] I can give a project its repo folder. A folder that isn't the top of a repo is refused.
- [ ] Commits with an ID in the message, such as `LOOM-12`, are linked to that item. One commit can link to several.
- [ ] Commits without an ID are listed as "Not linked", and I can link them by hand.
- [ ] Each commit shows its message, date, lines changed and whether it has been pushed. Pushed ones open on GitHub.
- [ ] Refreshing never creates duplicates or loses links I made by hand.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F7-T1 | Connect a project to its repo folder | Tested, including a folder inside another repo | S | | done | |
| F7-T2 | Read commits from the local repo | Tested with an empty repo, merges and several branches | M | | done | |
| F7-T3 | Link commits by ID, and keep links made by hand | Refreshing twice changes nothing | M | | done | |
| F7-T4 | Show commits on the item and "Not linked" in the project | Scenario C works from start to finish | M | | done | |
| F7-T5 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** running another program, reading its output line by line, text patterns.

**How it works:** commits are read from the repo on this computer, so no GitHub account access is needed. "Pushed" is as accurate as the last push or fetch from this computer.

**Decisions**

**D23 · 2027-01-01 · IDs count only in capitals, and only the project's own** (F7-T3)
- *Why:* `LOOM-12` is clearly an ID, while a small `web-2` could be anything. A commit I miss shows under "Not linked", but a wrong link would go unseen. Proposed by Claude.

**D24 · 2027-01-01 · A rewritten commit is hidden, and its copy takes over the links** (F7-T3)
- *Why:* a rebase makes a copy with the same message, and links made by hand should survive that. Proposed by Claude.
- *Result:* if several vanished commits share a message, such as "wip", the copies show as "Not linked", because there is no telling them apart. So does one whose message was changed too, unless it has an ID.

**D25 · 2027-01-01 · Git runs one command at a time** (F7-T2)
- *Why:* on my computer, several starting together sometimes waited 5 seconds. One takes about 0.2.
- *Checked:* 12 refreshes in a row took 0.3 to 1.0 seconds each, with no long wait.

**D26 · 2027-01-01 · Commits on every branch count, including fetched ones** (F7-T2)
- *Why:* work on a side branch is work too. Proposed by Claude.
- *Result:* a merge shows no lines of its own, because they count on the commits it brings in.

**Blockers:** none

**Comments**
- 2027-01-01 · F7-T1 · Claude · The folder is checked when it is typed in. It is refused if it doesn't exist, isn't a repo or is inside one, and the message names the right folder.
- 2027-01-01 · F7-T2 · Claude · Tested on real repos: empty, with merges, several branches, no branch, pushed and not pushed, and with unusual git settings. It only reads, and never connects to GitHub.
- 2027-01-01 · F7-T3 · Claude · Refreshing twice changes nothing. A link removed by hand stays removed, even if the message has the ID. No database change was needed.
- 2027-01-01 · F7-T4 · Claude · Scenario C takes two clicks. A feature or story also shows the commits of everything inside it. New commits appear on coming back to the window. Checked in the browser at 1280 and 400 wide.
- 2027-01-01 · F7-T1 to F7-T4 · Hritesh · Accepted.
