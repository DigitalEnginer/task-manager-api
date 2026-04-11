package models

import "time"

type Task struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	Status      string    `gorm:"default:'TODO'" json:"status"` // TODO, IN_PROGRESS, DONE
	Deadline    time.Time `json:"deadline"`
	BoardID     uint      `json:"board_id"`
}
