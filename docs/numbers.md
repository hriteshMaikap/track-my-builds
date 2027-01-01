# What each number means

Every number on the dashboards follows one rule, written here. Opening a number lists the items it counts, and the number is added up from that same list.

## The rules

| Number | Counts | Period |
|---|---|---|
| **Active projects** | Projects that aren't archived | now |
| **Features delivered** | Features that are done now, on the day they last became done | chosen |
| **My time**, **the agent's time** | Minutes logged on tasks and bugs, on the day they were worked on. Dropped work counts too (D21). The two are never added together | chosen |
| **Blocked** | Items with at least one open blocker. Several blockers on one item count once | now |
| **Progress** | Features done, out of all features that aren't dropped | all time |

**Archived projects** are left out of everything, unless "Include archived" is on.

## One project

A project's own dashboard is always of all time, and works for an archived project too. Features, time and blocked follow the rules above. It adds:

| Number | Counts |
|---|---|
| **Open bugs** | Bugs that aren't done or dropped |
| **Commits** | Commits that are still in the repository |
| **Effort by story** | Minutes on everything inside each story. A dropped story is listed only if time was spent on it |
| **Burndown** | Tasks left at the end of each day. [It has its own page](burndown.md) |
| **Usual task time** | The middle value for finished tasks of one size that have time logged, for me and for the agent apart. It needs at least five. Between two middle values it is halfway |

## Periods

- **This week** starts on Monday, and **this month** on the 1st, at midnight on this computer's clock.
- **All time** is everything.

## Pick up next

Up to three tasks or bugs, in this order:

1. In progress before ready.
2. Within those, by priority: urgent, high, medium, low.
3. Then the one added first.

Blocked items and archived projects are left out.

## Worked example

Start with the sample project, loaded today. It has 6 features, and 2 of them are done: "See all my looms" and "Create and manage looms". Then:

| Change | Item |
|---|---|
| Ready, high | LOOM-19 |
| In progress, low | LOOM-20 |
| Ready, urgent | LOOM-21 |
| Ready, urgent, and blocked | LOOM-23 |
| Log 1h 30m of mine and 45m of the agent's, today | LOOM-20 |
| Log 2h of mine, 40 days ago | LOOM-4 |

Counted by hand:

| Number | This week | This month | All time |
|---|---|---|---|
| Features delivered | 2 | 2 | 2 |
| My time | 1h 30m | 1h 30m | 3h 30m |
| The agent's time | 45m | 45m | 45m |
| Blocked | 1 | 1 | 1 |
| Progress | 2 of 6 | 2 of 6 | 2 of 6 |

**Pick up next:** LOOM-20, LOOM-21, LOOM-19. LOOM-20 comes first although its priority is low, because it is already started. LOOM-23 is left out, because it is blocked.

`internal/sample/numbers_test.go` checks this example.

## Worked example for one project

Start again with the sample project. Then:

| Change | Item |
|---|---|
| Log 10m, 20m, 30m, 40m and 10h of mine on finished S tasks | LOOM-6, 7, 9, 12, 13 |
| Log 1h of the agent's | LOOM-13 |
| Log 1h of mine on each of four finished M tasks | LOOM-4, 5, 8, 10 |
| Log 5h of mine on a task that isn't finished | LOOM-20 |
| Add a story with a feature and a task in it, log 1h of the agent's on the task, then drop the story | LOOM-38 to 40 |
| Report a bug, and block it | LOOM-41 |
| Report a bug, and finish it | LOOM-42 |

Counted by hand:

| Number | Value | Because |
|---|---|---|
| Features | 2 of 6 | the dropped one isn't counted |
| My time | 20h 40m | 1h 40m + 10h + 4h + 5h |
| The agent's time | 2h | dropped work counts |
| Open bugs | 1 | the other is done |
| Blocked | 1 | |
| Looms home | me 20h 40m, agent 1h | |
| Share looms, dropped | agent 1h | |
| Small | me 30m, agent 0m | the middle of 10m, 20m, 30m, 40m and 10h. The average would be 2h 20m |
| Medium | not enough yet | 4 of 5 |
| Large | not enough yet | 0 of 5 |

`internal/sample/project_numbers_test.go` checks this example.
