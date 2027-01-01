package store

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Item is an epic, story, feature, task or bug.
type Item struct {
	ID            string   `json:"id"` // such as LOOM-12
	Project       string   `json:"project"`
	Type          string   `json:"type"`
	Parent        string   `json:"parent"` // the parent's ID, empty for an epic
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	DoneWhen      string   `json:"doneWhen"`
	Status        string   `json:"status"`
	Priority      string   `json:"priority"`
	Size          string   `json:"size"`
	Severity      string   `json:"severity"`
	Tags          []string `json:"tags"`
	CriteriaMet   int      `json:"criteriaMet"`
	CriteriaTotal int      `json:"criteriaTotal"`
	Blocked       int      `json:"blocked"` // how many blockers are open
	// Time spent on it and on everything below it, dropped work included.
	MyMinutes    int `json:"myMinutes"`
	AgentMinutes int `json:"agentMinutes"`

	// Row numbers, for use inside this package only.
	row, projectRow int64
	parentRow       sql.NullInt64
}

// ItemDetail is one item with everything its page shows.
type ItemDetail struct {
	Item
	Criteria []Criterion `json:"criteria"`
	Blockers []Blocker   `json:"blockers"` // open and resolved, the oldest first
	Effort   []Effort    `json:"effort"`   // logged on this item itself, the latest day first
	Path     []Item      `json:"path"`     // the items above it, from the epic down
	Children []Item      `json:"children"`
}

// NewItem is what is needed to add an item. Only type, title and, except for
// an epic, parent are required.
type NewItem struct {
	Type        string `json:"type"`
	Parent      string `json:"parent"`
	Title       string `json:"title"`
	Description string `json:"description"`
	DoneWhen    string `json:"doneWhen"`
	Size        string `json:"size"`
	Severity    string `json:"severity"`
}

// ItemChange holds the fields to change. A nil field is left as it is, which
// is why they are pointers: an empty text means "clear it".
type ItemChange struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	DoneWhen    *string   `json:"doneWhen"`
	Status      *string   `json:"status"`
	Priority    *string   `json:"priority"`
	Size        *string   `json:"size"`
	Severity    *string   `json:"severity"`
	Tags        *[]string `json:"tags"`
}

// ErrItemNotFound means there is no item with that ID.
var ErrItemNotFound = NotFoundError("That item does not exist.")

// parentType says what each type of item goes under.
var parentType = map[string]string{
	"epic": "", "story": "epic", "feature": "story", "task": "feature", "bug": "feature",
}

var (
	statuses   = []string{"backlog", "ready", "in_progress", "in_review", "done", "dropped"}
	priorities = []string{"urgent", "high", "medium", "low"}
	sizes      = []string{"", "S", "M", "L"}
	severities = []string{"critical", "major", "minor"}
	validTag   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,29}$`)
)

// reader is anything that can be asked for rows: the database or a transaction.
type reader interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// selectItem reads the columns in the order scanItem expects.
const selectItem = `
	SELECT i.id, i.project_id, i.parent_id,
	       p.key || '-' || i.number, p.key, i.type, coalesce(p.key || '-' || above.number, ''),
	       i.title, i.description, i.done_when, i.status, i.priority,
	       coalesce(i.size, ''), coalesce(i.severity, ''),
	       coalesce((SELECT group_concat(t.name, ',' ORDER BY t.name)
	                 FROM item_tags x JOIN tags t ON t.id = x.tag_id WHERE x.item_id = i.id), ''),
	       (SELECT count(met_at) FROM criteria c WHERE c.item_id = i.id),
	       (SELECT count(*) FROM criteria c WHERE c.item_id = i.id),
	       (SELECT count(*) FROM blockers b WHERE b.item_id = i.id AND b.resolved_at IS NULL),
	       ` + minutesBelow + `'me'),
	       ` + minutesBelow + `'agent')
	FROM items i
	JOIN projects p ON p.id = i.project_id
	LEFT JOIN items above ON above.id = i.parent_id`

// Items lists everything in a project. Items with the same parent are in the
// order they were arranged.
func (s *Store) Items(key string) ([]Item, error) {
	if _, err := s.Project(key); err != nil {
		return nil, err
	}
	return listItems(s.db, "WHERE p.key = ? ORDER BY i.position, i.id", key)
}

// Item reads one item with its criteria and the items around it.
func (s *Store) Item(id string) (ItemDetail, error) {
	item, err := findItem(s.db, id)
	if err != nil {
		return ItemDetail{}, err
	}
	detail := ItemDetail{Item: item, Path: []Item{}}

	if detail.Criteria, err = listCriteria(s.db, item.row); err != nil {
		return ItemDetail{}, err
	}
	if detail.Blockers, err = listBlockers(s.db, item.row); err != nil {
		return ItemDetail{}, err
	}
	if detail.Effort, err = listEffort(s.db, item.row); err != nil {
		return ItemDetail{}, err
	}
	if detail.Children, err = listItems(s.db, "WHERE i.parent_id = ? ORDER BY i.position, i.id", item.row); err != nil {
		return ItemDetail{}, err
	}
	for above := item; above.Parent != ""; {
		if above, err = findItem(s.db, above.Parent); err != nil {
			return ItemDetail{}, err
		}
		detail.Path = slices.Insert(detail.Path, 0, above)
	}
	return detail, nil
}

// AddItem adds an item at the end of its parent.
func (s *Store) AddItem(key string, n NewItem) (Item, error) {
	var id string
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		row, _, err := findProject(tx, key)
		if err != nil {
			return err
		}
		item, err := addItem(tx, row, key, n)
		id = item.ID
		return err
	})
	if err != nil {
		return Item{}, err
	}
	return findItem(s.db, id)
}

func addItem(tx *sql.Tx, projectRow int64, key string, n NewItem) (Item, error) {
	if n.Type == "bug" && n.Severity == "" {
		n.Severity = "major"
	}
	item := Item{
		Project: key, Type: n.Type, Title: oneLine(n.Title),
		Description: strings.TrimSpace(n.Description), DoneWhen: strings.TrimSpace(n.DoneWhen),
		Status: "backlog", Priority: "medium", Size: n.Size, Severity: n.Severity,
		projectRow: projectRow,
	}
	if err := checkItem(item); err != nil {
		return Item{}, err
	}
	parent, err := checkParent(tx, n.Type, key, n.Parent)
	if err != nil {
		return Item{}, err
	}

	var number int64
	if err := tx.QueryRow("SELECT coalesce(max(number), 0) + 1 FROM items WHERE project_id = ?", projectRow).Scan(&number); err != nil {
		return Item{}, err
	}
	result, err := tx.Exec(`
		INSERT INTO items (project_id, number, type, parent_id, title, description, done_when, size, severity, position)
		VALUES (?, ?, ?, ?, ?, ?, ?, nullif(?, ''), nullif(?, ''),
		        (SELECT coalesce(max(position), -1) + 1 FROM items WHERE project_id = ? AND parent_id IS ?))`,
		projectRow, number, item.Type, parent, item.Title, item.Description, item.DoneWhen, item.Size, item.Severity,
		projectRow, parent)
	if err != nil {
		return Item{}, err
	}
	if item.row, err = result.LastInsertId(); err != nil {
		return Item{}, err
	}
	item.ID = fmt.Sprintf("%s-%d", key, number)
	// The burndown counts an item from the day of this event.
	return item, addItemEvent(tx, item, "item", item.row, "created", "status", "", item.Status)
}

// ChangeItem changes the given fields and records each one that is different.
func (s *Store) ChangeItem(id string, change ItemChange) (ItemDetail, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error { return changeItem(tx, id, change) })
	if err != nil {
		return ItemDetail{}, err
	}
	return s.Item(id)
}

func changeItem(tx *sql.Tx, id string, change ItemChange) error {
	old, err := findItem(tx, id)
	if err != nil {
		return err
	}
	item := old
	set := func(field, to *string) {
		if to != nil {
			*field = strings.TrimSpace(*to)
		}
	}
	set(&item.Title, change.Title)
	set(&item.Description, change.Description)
	set(&item.DoneWhen, change.DoneWhen)
	set(&item.Status, change.Status)
	set(&item.Priority, change.Priority)
	set(&item.Size, change.Size)
	set(&item.Severity, change.Severity)
	item.Title = oneLine(item.Title)
	if change.Tags != nil {
		if item.Tags, err = tidyTags(*change.Tags); err != nil {
			return err
		}
	}
	if err := checkItem(item); err != nil {
		return err
	}
	if item.Status != old.Status {
		if err := checkStatus(tx, item); err != nil {
			return err
		}
	}

	_, err = tx.Exec(`
		UPDATE items SET title = ?, description = ?, done_when = ?, status = ?, priority = ?,
		       size = nullif(?, ''), severity = nullif(?, '')
		WHERE id = ?`,
		item.Title, item.Description, item.DoneWhen, item.Status, item.Priority, item.Size, item.Severity, item.row)
	if err != nil {
		return err
	}
	if err := saveTags(tx, item); err != nil {
		return err
	}

	fields := []struct{ name, before, after string }{
		{"title", old.Title, item.Title},
		{"description", old.Description, item.Description},
		{"done_when", old.DoneWhen, item.DoneWhen},
		{"status", old.Status, item.Status},
		{"priority", old.Priority, item.Priority},
		{"size", old.Size, item.Size},
		{"severity", old.Severity, item.Severity},
		{"tags", strings.Join(old.Tags, ", "), strings.Join(item.Tags, ", ")},
	}
	for _, f := range fields {
		if f.before == f.after {
			continue
		}
		if err := addItemEvent(tx, item, "item", item.row, "changed", f.name, f.before, f.after); err != nil {
			return err
		}
	}

	if item.Status == "dropped" && old.Status != "dropped" {
		if err := closeBlockers(tx, item); err != nil {
			return err
		}
		return dropBelow(tx, item)
	}
	return nil
}

// MoveItem puts an item under parent, just before another item, or last when
// before is empty. An empty parent means the one it already has.
func (s *Store) MoveItem(id, parent, before string) (ItemDetail, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error { return moveItem(tx, id, parent, before) })
	if err != nil {
		return ItemDetail{}, err
	}
	return s.Item(id)
}

func moveItem(tx *sql.Tx, id, parent, before string) error {
	item, err := findItem(tx, id)
	if err != nil {
		return err
	}
	to := item.parentRow
	if parent != "" && !strings.EqualFold(parent, item.Parent) {
		if to, err = checkParent(tx, item.Type, item.Project, parent); err != nil {
			return err
		}
	}

	siblings, err := listItems(tx, "WHERE i.project_id = ? AND i.parent_id IS ? ORDER BY i.position, i.id", item.projectRow, to)
	if err != nil {
		return err
	}
	from := slices.IndexFunc(siblings, func(i Item) bool { return i.row == item.row }) // -1 under a new parent
	if from >= 0 {
		siblings = slices.Delete(siblings, from, from+1)
	}
	place := len(siblings)
	if before != "" {
		place = slices.IndexFunc(siblings, func(i Item) bool { return strings.EqualFold(i.ID, before) })
		if place < 0 {
			return InvalidError{"before", "The item to put it before isn't in the same place. Reload the page."}
		}
	}
	siblings = slices.Insert(siblings, place, item)

	if _, err := tx.Exec("UPDATE items SET parent_id = ? WHERE id = ?", to, item.row); err != nil {
		return err
	}
	for position, sibling := range siblings {
		if _, err := tx.Exec("UPDATE items SET position = ? WHERE id = ? AND position <> ?", position, sibling.row, position); err != nil {
			return err
		}
	}

	if from < 0 {
		moved, err := findItem(tx, id)
		if err != nil {
			return err
		}
		return addItemEvent(tx, item, "item", item.row, "changed", "parent", item.Parent, moved.Parent)
	}
	if from == place {
		return nil // it was already there
	}
	return addItemEvent(tx, item, "item", item.row, "changed", "position", strconv.Itoa(from+1), strconv.Itoa(place+1))
}

// checkItem checks the fields that don't depend on other items.
func checkItem(i Item) error {
	_, known := parentType[i.Type]
	switch {
	case !known:
		return InvalidError{"type", "Choose epic, story, feature, task or bug."}
	case i.Title == "":
		return InvalidError{"title", "Give it a title."}
	case !slices.Contains(statuses, i.Status):
		return InvalidError{"status", "That is not one of the statuses."}
	case !slices.Contains(priorities, i.Priority):
		return InvalidError{"priority", "Choose urgent, high, medium or low."}
	case !slices.Contains(sizes, i.Size):
		return InvalidError{"size", "Choose S, M or L, or leave it empty."}
	case i.Type == "bug" && !slices.Contains(severities, i.Severity):
		return InvalidError{"severity", "Choose critical, major or minor."}
	case i.Type != "bug" && i.Severity != "":
		return InvalidError{"severity", "Only a bug has a severity."}
	case i.DoneWhen != "" && i.Type != "task" && i.Type != "bug":
		return InvalidError{"doneWhen", "Only tasks and bugs have this. Use acceptance criteria instead."}
	}
	return nil
}

// checkParent finds the parent and makes sure an item of this type can go there.
func checkParent(tx *sql.Tx, itemType, key, parent string) (sql.NullInt64, error) {
	none := sql.NullInt64{}
	wanted := parentType[itemType]
	if wanted == "" {
		if parent != "" {
			return none, InvalidError{"parent", "An epic is at the top, so it can't go under another item."}
		}
		return none, nil
	}
	rule := InvalidError{"parent", fmt.Sprintf("A %s goes under %s.", itemType, withArticle(wanted))}
	if parent == "" {
		return none, rule
	}
	above, err := findItem(tx, parent)
	if err != nil {
		return none, err
	}
	switch {
	case above.Project != key:
		return none, InvalidError{"parent", above.ID + " is in another project."}
	case above.Type != wanted:
		return none, rule
	case above.Status == "dropped":
		return none, InvalidError{"parent", above.ID + " is dropped. Bring it back first."}
	}
	return sql.NullInt64{Int64: above.row, Valid: true}, nil
}

// checkStatus applies the rules for reaching a new status.
func checkStatus(tx *sql.Tx, item Item) error {
	if item.Status == "done" && item.Blocked > 0 {
		blockers, err := listBlockers(tx, item.row)
		if err != nil {
			return err
		}
		var open []string
		for _, b := range blockers {
			if b.ResolvedAt == "" {
				open = append(open, strings.TrimSuffix(oneLine(b.Reason), "."))
			}
		}
		return InvalidError{"status", fmt.Sprintf("%s can't be done while it is blocked. Resolve this first: %s.", item.ID, strings.Join(open, "; "))}
	}
	if item.Status == "done" && item.Type == "feature" {
		criteria, err := listCriteria(tx, item.row)
		if err != nil {
			return err
		}
		var left []string
		for _, c := range criteria {
			if !c.Met {
				left = append(left, strings.TrimSuffix(c.Text, "."))
			}
		}
		if len(left) > 0 {
			return InvalidError{"status", fmt.Sprintf("%s can't be done yet. Still to meet: %s.", item.ID, strings.Join(left, "; "))}
		}
	}
	if item.Status != "dropped" && item.Parent != "" {
		above, err := findItem(tx, item.Parent)
		if err != nil {
			return err
		}
		if above.Status == "dropped" {
			return InvalidError{"status", above.ID + " is dropped. Bring it back first."}
		}
	}
	return nil
}

// dropBelow drops the unfinished items under a dropped one. Finished work
// stays done, because it did happen.
func dropBelow(tx *sql.Tx, item Item) error {
	below, err := listItems(tx, `WHERE i.status NOT IN ('done', 'dropped') AND i.id IN (
		WITH RECURSIVE below (id) AS (
			SELECT id FROM items WHERE parent_id = ?
			UNION ALL
			SELECT child.id FROM items child JOIN below ON child.parent_id = below.id
		) SELECT id FROM below) ORDER BY i.id`, item.row)
	if err != nil {
		return err
	}
	for _, b := range below {
		if _, err := tx.Exec("UPDATE items SET status = 'dropped' WHERE id = ?", b.row); err != nil {
			return err
		}
		if err := addItemEvent(tx, b, "item", b.row, "changed", "status", b.Status, "dropped"); err != nil {
			return err
		}
		if err := closeBlockers(tx, b); err != nil {
			return err
		}
	}
	return nil
}

// findItem reads the item with an ID such as LOOM-12.
func findItem(r reader, id string) (Item, error) {
	key, number, _ := strings.Cut(strings.ToUpper(id), "-")
	n, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return Item{}, ErrItemNotFound
	}
	item, err := scanItem(r.QueryRow(selectItem+" WHERE p.key = ? AND i.number = ?", key, n))
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, ErrItemNotFound
	}
	return item, err
}

// listItems reads the items that match the rest of the query.
func listItems(r reader, where string, args ...any) ([]Item, error) {
	rows, err := r.Query(selectItem+" "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanItem(row interface{ Scan(...any) error }) (Item, error) {
	var i Item
	var tags string
	err := row.Scan(&i.row, &i.projectRow, &i.parentRow, &i.ID, &i.Project, &i.Type, &i.Parent,
		&i.Title, &i.Description, &i.DoneWhen, &i.Status, &i.Priority, &i.Size, &i.Severity,
		&tags, &i.CriteriaMet, &i.CriteriaTotal, &i.Blocked, &i.MyMinutes, &i.AgentMinutes)
	i.Tags = []string{}
	if tags != "" {
		i.Tags = strings.Split(tags, ",")
	}
	return i, err
}

// addItemEvent records a change to an item, or to something that belongs to it.
func addItemEvent(tx *sql.Tx, item Item, subject string, subjectRow int64, action, field, before, after string) error {
	return addEvent(tx, item.projectRow, sql.NullInt64{Int64: item.row, Valid: true}, subject, subjectRow, action, field, before, after)
}

// oneLine trims a text and turns line breaks and repeated spaces into one space.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

func withArticle(itemType string) string {
	if itemType == "epic" {
		return "an epic"
	}
	return "a " + itemType
}
