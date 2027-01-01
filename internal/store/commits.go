package store

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"trackmybuilds/internal/git"
)

// Commit is a commit in a project's repo, with the items it is linked to.
type Commit struct {
	ID          int64        `json:"id"`
	SHA         string       `json:"sha"`
	Message     string       `json:"message"`
	CommittedAt string       `json:"committedAt"`
	Additions   int          `json:"additions"`
	Deletions   int          `json:"deletions"`
	Pushed      bool         `json:"pushed"`
	Items       []LinkedItem `json:"items"`
}

// LinkedItem is an item that a commit is linked to.
type LinkedItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// ErrCommitNotFound means there is no commit with that number.
var ErrCommitNotFound = NotFoundError("That commit is no longer there. Refresh the page.")

// KnownCommits lists the commits of a project that have been read before,
// including any that have since gone from the repo.
func (s *Store) KnownCommits(key string) (map[string]bool, error) {
	rows, err := s.db.Query("SELECT c.sha FROM commits c JOIN projects p ON p.id = c.project_id WHERE p.key = ?", key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	known := map[string]bool{}
	for rows.Next() {
		var sha string
		if err := rows.Scan(&sha); err != nil {
			return nil, err
		}
		known[sha] = true
	}
	return known, rows.Err()
}

// commitSaver brings one project's commits up to date inside a transaction.
type commitSaver struct {
	tx      *sql.Tx
	project int64
	changed bool
}

// exec runs a statement and notes whether it changed anything.
func (c *commitSaver) exec(query string, args ...any) error {
	result, err := c.tx.Exec(query, args...)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	c.changed = c.changed || n > 0
	return err
}

// SaveCommits brings a project's commits up to date with its repo, and links
// them to the items their messages name. It says whether anything changed.
func (s *Store) SaveCommits(key string, log git.Log) (bool, error) {
	changed := false
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		project, _, err := findProject(tx, key)
		if err != nil {
			return err
		}
		saver := commitSaver{tx: tx, project: project}
		if err := saver.updateKnown(log.Pushed); err != nil {
			return err
		}
		// The oldest goes first, so that row numbers follow the order they were made in.
		for i := len(log.New) - 1; i >= 0; i-- {
			if err := saver.addNew(log.New[i], log.Pushed[log.New[i].SHA]); err != nil {
				return err
			}
		}
		if err := saver.linkByMessage(key); err != nil {
			return err
		}
		changed = saver.changed
		return nil
	})
	return changed, err
}

// updateKnown notes which saved commits have been pushed, have gone from the
// repo, or have come back.
func (c *commitSaver) updateKnown(pushed map[string]bool) error {
	type saved struct {
		row             int64
		sha             string
		pushed, missing bool
	}
	rows, err := c.tx.Query("SELECT id, sha, pushed, missing_at IS NOT NULL FROM commits WHERE project_id = ?", c.project)
	if err != nil {
		return err
	}
	defer rows.Close()
	var different []saved
	for rows.Next() {
		var old saved
		if err := rows.Scan(&old.row, &old.sha, &old.pushed, &old.missing); err != nil {
			return err
		}
		nowPushed, present := pushed[old.sha]
		if old.missing == present || present && old.pushed != nowPushed {
			different = append(different, saved{old.row, old.sha, nowPushed, !present})
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, now := range different {
		err := c.exec(`
			UPDATE commits SET pushed = ?, missing_at = CASE WHEN ? THEN strftime('%Y-%m-%dT%H:%M:%fZ', 'now') END
			WHERE id = ?`, now.pushed, now.missing, now.row)
		if err != nil {
			return err
		}
	}
	return nil
}

// addNew saves a commit that wasn't known.
//
// A rebase replaces a commit with a copy that has the same message. The copy
// takes over its links, so that those made by hand aren't lost. If several
// that have gone share the message, there is no telling which one it was.
func (c *commitSaver) addNew(made git.Commit, pushed bool) error {
	result, err := c.tx.Exec(`
		INSERT INTO commits (project_id, sha, message, committed_at, additions, deletions, pushed)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		c.project, made.SHA, made.Message, made.CommittedAt.UTC().Format(time.RFC3339), made.Additions, made.Deletions, pushed)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err // another window saved it a moment ago
	}
	c.changed = true
	row, err := result.LastInsertId()
	if err != nil {
		return err
	}

	var old, howMany int64
	err = c.tx.QueryRow("SELECT coalesce(max(id), 0), count(*) FROM commits WHERE project_id = ? AND message = ? AND missing_at IS NOT NULL",
		c.project, made.Message).Scan(&old, &howMany)
	if err != nil || howMany != 1 {
		return err
	}
	return c.exec(`
		INSERT INTO commit_links (commit_id, item_id, source, removed_at)
		SELECT ?, item_id, source, removed_at FROM commit_links WHERE commit_id = ?`, row, old)
}

// linkByMessage links each commit to the items named in its message. It looks
// at all of them each time, because an item can be added after the commit that
// names it. A link that is there, or was removed by hand, stays as it is.
func (c *commitSaver) linkByMessage(key string) error {
	rows, err := c.tx.Query(`
		SELECT id, message FROM commits
		WHERE project_id = ? AND missing_at IS NULL AND instr(message, ? || '-')`, c.project, key)
	if err != nil {
		return err
	}
	defer rows.Close()
	type link struct {
		commit int64
		number string
	}
	var links []link
	pattern := idPattern(key)
	for rows.Next() {
		var commit int64
		var message string
		if err := rows.Scan(&commit, &message); err != nil {
			return err
		}
		for _, found := range pattern.FindAllStringSubmatch(message, -1) {
			links = append(links, link{commit, found[1]})
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, l := range links {
		err := c.exec(`
			INSERT INTO commit_links (commit_id, item_id, source)
			SELECT ?, id, 'message' FROM items WHERE project_id = ? AND number = CAST(? AS INTEGER)
			ON CONFLICT DO NOTHING`, l.commit, c.project, l.number)
		if err != nil {
			return err
		}
	}
	return nil
}

// idPattern matches the IDs of one project. LOOM-12 is found in "LOOM-12: fix"
// and "feature/LOOM-12-search", but not in "XLOOM-12" or "LOOM-12b".
func idPattern(key string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^A-Za-z0-9-])` + regexp.QuoteMeta(key) + `-([1-9][0-9]{0,8})\b`)
}

// LinkCommit links a commit to an item by hand.
func (s *Store) LinkCommit(commit int64, itemID string) error {
	return s.changeLink(commit, itemID, func(tx *sql.Tx, item Item, about string) error {
		result, err := tx.Exec(`
			INSERT INTO commit_links (commit_id, item_id, source) VALUES (?, ?, 'manual')
			ON CONFLICT DO UPDATE SET source = 'manual', removed_at = NULL WHERE removed_at IS NOT NULL`, commit, item.row)
		if err != nil {
			return err
		}
		return recordLink(tx, result, item, commit, "created", "", about)
	})
}

// UnlinkCommit removes a link. The row stays, because the next refresh would
// otherwise read the ID in the message and add the link again.
func (s *Store) UnlinkCommit(commit int64, itemID string) error {
	return s.changeLink(commit, itemID, func(tx *sql.Tx, item Item, about string) error {
		result, err := tx.Exec(`
			UPDATE commit_links SET removed_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
			WHERE commit_id = ? AND item_id = ? AND removed_at IS NULL`, commit, item.row)
		if err != nil {
			return err
		}
		return recordLink(tx, result, item, commit, "removed", about, "")
	})
}

// changeLink finds the commit and the item, and runs work on them. about is
// how the commit is written in the history.
func (s *Store) changeLink(commit int64, itemID string, work func(tx *sql.Tx, item Item, about string) error) error {
	return inTransaction(s.db, func(tx *sql.Tx) error {
		var project int64
		var sha, message string
		err := tx.QueryRow("SELECT project_id, sha, message FROM commits WHERE id = ?", commit).Scan(&project, &sha, &message)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCommitNotFound
		}
		if err != nil {
			return err
		}
		itemID = strings.ToUpper(strings.TrimSpace(itemID))
		if itemID == "" {
			return InvalidError{"item", "Type the ID of an item."}
		}
		item, err := findItem(tx, itemID)
		if errors.Is(err, ErrItemNotFound) {
			return InvalidError{"item", fmt.Sprintf("There is no item %s.", itemID)}
		}
		if err != nil {
			return err
		}
		if item.projectRow != project {
			return InvalidError{"item", fmt.Sprintf("%s is in another project.", item.ID)}
		}
		title, _, _ := strings.Cut(message, "\n")
		return work(tx, item, sha[:7]+" "+title)
	})
}

// recordLink adds a link made or removed by hand to the history, if that
// changed anything. Links read from messages aren't added, because the commit
// itself already tells when and why.
func recordLink(tx *sql.Tx, result sql.Result, item Item, commit int64, action, before, after string) error {
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err
	}
	return addItemEvent(tx, item, "commit_link", commit, action, "commit", before, after)
}

// Commits lists a project's commits, the newest first.
func (s *Store) Commits(key string) ([]Commit, error) {
	return listCommits(s.db, "p.key = ?", key)
}

// ItemCommits lists the commits linked to an item or to anything inside it.
func (s *Store) ItemCommits(itemID string) ([]Commit, error) {
	item, err := findItem(s.db, itemID)
	if err != nil {
		return nil, err
	}
	return listCommits(s.db, `c.id IN (
		WITH RECURSIVE below (id) AS (
			SELECT ?
			UNION ALL
			SELECT child.id FROM items child JOIN below ON child.parent_id = below.id
		) SELECT x.commit_id FROM commit_links x JOIN below ON below.id = x.item_id WHERE x.removed_at IS NULL)`, item.row)
}

// listCommits reads the commits that match and are still in the repo. A commit
// with several links comes as several rows, one after the other.
func listCommits(r reader, where string, args ...any) ([]Commit, error) {
	rows, err := r.Query(`
		SELECT c.id, c.sha, c.message, c.committed_at, c.additions, c.deletions, c.pushed,
		       coalesce(p.key || '-' || i.number, ''), coalesce(i.title, '')
		FROM commits c
		JOIN projects p ON p.id = c.project_id
		LEFT JOIN commit_links l ON l.commit_id = c.id AND l.removed_at IS NULL
		LEFT JOIN items i ON i.id = l.item_id
		WHERE c.missing_at IS NULL AND `+where+`
		ORDER BY c.committed_at DESC, c.id DESC, i.number`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	commits := []Commit{}
	for rows.Next() {
		c := Commit{Items: []LinkedItem{}}
		var item LinkedItem
		if err := rows.Scan(&c.ID, &c.SHA, &c.Message, &c.CommittedAt, &c.Additions, &c.Deletions, &c.Pushed, &item.ID, &item.Title); err != nil {
			return nil, err
		}
		if len(commits) == 0 || commits[len(commits)-1].ID != c.ID {
			commits = append(commits, c)
		}
		if item.ID != "" {
			last := &commits[len(commits)-1]
			last.Items = append(last.Items, item)
		}
	}
	return commits, rows.Err()
}
