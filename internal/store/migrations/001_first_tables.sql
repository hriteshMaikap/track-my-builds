-- The tables from docs/data-model.md. Never edit this file once it has been
-- used: add a new one with the next number instead.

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
