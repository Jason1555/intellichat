package storage

import "intellichat/internal/models"

type DialogStorage interface {
	PutPhrase(phrase models.Phrase)
	GetPhrases() []models.Phrase
	SetUsername(username string)
}

type UserStorage interface {
	SaveUser(user models.User)
	GetUser(userId string) (*models.User, error)
}
