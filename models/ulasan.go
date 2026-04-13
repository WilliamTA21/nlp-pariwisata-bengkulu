package models

import "time"

type Ulasan struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	DestinasiID uint      `json:"destinasi_id" gorm:"column:destinasi_id"`
	NamaUser    string    `json:"nama_user" gorm:"column:nama_user"`
	Rating      *int      `json:"rating,omitempty" gorm:"column:rating"`
	Komentar    string    `json:"komentar" gorm:"column:komentar"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
}

func (Ulasan) TableName() string {
	return "ulasan"
}
