package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Person struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Name string `gorm:"size:255;not null"`

	Biography string `gorm:"type:text"`

	DateOfBirth *time.Time

	ProfileImage string

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (person *Person) BeforeCreate(tx *gorm.DB) error {
	person.ID = uuid.New()
	return nil
}