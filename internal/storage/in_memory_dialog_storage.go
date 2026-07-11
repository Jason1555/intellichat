package storage

import (
	"intellichat/internal/ai"
	"intellichat/internal/models"
	"log"
)

type inMemoryDialogStorage struct {
	dialog []models.Phrase
	username string
}

func NewInMemoryDialogStorage() DialogStorage {
	return &inMemoryDialogStorage {
		dialog: []models.Phrase{},
	}
}

func (s *inMemoryDialogStorage) PutPhrase(phrase models.Phrase) {
	s.dialog = append(s.dialog, phrase)
}

func (s *inMemoryDialogStorage) GetPhrases() []models.Phrase {
	return s.dialog
}

func (s *inMemoryDialogStorage) SetUsername(username string) {
	s.username = username
}

func (s *inMemoryDialogStorage) Clear() {
	if len(s.dialog) > 10 {
		_, err := ai.Ask(`/clear`)
		if err != nil {
			log.Printf("Failed to clear dialog: %v", err)
		}
	}
}
