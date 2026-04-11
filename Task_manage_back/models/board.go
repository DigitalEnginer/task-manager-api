package models

type Board struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Title       string `gorm:"not null" json:"title"`
	Description string `json:"description"`
	Tasks       []Task `gorm:"foreignKey:BoardID;constraint:OnDelete:CASCADE;" json:"tasks"`
}
