package store

import (
	"database/sql"
	"fmt"
	"strings"
	"trello-be/models"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS columns (
			id       TEXT PRIMARY KEY,
			title    TEXT NOT NULL,
			color    TEXT NOT NULL DEFAULT '',
			position DOUBLE PRECISION NOT NULL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS tasks (
			id          TEXT PRIMARY KEY,
			text        TEXT NOT NULL,
			column_id   TEXT NOT NULL REFERENCES columns(id),
			description TEXT NOT NULL DEFAULT '',
			done        BOOLEAN NOT NULL DEFAULT FALSE,
			position    DOUBLE PRECISION NOT NULL DEFAULT 0
		);
		ALTER TABLE columns ADD COLUMN IF NOT EXISTS color TEXT NOT NULL DEFAULT '';
		ALTER TABLE columns ADD COLUMN IF NOT EXISTS position DOUBLE PRECISION NOT NULL DEFAULT 0;
		ALTER TABLE tasks ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';
		ALTER TABLE tasks ADD COLUMN IF NOT EXISTS done BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE tasks ADD COLUMN IF NOT EXISTS position DOUBLE PRECISION NOT NULL DEFAULT 0;
	`)
	return err
}

func (s *Store) GetColumns() ([]models.Column, error) {
	rows, err := s.db.Query(`SELECT id, title, color, position FROM columns ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []models.Column
	for rows.Next() {
		var c models.Column
		if err := rows.Scan(&c.ID, &c.Title, &c.Color, &c.Position); err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

func (s *Store) AddColumn(c models.Column) error {
	_, err := s.db.Exec(
		`INSERT INTO columns (id, title, color, position) VALUES ($1, $2, $3, $4)`,
		c.ID, c.Title, c.Color, c.Position,
	)
	return err
}

func (s *Store) DeleteColumn(id string) (bool, error) {
	_, err := s.db.Exec(`DELETE FROM tasks WHERE column_id = $1`, id)
	if err != nil {
		return false, err
	}
	res, err := s.db.Exec(`DELETE FROM columns WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) UpdateColumnFields(id string, title *string, color *string, position *float64) (bool, error) {
	var setClauses []string
	var args []interface{}
	argIdx := 1

	if title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, *title)
		argIdx++
	}
	if color != nil {
		setClauses = append(setClauses, fmt.Sprintf("color = $%d", argIdx))
		args = append(args, *color)
		argIdx++
	}
	if position != nil {
		setClauses = append(setClauses, fmt.Sprintf("position = $%d", argIdx))
		args = append(args, *position)
		argIdx++
	}
	if len(setClauses) == 0 {
		return true, nil
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE columns SET %s WHERE id = $%d", strings.Join(setClauses, ", "), argIdx)
	res, err := s.db.Exec(query, args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) GetMaxColumnPosition() (float64, error) {
	var pos float64
	err := s.db.QueryRow(`SELECT COALESCE(MAX(position), 0) FROM columns`).Scan(&pos)
	return pos, err
}

func (s *Store) GetTasks(columnID string) ([]models.Task, error) {
	var rows *sql.Rows
	var err error
	if columnID == "" {
		rows, err = s.db.Query(`SELECT id, text, column_id, description, done, position FROM tasks ORDER BY position, id`)
	} else {
		rows, err = s.db.Query(`SELECT id, text, column_id, description, done, position FROM tasks WHERE column_id = $1 ORDER BY position, id`, columnID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Text, &t.ColumnID, &t.Description, &t.Done, &t.Position); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *Store) AddTask(t models.Task) error {
	_, err := s.db.Exec(
		`INSERT INTO tasks (id, text, column_id, description, done, position) VALUES ($1, $2, $3, $4, $5, $6)`,
		t.ID, t.Text, t.ColumnID, t.Description, t.Done, t.Position,
	)
	return err
}

func (s *Store) GetTask(id string) (*models.Task, error) {
	var t models.Task
	err := s.db.QueryRow(
		`SELECT id, text, column_id, description, done, position FROM tasks WHERE id = $1`, id,
	).Scan(&t.ID, &t.Text, &t.ColumnID, &t.Description, &t.Done, &t.Position)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

func (s *Store) DeleteTask(id string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) UpdateTaskFields(id string, text *string, description *string, done *bool, position *float64, columnID *string) (bool, error) {
	var setClauses []string
	var args []interface{}
	argIdx := 1

	if text != nil {
		setClauses = append(setClauses, fmt.Sprintf("text = $%d", argIdx))
		args = append(args, *text)
		argIdx++
	}
	if description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *description)
		argIdx++
	}
	if done != nil {
		setClauses = append(setClauses, fmt.Sprintf("done = $%d", argIdx))
		args = append(args, *done)
		argIdx++
	}
	if position != nil {
		setClauses = append(setClauses, fmt.Sprintf("position = $%d", argIdx))
		args = append(args, *position)
		argIdx++
	}
	if columnID != nil {
		setClauses = append(setClauses, fmt.Sprintf("column_id = $%d", argIdx))
		args = append(args, *columnID)
		argIdx++
	}
	if len(setClauses) == 0 {
		return true, nil
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE tasks SET %s WHERE id = $%d", strings.Join(setClauses, ", "), argIdx)
	res, err := s.db.Exec(query, args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) GetMaxTaskPosition(columnID string) (float64, error) {
	var pos float64
	err := s.db.QueryRow(`SELECT COALESCE(MAX(position), 0) FROM tasks WHERE column_id = $1`, columnID).Scan(&pos)
	return pos, err
}
