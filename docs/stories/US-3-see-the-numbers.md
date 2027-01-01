# US-3: See the numbers

| | |
|---|---|
| **Epic** | [The MVP](../EPIC-1.md) |
| **Status** | in_progress |
| **Pages** | `/`, `/p/:key` |
| **Features** | 4, with 16 tasks |

## User story

> As a developer with limited time, I want to see where my effort goes and what it delivers, across all projects and inside each one, so I can choose what to work on and show how I work.

## Outcomes

- [ ] Within 10 seconds of opening the tool, I know what to pick up next.
- [ ] I can compare projects by effort and by features delivered.
- [ ] I can tell whether a project is on course for its target date.
- [ ] I trust every number, because I can open what is behind it.
- [ ] The MVP has passed its acceptance test.

## Sample scenarios and ideal outputs

The figures are examples.

### A. Opening the tool
**I do:** open `/`.
**Ideal output:** totals on top, then a panel for each project, most recently active first.

```
┌──────────────────────────────────────────────────────────┐
│  TRACK-MY-BUILDS                          [+ PROJECT]    │
│  PROJECTS 03    FEATURES 07    EFFORT 41h    BLOCKED 01  │
├──────────────────────────────────────────────────────────┤
│  PICK UP NEXT   TMB-14  Board with drag and keyboard     │
├────────────────────────────┬─────────────────────────────┤
│ TMB  track-my-builds       │ LOOM  loomis                │
│ ▓▓▓░░░░░░░ 3/11 features   │ ▓░░░░░░░░░ 1/6 features     │
│ me 12h · agent 4h          │ me 6h · agent 3h            │
│ active today               │ active 3d ago · 1 blocked   │
└────────────────────────────┴─────────────────────────────┘
```

### B. Opening one project
**I do:** click `TMB`.
**Ideal output:** its numbers and burndown, with the board below.

```
┌──────────────────────────────────────────────────────────┐
│ TMB  track-my-builds       target 31 Mar   [PLAN]        │
│ FEATURES 3/11   EFFORT 16h   COMMITS 24   BUGS 2 open    │
├─────────────────────────────┬────────────────────────────┤
│ BURNDOWN                    │ EFFORT BY STORY            │
│ █▇▇▆▅▅▄ ···                 │ US-1 ▓▓▓▓▓▓▓ 13h           │
│                             │ US-2 ▓▓ 3h                 │
├─────────┬─────────┬─────────┴───┬───────────┬────────────┤
│ BACKLOG │ READY   │ IN PROGRESS │ IN REVIEW │ DONE       │
└─────────┴─────────┴─────────────┴───────────┴────────────┘
```

### C. Work was added halfway
**I do:** add five tasks in the middle of a project.
**Ideal output:** the burndown rises that day and labels it "5 tasks added", so it doesn't look as if I went backwards.

## Not in this story

- Tokens, automatic time, or a public page
- Scores for productivity. The tool shows what happened and doesn't grade me

## Progress

| Feature | Needs | Status | Tasks done |
|---|---|---|---|
| F8 Main dashboard | F5, F6, F7 | in_progress | 3 / 4 |
| F9 Project dashboard | F8 | in_progress | 3 / 4 |
| F10 Burndown | F9 | in_progress | 3 / 4 |
| F11 Pass the acceptance test | all | in_progress | 2 / 4 |

---

## F8: Main dashboard

**Goal:** all my projects on one screen.

**Acceptance criteria**
- [ ] Shows totals for active projects, features delivered, effort (me and agent) and open blockers.
- [ ] Effort and features can be shown for this week, this month or all time.
- [ ] Each project shows its progress, effort, blockers and last activity, and opens its own dashboard.
- [ ] "Pick up next" shows work in progress first, then the highest-priority ready item.
- [ ] Every number opens the items behind it.
- [ ] Archived projects are left out unless I ask for them.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F8-T1 | Define each number, with a worked example | Each has one written rule and an expected value for the sample project | S | | done | |
| F8-T2 | API for the dashboard numbers | Tests give the expected values | M | | done | |
| F8-T3 | Build the page | Scenario A works at 1440 and 1280 wide, and with no data | M | | done | |
| F8-T4 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** grouping and summing in SQL, shaping data for a screen.

**Decisions**

**D27 · 2027-01-01 · A week starts on Monday, and a feature counts on the day it last became done** (F8-T1)
- *Why:* it is how I think about a week. If a feature is opened again and finished later, the later day is when it was really delivered. Proposed by Claude.

**D28 · 2027-01-01 · The scoreboard shows my time, with the agent's beside it** (F8-T3)
- *Why:* the sketch had one total, but an hour of mine and an hour of the agent's aren't the same thing. Proposed by Claude.
- *Would change it:* wanting to see how much work a project took altogether.

**D29 · 2027-01-01 · "Pick up next" suggests up to three, and never a blocked item** (F8-T1)
- *Why:* one suggestion is easy to disagree with, and a long list is another backlog. Proposed by Claude.
- *Result:* something already started comes before something urgent that is only ready.

**D30 · 2027-01-01 · Each number is added up from the list behind it** (F8-T2)
- *Why:* the number and what it opens can then never disagree. Proposed by Claude.

**Blockers:** none

**Comments**
- 2027-01-01 · F8-T1 · Claude · The rules and a worked example are in [What each number means](../numbers.md).
- 2027-01-01 · F8-T2 · Claude · The tests give the values counted by hand in that example. The first and last moments of weeks and months are tested too. The dashboard takes about 3 ms.
- 2027-01-01 · F8-T3 · Claude · Scenario A checked in the browser at 1440, 1280 and 400 wide, and with no projects. Archived projects moved from a list at the bottom to an "Include archived" box.
- 2027-01-01 · F8-T1 to F8-T3 · Hritesh · Accepted.

---

## F9: Project dashboard

**Goal:** the health of one project, with its board in the same place.

**Acceptance criteria**
- [ ] Shows features delivered, effort, commits, open bugs, blockers and target date.
- [ ] Shows effort by story, with my time and the agent's apart.
- [ ] Shows the usual effort for S, M and L tasks once there are at least five finished tasks of that size.
- [ ] The board from F3 and the charts are two tabs of this page, and moving a card updates the numbers.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F9-T1 | API for one project's numbers | Tests give the expected values | S | | done | |
| F9-T2 | Build the page around the board | Scenario B works at 1440 and 1280 wide | M | | done | |
| F9-T3 | Effort by story and by size | Too little data says so instead of showing an average | S | | done | |
| F9-T4 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** reusing code without over-building it.

**Decisions**

**D31 · 2027-01-01 · The scoreboard is on the Board and Progress tabs, and the charts are only on Progress** (F9-T2)
- *Why:* the sketch had charts above the board, which pushed the cards off the screen. Proposed by Claude.
- *Result:* the burndown (F10) goes on the Progress tab.

**D32 · 2027-01-01 · Each story has a bar for my time and one for the agent's** (F9-T3)
- *Why:* one bar made of both would add them together, which D28 rules out. All the bars use one scale. Proposed by Claude.

**D33 · 2027-01-01 · The usual time for a size is the middle value, not the average** (F9-T1)
- *Why:* one task that took ten hours would make every small task look slow. Proposed by Claude.

**D34 · 2027-01-01 · A dropped story stays in the chart if time was spent on it** (F9-T3)
- *Why:* the stories then always add up to the time on the scoreboard, as D21 says for dropped work. Proposed by Claude.

**Blockers:** none

**Comments**
- 2027-01-01 · F9-T1 · Claude · The rules and a second worked example are in [What each number means](../numbers.md). The tests give the values counted by hand. The numbers take about 6 ms.
- 2027-01-01 · F9-T2 · Claude · Scenario B checked at 1440, 1280 and 400 wide, except for its burndown, which is F10. Moving a card, logging time and resolving a blocker each change the numbers at once.
- 2027-01-01 · F9-T3 · Claude · With fewer than five finished tasks of a size, it says how many there are instead. The two bar colours were tested for colour blindness, and every bar has its name and time beside it.
- 2027-01-01 · F9-T1 to F9-T3 · Hritesh · Accepted.

---

## F10: Burndown

**Goal:** see how much work is left over time, and whether the target date is realistic.

**Acceptance criteria**
- [ ] Shows tasks left at the end of each day, for the project or one story.
- [ ] With a target date, a guide line shows the steady pace needed to reach it. Without one, there is no guide line.
- [ ] Added, dropped and reopened tasks are marked on the day they happened.
- [ ] Days without work show as flat, not missing.
- [ ] With under two days of history, it says so instead of drawing a chart.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F10-T1 | Work out three examples by hand | Normal, work added, task reopened | S | | done | |
| F10-T2 | API that rebuilds each day from the history | Matches the three examples | M | | done | |
| F10-T3 | Draw the chart in the agreed look | Scenario C works, and exact values can be read | M | | done | |
| F10-T4 | Proofread | Hritesh has explained the code and changed something | S | | backlog | |

**Go to learn:** working through time day by day, time zones.

**Decisions**

**D12 · 2026-12-26 · The burndown counts tasks, at first** (F10-T2)
- *Why:* it is exact and easy to check by hand. Proposed by Claude, agreed by Hritesh.
- *Result:* bugs are not in the line; the project dashboard counts them separately. Sizes are stored, so weighing by size can be added later.

**D35 · 2027-01-01 · A feature that moves to another story takes its past with it** (F10-T2)
- *Why:* the burndown of a story then answers "how is the work in this story going?", and its tasks match the ones on the board. Proposed by Claude.
- *Would change it:* wanting to see what a story looked like on an earlier day. The history holds enough for that too.

**D36 · 2027-01-01 · The steady pace is set by the first day, and added work doesn't change it** (F10-T1)
- *Why:* if the line rose with every added task, adding work would never show. Proposed by Claude.
- *Result:* a project whose plan is typed in over several days looks behind from the start.

**D37 · 2027-01-01 · Only the difference between the start and the end of a day counts** (F10-T1)
- *Why:* moving a card to Done by mistake and back again isn't work, and shouldn't leave a mark. Proposed by Claude.

**Blockers:** none

**Comments**
- 2027-01-01 · F10-T1 · Claude · The rules and the three examples are in [How the burndown counts](../burndown.md). They were written before the code.
- 2027-01-01 · F10-T2 · Claude · All three examples match, including work done at 00:30 and 23:30. 200 days with 300 tasks take about 4 ms.
- 2027-01-01 · F10-T3 · Claude · Scenario C checked at 1280 and 400 wide, and also 200 days, a target that has passed, one story, and a first day. Exact values can be read with the mouse, the arrow keys or a table. The history can't be changed, so a project with a past only exists in a test copy.
- 2027-01-01 · F10-T1 to F10-T3 · Hritesh · Accepted.

---

## F11: Pass the acceptance test

**Goal:** be ready for daily use, and prove it.

**Acceptance criteria**
- [ ] The tool is one program that runs without the development setup.
- [ ] I can make a backup and restore it.
- [ ] Every line of the [acceptance test](../EPIC-1.md#acceptance-test-uat) passes, signed off by Hritesh.

| ID | Task | Done when | Size | Effort | Status | Blocker |
|---|---|---|---|---|---|---|
| F11-T1 | Build the screens into the Go program | It runs from a folder outside the project | S | | done | |
| F11-T2 | Back up and restore | A restored copy matches the original | S | | done | |
| F11-T3 | Run the acceptance test | Results written in the epic, with each failure logged as a bug | M | | in_progress | |
| F11-T4 | Fix the failures and test again | Every line passes | M | | backlog | |

**Go to learn:** building one program that contains its own files.

**Decisions**

**D38 · 2027-01-01 · The screens are packed in by `start.sh`, and only there** (F11-T1)
- *Why:* packing them always would stop the Go tests from running until the screens have been built. Proposed by Claude.
- *Result:* `bin/tmb.exe` is one file of about 18 MB that runs from any folder. After changing a screen, the program has to be started again.

**D39 · 2027-01-01 · Backing up and restoring are commands, and a restore first saves what is there** (F11-T2)
- *Why:* restoring has to happen while the program is stopped, so a button can't do it. Saving first means that a restore by mistake can be undone. Proposed by Claude.
- *Result:* backups are kept in `~/.track-my-builds/backups/`. None is made or deleted automatically.
- *Would change it:* forgetting to make them. A backup at the first start of each day is a small step from here.

**Blockers:** none

**Comments**
- 2027-01-01 · F11-T1 · Claude · Ran from a folder with spaces in its name, with Go and Node.js out of reach. Starting it a second time opens the one that is already running.
- 2027-01-01 · F11-T2 · Claude · The test compares every row of every table. A backup made while the program runs includes the newest changes. A restore refuses a damaged file, another kind of file, a backup from a newer version, and a program that is still running.
- 2027-01-01 · F11-T3 · Claude · Rehearsed on a throwaway copy with this project's own plan: [the results](../EPIC-1.md#rehearsal). The test itself is Hritesh's.
- 2027-01-01 · F11-T1 and F11-T2 · Hritesh · Accepted.

