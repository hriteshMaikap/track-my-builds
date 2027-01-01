package store

import (
	"database/sql"
	"slices"
	"strings"
)

// Tags lists every tag that can be chosen.
func (s *Store) Tags() ([]string, error) {
	rows, err := s.db.Query("SELECT name FROM tags ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tags = append(tags, name)
	}
	return tags, rows.Err()
}

// tidyTags puts tags in small letters and in order, without repeats.
func tidyTags(tags []string) ([]string, error) {
	tidied := []string{}
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if !validTag.MatchString(tag) {
			return nil, InvalidError{"tags", "Use letters, digits and hyphens in a tag, up to 30."}
		}
		tidied = append(tidied, tag)
	}
	slices.Sort(tidied)
	return slices.Compact(tidied), nil
}

// saveTags makes the saved tags match the item's. New names become new tags.
func saveTags(tx *sql.Tx, item Item) error {
	if _, err := tx.Exec("DELETE FROM item_tags WHERE item_id = ?", item.row); err != nil {
		return err
	}
	for _, tag := range item.Tags {
		if _, err := tx.Exec("INSERT INTO tags (name) VALUES (?) ON CONFLICT DO NOTHING", tag); err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO item_tags (item_id, tag_id) SELECT ?, id FROM tags WHERE name = ?", item.row, tag); err != nil {
			return err
		}
	}
	return nil
}
