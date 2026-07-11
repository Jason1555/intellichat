package models

type User struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Level  string   `json:"level"`
	Topics []string `json:"topics"`
	Goal   string   `json:"goal"`
}
