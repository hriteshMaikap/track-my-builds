package store

// Entry is one thing that happened to an item. It has a comment, a
// decision, a blocker or a change, and the other three are nil.
type Entry struct {
	ID       int64     `json:"id"`
	At       string    `json:"at"`
	Comment  *Comment  `json:"comment,omitempty"`
	Decision *Decision `json:"decision,omitempty"`
	Blocker  *Blocker  `json:"blocker,omitempty"`
	Resolved bool      `json:"resolved"` // for a blocker: resolved here, not raised
	Change   *Change   `json:"change,omitempty"`
}

// Change is one line of an item's history.
type Change struct {
	Actor   string `json:"actor"`
	Subject string `json:"subject"` // item, criterion, effort or commit_link
	Action  string `json:"action"`  // created, changed or removed
	Field   string `json:"field"`
	Before  string `json:"before"`
	After   string `json:"after"`
	About   string `json:"about"` // for a criterion, its text
}

// Timeline lists everything that happened to an item, the newest first.
//
// The history already holds all of it in order, so that decides the order. A
// comment or decision appears once, where it was added, with its present text.
// A blocker appears where it was raised and again where it was resolved.
func (s *Store) Timeline(itemID string) ([]Entry, error) {
	item, err := findItem(s.db, itemID)
	if err != nil {
		return nil, err
	}
	comments, err := listComments(s.db, item.row)
	if err != nil {
		return nil, err
	}
	decisions, err := listDecisions(s.db, "WHERE d.item_id = ?", item.row)
	if err != nil {
		return nil, err
	}
	blockers, err := listBlockers(s.db, item.row)
	if err != nil {
		return nil, err
	}
	commentByRow := map[int64]*Comment{}
	for i := range comments {
		commentByRow[comments[i].ID] = &comments[i]
	}
	decisionByRow := map[int64]*Decision{}
	for i := range decisions {
		decisionByRow[decisions[i].row] = &decisions[i]
	}
	blockerByRow := map[int64]*Blocker{}
	for i := range blockers {
		blockerByRow[blockers[i].ID] = &blockers[i]
	}

	// A removed criterion's number can be used again, so its text is the one
	// last added under that number before this event.
	rows, err := s.db.Query(`
		SELECT e.id, e.at, e.actor, e.subject, e.subject_id, e.action,
		       coalesce(e.field, ''), coalesce(e.old_value, ''), coalesce(e.new_value, ''),
		       coalesce((SELECT made.new_value FROM events made
		                 WHERE e.subject = 'criterion' AND made.item_id = e.item_id AND made.subject = 'criterion'
		                   AND made.subject_id = e.subject_id AND made.action = 'created' AND made.id <= e.id
		                 ORDER BY made.id DESC LIMIT 1), '')
		FROM events e WHERE e.item_id = ? ORDER BY e.id DESC`, item.row)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []Entry{}
	for rows.Next() {
		var entry Entry
		var change Change
		var subjectRow int64
		if err := rows.Scan(&entry.ID, &entry.At, &change.Actor, &change.Subject, &subjectRow, &change.Action,
			&change.Field, &change.Before, &change.After, &change.About); err != nil {
			return nil, err
		}
		written := change.Subject == "comment" || change.Subject == "decision"
		if written && change.Action != "created" {
			continue // the comment or decision itself shows what became of it
		}
		switch change.Subject {
		case "comment":
			entry.Comment = commentByRow[subjectRow]
		case "decision":
			entry.Decision = decisionByRow[subjectRow]
		case "blocker":
			entry.Blocker = blockerByRow[subjectRow]
			entry.Resolved = change.Action == "changed"
		default:
			entry.Change = &change
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
