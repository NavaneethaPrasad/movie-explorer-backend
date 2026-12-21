package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Movie struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Title         string    `gorm:"size:255;not null"`
	OriginalTitle string    `gorm:"size:255"`
	Overview      string    `gorm:"type:text"`

	ReleaseDate time.Time

	Runtime int

	PosterURL   string
	BackdropURL string

	LanguageID uuid.UUID `gorm:"type:uuid"`
	IndustryID uuid.UUID `gorm:"type:uuid"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (movie *Movie) BeforeCreate(tx *gorm.DB) error {
	movie.ID = uuid.New()
	return nil
}