package repositories

import "solid-doodle/backend/models"

type PlayerRepository interface {
	GetAll() ([]models.Player, error)
	GetByID(id string) (*models.Player, error)
}
