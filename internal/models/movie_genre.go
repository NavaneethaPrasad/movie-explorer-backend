package models

import "github.com/google/uuid"

type MovieGenre struct {
	MovieID uuid.UUID `gorm:"type:uuid;primaryKey"`
	GenreID uuid.UUID `gorm:"type:uuid;primaryKey"`
}