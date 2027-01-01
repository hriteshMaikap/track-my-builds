# How the burndown counts

The burndown shows how many tasks are left at the end of each day. It is rebuilt from the history each time, and never stored.

## The rules

1. **A task is left** when it isn't done or dropped. Bugs, features and stories aren't counted (D12).
2. **The first day** is the day the first task was added. The last day is today, which is still going on. Every day in between is there, even if nothing happened.
3. **A day is a local day.** Something finished at half past midnight counts on the new day.
4. **Only the difference between the start and the end of a day counts.** A task that was finished, reopened and finished again on one day is simply finished.
5. **Each difference has one name:**

| At the start of the day | At the end of the day | Counts as |
|---|---|---|
| didn't exist | left | added |
| didn't exist | done | added and finished |
| left | done | finished |
| left | dropped | dropped |
| done or dropped | left | reopened |
| dropped | done | reopened and finished |
| anything else | | nothing |

So the tasks left always follow from the day before: **plus added, plus reopened, minus finished, minus dropped.**

6. **The steady pace** is a straight line from the tasks left at the end of the first day to zero on the target date. It doesn't change when work is added later. There is no line without a target date, or if the target isn't after the first day.
7. **Behind or ahead** is the tasks left today minus the steady pace today, rounded to whole tasks. After the target date the pace stays at zero.
8. **One story** counts the tasks that are inside it now, with their whole past. It uses the target date of the project.

Below two days there is nothing to compare, so there is no chart yet.

## Three examples, worked out by hand

All three start with 8 tasks added on Monday 4 January 2027, and a target of Tuesday 12 January. That is 8 days, so the steady pace is one task a day. Today is Friday 8 January, when the pace is at 8 − 4 = **4**.

### 1. A normal week

| Day | What happens | Added | Reopened | Finished | Dropped | Left |
|---|---|---|---|---|---|---|
| 4 Jan | 8 tasks are added | 8 | | | | **8** |
| 5 Jan | 2 are finished, and a bug is reported | | | 2 | | **6** |
| 6 Jan | nothing | | | | | **6** |
| 7 Jan | 1 is finished at 00:30 | | | 1 | | **5** |
| 8 Jan | 1 is finished at 23:30 | | | 1 | | **4** |

4 left and the pace is 4: **on the steady pace.**

### 2. Work is added

| Day | What happens | Added | Reopened | Finished | Dropped | Left |
|---|---|---|---|---|---|---|
| 4 Jan | 8 tasks are added | 8 | | | | **8** |
| 5 Jan | 2 are finished | | | 2 | | **6** |
| 6 Jan | 5 are added | 5 | | | | **11** |
| 7 Jan | 1 is finished, and another is added and finished | 1 | | 2 | | **10** |
| 8 Jan | 2 are dropped | | | | 2 | **8** |

8 left and the pace is 4: **4 tasks behind.**

### 3. Tasks are reopened

| Day | What happens | Added | Reopened | Finished | Dropped | Left |
|---|---|---|---|---|---|---|
| 4 Jan | 8 tasks are added | 8 | | | | **8** |
| 5 Jan | 3 are finished, and 1 is dropped | | | 3 | 1 | **4** |
| 6 Jan | 1 of the finished ones and the dropped one are reopened | | 2 | | | **6** |
| 7 Jan | 1 is finished. Another that was done is reopened, and finished again | | | 1 | | **5** |
| 8 Jan | 2 are finished | | | 2 | | **3** |

3 left and the pace is 4: **1 task ahead.**

`internal/store/burndown_test.go` checks these examples. Change both together.
