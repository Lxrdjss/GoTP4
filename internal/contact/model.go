package contact

import "time"

type Contact struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FirstName string    `json:"first_name" gorm:"size:100;not null"`
	LastName  string    `json:"last_name"  gorm:"size:100;not null"`
	Email     string    `json:"email"      gorm:"size:200;uniqueIndex"`
	Phone     string    `json:"phone"      gorm:"size:50"`
	Company   string    `json:"company"    gorm:"size:150"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}