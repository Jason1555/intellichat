package storage

import (
	"database/sql"
	"encoding/json"
	"intellichat/internal/models"

	_ "modernc.org/sqlite"
)

type dataBase struct {
	conn *sql.DB
}

func New(path string) (*dataBase, error) {
	db, err := sql.Open("sqlite", path)

	if err != nil {
		return nil, err
	}

	query := `CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		name TEXT,
		level TEXT,
		topics TEXT,
		goal TEXT		
	);`

	_, err = db.Exec(query)
	return &dataBase{conn: db}, err
}

func (db *dataBase) GetUser(userID string) (*models.User, error) {
	var u models.User
	var topicsJSON string

	query := "SELECT id, name, level, goal, topics FROM users WHERE id = ?"
	err := db.conn.QueryRow(query, userID).Scan(&u.ID, &u.Name, &u.Level, &u.Goal, &topicsJSON)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(topicsJSON), &u.Topics); err != nil {
		return nil, err
	}

	return &u, nil
}

func (db *dataBase) SaveUser(u *models.User) error {
	topicsJSON, err := json.Marshal(u.Topics)
	if err != nil {
		return err
	}

	query := `INSERT OR REPLACE INTO users (id, name, level, goal, topics) VALUES (?, ?, ?, ?, ?)`
	_, err = db.conn.Exec(query, u.ID, u.Name, u.Level, u.Goal, string(topicsJSON))
	return err
}
