# Data model

Status: **accepted** on 2026-12-26 (US-1, F1-T1). The reasons behind it are in the decision log under F1 in [US-1](stories/US-1-run-a-project.md).

```
projects ──< items ──< items (parent and children)
                │
                ├──< criteria
                ├──< comments
                ├──< blockers
                ├──< effort
                ├──< item_tags >── tags
                └──< commit_links >── commits >── projects

projects ──< decisions >── items (optional)
projects ──< events      >── items (optional)
```

Read `A ──< B` as "one A has many B".

## Three ideas behind it

1. **One `items` table for epics, stories, features, tasks and bugs.** They share nearly every field, so the board, history, comments and totals are written once instead of five times.
2. **Tables hold the present, `events` holds the past.** A task's row says it is done. The events say when it got there and how often it came back. The burndown is built from events.
3. **Totals are never stored.** Effort, progress and "blocked" are calculated when asked for, so they can't disagree with the items below them.

## Who enforces which rule

| Kind of rule | Lives in | Examples |
|---|---|---|
| Breaking it would damage the data | the database | valid parents, allowed values, unique IDs, history can't change |
| It needs a helpful explanation, or may change | the Go code | a feature needs its criteria ticked before done; effort goes only on tasks and bugs |

## Tables

`STRICT` makes SQLite check column types, which it otherwise doesn't. Foreign keys are also off by default, so the program must run `PRAGMA foreign_keys = ON` on every connection.

### Projects and items

```sql
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  key         TEXT NOT NULL UNIQUE
              CHECK (length(key) BETWEEN 2 AND 5 AND key NOT GLOB '*[^A-Z]*'),
  name        TEXT NOT NULL CHECK (trim(name) <> ''),
  description TEXT NOT NULL DEFAULT '',
  repo_path   TEXT,
  target_date TEXT CHECK (target_date IS date(target_date)),
  created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  archived_at TEXT
) STRICT;

CREATE TABLE items (
  id          INTEGER PRIMARY KEY,
  project_id  INTEGER NOT NULL REFERENCES projects (id),
  number      INTEGER NOT NULL CHECK (number > 0),
  type        TEXT NOT NULL CHECK (type IN ('epic', 'story', 'feature', 'task', 'bug')),
  parent_id   INTEGER,
  title       TEXT NOT NULL CHECK (trim(title) <> ''),
  description TEXT NOT NULL DEFAULT '',
  done_when   TEXT NOT NULL DEFAULT '',
  status      TEXT NOT NULL DEFAULT 'backlog'
              CHECK (status IN ('backlog', 'ready', 'in_progress', 'in_review', 'done', 'dropped')),
  priority    TEXT NOT NULL DEFAULT 'medium'
              CHECK (priority IN ('urgent', 'high', 'medium', 'low')),
  size        TEXT CHECK (size IN ('S', 'M', 'L')),
  severity    TEXT CHECK (severity IN ('critical', 'major', 'minor')),
  position    INTEGER NOT NULL DEFAULT 0,
  created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  UNIQUE (project_id, number),
  UNIQUE (id, project_id),
  FOREIGN KEY (parent_id, project_id) REFERENCES items (id, project_id),
  CHECK ((type = 'epic') = (parent_id IS NULL)),
  CHECK ((type = 'bug') = (severity IS NOT NULL))
) STRICT;

CREATE INDEX items_parent_idx ON items (parent_id, position);
CREATE INDEX items_board_idx  ON items (project_id, type, status);

CREATE TABLE criteria (
  id       INTEGER PRIMARY KEY,
  item_id  INTEGER NOT NULL REFERENCES items (id),
  text     TEXT NOT NULL CHECK (trim(text) <> ''),
  met_at   TEXT,
  position INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE INDEX criteria_item_idx ON criteria (item_id, position);

CREATE TABLE tags (
  id   INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE CHECK (trim(name) <> '')
) STRICT;

INSERT INTO tags (name)
VALUES ('ui'), ('backend'), ('database'), ('testing'), ('docs'), ('tooling');

CREATE TABLE item_tags (
  item_id INTEGER NOT NULL REFERENCES items (id),
  tag_id  INTEGER NOT NULL REFERENCES tags (id),
  PRIMARY KEY (item_id, tag_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX item_tags_tag_idx ON item_tags (tag_id);
```

- **`LOOM-12`** is the project's key plus the item's number. The next number is the project's highest plus one. That is safe because items are never deleted, only dropped.
- **The parent's foreign key includes the project**, so an item can't sit under a parent from another project.

### The record

```sql
CREATE TABLE comments (
  id         INTEGER PRIMARY KEY,
  item_id    INTEGER NOT NULL REFERENCES items (id),
  author     TEXT NOT NULL CHECK (author IN ('me', 'agent')),
  body       TEXT NOT NULL CHECK (trim(body) <> ''),
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  edited_at  TEXT
) STRICT;

CREATE INDEX comments_item_idx ON comments (item_id, created_at);

CREATE TABLE decisions (
  id             INTEGER PRIMARY KEY,
  project_id     INTEGER NOT NULL REFERENCES projects (id),
  item_id        INTEGER,
  number         INTEGER NOT NULL CHECK (number > 0),
  title          TEXT NOT NULL CHECK (trim(title) <> ''),
  why            TEXT NOT NULL CHECK (trim(why) <> ''),
  decided_by     TEXT NOT NULL DEFAULT 'me' CHECK (decided_by IN ('me', 'agent')),
  result         TEXT NOT NULL DEFAULT '',
  checked        TEXT NOT NULL DEFAULT '',
  considered     TEXT NOT NULL DEFAULT '',
  would_change   TEXT NOT NULL DEFAULT '',
  decided_on     TEXT NOT NULL CHECK (decided_on IS date(decided_on)),
  replaced_by_id INTEGER,
  UNIQUE (project_id, number),
  UNIQUE (id, project_id),
  FOREIGN KEY (item_id, project_id) REFERENCES items (id, project_id),
  FOREIGN KEY (replaced_by_id, project_id) REFERENCES decisions (id, project_id),
  CHECK (replaced_by_id IS NOT id)
) STRICT;

CREATE INDEX decisions_item_idx ON decisions (item_id);

CREATE TABLE blockers (
  id           INTEGER PRIMARY KEY,
  item_id      INTEGER NOT NULL REFERENCES items (id),
  kind         TEXT NOT NULL
               CHECK (kind IN ('decision', 'dependency', 'technical', 'external', 'time')),
  reason       TEXT NOT NULL CHECK (trim(reason) <> ''),
  caused_by_id INTEGER REFERENCES items (id),
  opened_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  resolved_at  TEXT,
  resolution   TEXT,
  CHECK ((resolved_at IS NULL) = (resolution IS NULL)),
  CHECK (resolved_at IS NULL OR resolved_at >= opened_at),
  CHECK (caused_by_id IS NOT item_id)
) STRICT;

CREATE INDEX blockers_item_idx ON blockers (item_id, resolved_at);

CREATE TABLE effort (
  id         INTEGER PRIMARY KEY,
  item_id    INTEGER NOT NULL REFERENCES items (id),
  who        TEXT NOT NULL CHECK (who IN ('me', 'agent')),
  minutes    INTEGER NOT NULL CHECK (minutes BETWEEN 1 AND 1440),
  worked_on  TEXT NOT NULL CHECK (worked_on IS date(worked_on)),
  note       TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
) STRICT;

CREATE INDEX effort_item_idx ON effort (item_id);
CREATE INDEX effort_day_idx  ON effort (worked_on);
```

- **A blocker's cause** may be in another project, because one project can hold up another.
- **Decisions** may belong to the project as a whole, so their item is optional.

### Commits

```sql
CREATE TABLE commits (
  id           INTEGER PRIMARY KEY,
  project_id   INTEGER NOT NULL REFERENCES projects (id),
  sha          TEXT NOT NULL CHECK (length(sha) IN (40, 64) AND sha NOT GLOB '*[^0-9a-f]*'),
  message      TEXT NOT NULL,
  committed_at TEXT NOT NULL,
  additions    INTEGER NOT NULL DEFAULT 0,
  deletions    INTEGER NOT NULL DEFAULT 0,
  pushed       INTEGER NOT NULL DEFAULT 0 CHECK (pushed IN (0, 1)),
  missing_at   TEXT,
  UNIQUE (project_id, sha)
) STRICT;

CREATE INDEX commits_date_idx ON commits (project_id, committed_at);

CREATE TABLE commit_links (
  commit_id  INTEGER NOT NULL REFERENCES commits (id),
  item_id    INTEGER NOT NULL REFERENCES items (id),
  source     TEXT NOT NULL CHECK (source IN ('message', 'manual')),
  removed_at TEXT,
  PRIMARY KEY (commit_id, item_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX commit_links_item_idx ON commit_links (item_id);
```

- **`removed_at` on a link:** if I remove a link that came from a message, the row stays. Otherwise the next refresh would add it back.
- **`missing_at` on a commit:** it is no longer in the repo, after a rebase for example.
- **History:** only links made or removed by hand write an event. For a link that came from a message, the commit itself says when and why.

### History

```sql
CREATE TABLE events (
  id         INTEGER PRIMARY KEY,
  project_id INTEGER NOT NULL REFERENCES projects (id),
  item_id    INTEGER,
  actor      TEXT NOT NULL CHECK (actor IN ('me', 'agent')),
  subject    TEXT NOT NULL CHECK (subject IN
             ('project', 'item', 'criterion', 'comment', 'decision',
              'blocker', 'effort', 'tag', 'commit_link')),
  subject_id INTEGER NOT NULL,
  action     TEXT NOT NULL CHECK (action IN ('created', 'changed', 'removed')),
  field      TEXT,
  old_value  TEXT,
  new_value  TEXT,
  at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  FOREIGN KEY (item_id, project_id) REFERENCES items (id, project_id)
) STRICT;

CREATE INDEX events_item_idx    ON events (item_id, at);
CREATE INDEX events_project_idx ON events (project_id, at);
CREATE INDEX events_status_idx  ON events (project_id, at)
  WHERE subject = 'item' AND field = 'status';
```

- A change and its event are saved **in the same transaction**: both happen, or neither does.
- **Creating an item** writes one event with field `status`, no old value, and its first status as the new value. That is what lets the burndown count it from that day.

### Guards

```sql
CREATE TRIGGER items_parent_insert BEFORE INSERT ON items
WHEN NEW.parent_id IS NOT NULL
BEGIN
  SELECT RAISE(ABORT, 'invalid parent type')
  WHERE (SELECT type FROM items WHERE id = NEW.parent_id) IS NOT
        CASE NEW.type WHEN 'story' THEN 'epic' WHEN 'feature' THEN 'story' ELSE 'feature' END;
END;

CREATE TRIGGER items_parent_update BEFORE UPDATE OF parent_id ON items
WHEN NEW.parent_id IS NOT NULL
BEGIN
  SELECT RAISE(ABORT, 'invalid parent type')
  WHERE (SELECT type FROM items WHERE id = NEW.parent_id) IS NOT
        CASE NEW.type WHEN 'story' THEN 'epic' WHEN 'feature' THEN 'story' ELSE 'feature' END;
END;

CREATE TRIGGER items_identity BEFORE UPDATE OF project_id, number, type ON items
WHEN NEW.project_id <> OLD.project_id OR NEW.number <> OLD.number OR NEW.type <> OLD.type
BEGIN SELECT RAISE(ABORT, 'project, number and type are fixed'); END;

CREATE TRIGGER projects_key BEFORE UPDATE OF key ON projects
WHEN NEW.key <> OLD.key
BEGIN SELECT RAISE(ABORT, 'project key is fixed'); END;

CREATE TRIGGER items_no_delete BEFORE DELETE ON items
BEGIN SELECT RAISE(ABORT, 'items are dropped, not deleted'); END;

CREATE TRIGGER events_no_update BEFORE UPDATE ON events
BEGIN SELECT RAISE(ABORT, 'history is never edited'); END;

CREATE TRIGGER events_no_delete BEFORE DELETE ON events
BEGIN SELECT RAISE(ABORT, 'history is never deleted'); END;
```

Because each type has exactly one valid parent type, an item can never end up inside itself.

## Dates and times

- **Moments** (`created_at`, `at`) are saved in UTC and shown in local time.
- **Days** (`worked_on`, `target_date`, `decided_on`) are plain dates such as `2026-12-26`, with no time zone.
- The burndown groups events by **local** day, so work at 1 a.m. counts on the day it felt like.

## The queries the dashboards rest on

### Effort for an item and everything below it

```sql
-- query: effort
WITH RECURSIVE below (id) AS (
  SELECT id FROM items WHERE id = :item
  UNION ALL
  SELECT i.id FROM items i JOIN below b ON i.parent_id = b.id
)
SELECT coalesce(sum(minutes) FILTER (WHERE who = 'me'), 0)    AS my_minutes,
       coalesce(sum(minutes) FILTER (WHERE who = 'agent'), 0) AS agent_minutes
FROM effort WHERE item_id IN (SELECT id FROM below);
```

### Burndown

Each status event adds a task, removes one, or changes nothing. A running total gives the tasks left. Days without events are filled in by the program.

```sql
-- query: burndown
WITH moves AS (
  SELECT date(e.at, 'localtime') AS day,
         (e.new_value NOT IN ('done', 'dropped'))
         - (e.old_value IS NOT NULL AND e.old_value NOT IN ('done', 'dropped')) AS change
  FROM events e JOIN items i ON i.id = e.item_id
  WHERE e.project_id = :project AND e.subject = 'item' AND e.field = 'status'
    AND i.type = 'task'
)
SELECT day, sum(sum(change)) OVER (ORDER BY day) AS tasks_left
FROM moves GROUP BY day ORDER BY day;
```

### Main dashboard

Each number is counted separately. Joining effort and blockers in one go would count the same minutes several times.

```sql
-- query: projects
SELECT p.key, p.name,
  (SELECT count(*) FROM items i
    WHERE i.project_id = p.id AND i.type = 'feature' AND i.status = 'done') AS features_done,
  (SELECT count(*) FROM items i
    WHERE i.project_id = p.id AND i.type = 'feature' AND i.status <> 'dropped') AS features_total,
  (SELECT coalesce(sum(minutes), 0) FROM effort x JOIN items i ON i.id = x.item_id
    WHERE i.project_id = p.id AND x.who = 'me') AS my_minutes,
  (SELECT coalesce(sum(minutes), 0) FROM effort x JOIN items i ON i.id = x.item_id
    WHERE i.project_id = p.id AND x.who = 'agent') AS agent_minutes,
  (SELECT count(DISTINCT b.item_id) FROM blockers b JOIN items i ON i.id = b.item_id
    WHERE i.project_id = p.id AND b.resolved_at IS NULL) AS blocked_items,
  (SELECT max(e.at) FROM events e WHERE e.project_id = p.id) AS last_activity
FROM projects p
WHERE p.archived_at IS NULL
ORDER BY last_activity DESC;
```

## Added after the MVP, without reshaping these tables

| Later | Adds |
|---|---|
| MCP connection | nothing: `me` and `agent` are already told apart |
| Automatic capture | a `sessions` table (times, model, tokens), and `source` and `session_id` columns on `effort` |
| Burndown by size | nothing: `size` is already stored |
