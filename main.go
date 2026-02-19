package main

import (
	"log"
	"math"
	"sort"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 1. Update Model: Tambah field 'Distance' (Jarak)
// Field ini tidak ada di database, tapi kita butuh buat respon JSON (gorm:"-")
type Destinasi struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	Nama      string  `json:"nama_wisata" gorm:"column:nama_wisata"`
	Deskripsi string  `json:"deskripsi"`
	Alamat    string  `json:"alamat"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Harga     float64 `json:"harga_tiket"`
	JamBuka   string  `json:"jam_buka"`
	Rating    float64 `json:"rating" gorm:"column:rating_rata_rata"`
	FotoURL   string  `json:"foto_url"`
	Distance  float64 `json:"jarak_km" gorm:"-"` // Field baru: Jarak dari user
}

func (Destinasi) TableName() string {
	return "destinasi"
}

// 2. Rumus Haversine (Matematika untuk hitung jarak di bumi)
func hitungJarak(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Radius bumi dalam KM
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)

	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c // Hasil dalam Kilometer
}

func main() {
	// Koneksi Database
	dsn := "root:@tcp(127.0.0.1:3306)/db_pariwisata_bengkulu?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Gagal koneksi ke database!", err)
	}

	app := fiber.New()

	// API LAMA (Tetap ada buat fallback kalau GPS mati)
	app.Get("/api/destinasi", func(c *fiber.Ctx) error {
		var destinasi []Destinasi
		db.Find(&destinasi)
		return c.JSON(fiber.Map{"status": "success", "data": destinasi})
	})

	// API BARU: Rekomendasi Terdekat (Sesuai Flowchart)
	// Cara pakai: /api/terdekat?lat=-3.800&long=102.260
	app.Get("/api/terdekat", func(c *fiber.Ctx) error {
		// 1. Tangkap Lokasi User dari URL
		latUser, _ := strconv.ParseFloat(c.Query("lat"), 64)
		longUser, _ := strconv.ParseFloat(c.Query("long"), 64)

		if latUser == 0 || longUser == 0 {
			return c.Status(400).JSON(fiber.Map{"message": "Koordinat user (lat, long) diperlukan!"})
		}

		// 2. Ambil semua data wisata
		var destinasi []Destinasi
		db.Find(&destinasi)

		// 3. Hitung Jarak masing-masing wisata ke User
		for i := range destinasi {
			jarak := hitungJarak(latUser, longUser, destinasi[i].Latitude, destinasi[i].Longitude)
			// Kita bulatkan jadi 2 angka belakang koma biar rapi
			destinasi[i].Distance = math.Round(jarak*100) / 100
		}

		// 4. SORTING: Urutkan dari jarak terkecil (Terdekat) ke Terjauh
		sort.Slice(destinasi, func(i, j int) bool {
			return destinasi[i].Distance < destinasi[j].Distance
		})

		return c.JSON(fiber.Map{
			"status":   "success",
			"user_loc": fiber.Map{"lat": latUser, "long": longUser},
			"data":     destinasi, // List ini sudah urut dari yang terdekat!
		})
	})

	log.Fatal(app.Listen(":8080"))
}
