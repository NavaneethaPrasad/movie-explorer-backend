package models

import "github.com/google/uuid"

type MoviePerson struct {
	MovieID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	PersonID uuid.UUID `gorm:"type:uuid;primaryKey"`
	RoleID   uuid.UUID `gorm:"type:uuid"`
}