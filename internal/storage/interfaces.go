package storage

import "intellichat/internal/models"

type UserStorage interface {
	SaveUser(user models.User)
	GetUser(userId string) (*models.User, error)
}
