package models

//Связывается запрос, личность пользователя и ответ учителя для сохранения контекста
type Phrase struct {
	User User   `json:"user"`
	Prompt string `json:"prompt"`
	Answer string `json:"answer"`
}
