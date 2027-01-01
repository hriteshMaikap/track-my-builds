package store

import (
	"database/sql"
	"errors"
	"slices"
	"strings"
)

// Comment is a note on an item.
type Comment struct {
	ID        int64  `json:"id"`
	Author    string `json:"author"` // me or agent
	Body      string `json:"body"`
	CreatedAt string `json:"createdAt"`
	EditedAt  string `json:"editedAt"` // empty if it never was
}

// ErrCommentNotFound means there is no comment with that number.
var ErrCommentNotFound = NotFoundError("That comment does not exist.")

// people are the two who can write a comment or make a decision.
var people = []string{"me", "agent"}

const selectComment = "SELECT id, author, body, created_at, coalesce(edited_at, '') FROM comments"

// AddComment adds a comment to an item. An empty author means me.
func (s *Store) AddComment(itemID, author, body string) (Comment, error) {
	var row int64
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		item, err := findItem(tx, itemID)
		if err != nil {
			return err
		}
		if author == "" {
			author = "me"
		}
		if !slices.Contains(people, author) {
			return InvalidError{"author", "A comment is by me or agent."}
		}
		if body, err = tidyComment(body); err != nil {
			return err
		}
		result, err := tx.Exec("INSERT INTO comments (item_id, author, body) VALUES (?, ?, ?)", item.row, author, body)
		if err != nil {
			return err
		}
		if row, err = result.LastInsertId(); err != nil {
			return err
		}
		return addItemEvent(tx, item, "comment", row, "created", "body", "", body)
	})
	if err != nil {
		return Comment{}, err
	}
	return findComment(s.db, row)
}

// EditComment corrects a comment. The old text stays in the history.
func (s *Store) EditComment(id int64, body string) (Comment, error) {
	err := inTransaction(s.db, func(tx *sql.Tx) error {
		old, err := findComment(tx, id)
		if err != nil {
			return err
		}
		if body, err = tidyComment(body); err != nil || body == old.Body {
			return err
		}
		if _, err := tx.Exec("UPDATE comments SET body = ?, edited_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now') WHERE id = ?", body, id); err != nil {
			return err
		}
		var itemRow int64
		if err := tx.QueryRow("SELECT item_id FROM comments WHERE id = ?", id).Scan(&itemRow); err != nil {
			return err
		}
		item, err := scanItem(tx.QueryRow(selectItem+" WHERE i.id = ?", itemRow))
		if err != nil {
			return err
		}
		return addItemEvent(tx, item, "comment", id, "changed", "body", old.Body, body)
	})
	if err != nil {
		return Comment{}, err
	}
	return findComment(s.db, id)
}

func tidyComment(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", InvalidError{"body", "Write something first."}
	}
	return body, nil
}

func findComment(r reader, id int64) (Comment, error) {
	c, err := scanComment(r.QueryRow(selectComment+" WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Comment{}, ErrCommentNotFound
	}
	return c, err
}

func listComments(r reader, itemRow int64) ([]Comment, error) {
	rows, err := r.Query(selectComment+" WHERE item_id = ?", itemRow)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	comments := []Comment{}
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func scanComment(row interface{ Scan(...any) error }) (Comment, error) {
	var c Comment
	err := row.Scan(&c.ID, &c.Author, &c.Body, &c.CreatedAt, &c.EditedAt)
	return c, err
}
