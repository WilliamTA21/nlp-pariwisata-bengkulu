package models

type Destinasi struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	Nama      string  `json:"nama_wisata" gorm:"column:nama_wisata"`
	Deskripsi string  `json:"deskripsi"`
	Alamat    string  `json:"alamat"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Harga     float64 `json:"harga_tiket" gorm:"column:harga_tiket"`
	JamBuka   string  `json:"jam_buka" gorm:"column:jam_buka"`
	Rating    float64 `json:"rating" gorm:"column:rating_rata_rata"`
	FotoURL   string  `json:"foto_url" gorm:"column:foto_url"`
	Distance  float64 `json:"jarak_km" gorm:"-"`
}

func (Destinasi) TableName() string {
	return "destinasi"
}
