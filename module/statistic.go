package module

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type Statistics struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	NameItem  string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	CountWith int64     `gorm:"type:bigint;default:0"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

}

func (Statistics) TableName() string {
	return "statistic"
}

// Hooks для GORM
func (s *Statistics) BeforeCreate(tx *gorm.DB) error {
	// Установка значения по умолчанию если CountWith = 0
	if s.CountWith == 0 {
		s.CountWith = 1
	}
	return nil
}

// Методы для работы со статистикой
func (s *Statistics) Increment() {
	s.CountWith++
}

func (s *Statistics) Decrement() {
	if s.CountWith > 0 {
		s.CountWith--
	}
}

func (s *Statistics) Add(value int64) {
	s.CountWith += value
}

func (s *Statistics) Reset() {
	s.CountWith = 0
}

// Валидация
func (s *Statistics) Validate() error {
	if s.NameItem == "" {
		return fmt.Errorf("NameItem cannot be empty")
	}
	if s.CountWith < 0 {
		return fmt.Errorf("CountWith cannot be negative")
	}
	return nil
}
