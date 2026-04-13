package handlers

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"backend-wisata/models"
	"backend-wisata/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type DestinasiHandler struct {
	db *gorm.DB
}

type destinasiListOptions struct {
	MinRating *float64
	MaxHarga  *float64
	SortBy    string
	Order     string
}

type nearestDestinasiOptions struct {
	MinRating *float64
	MaxHarga  *float64
	MaxJarak  *float64
}

type apiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type createUlasanRequest struct {
	NamaUser string `json:"nama_user"`
	Rating   *int   `json:"rating"`
	Komentar string `json:"komentar"`
}

func NewDestinasiHandler(db *gorm.DB) *DestinasiHandler {
	return &DestinasiHandler{db: db}
}

func (h *DestinasiHandler) GetAllDestinasi(c *fiber.Ctx) error {
	options, err := parseDestinasiListOptions(c)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	var destinasi []models.Destinasi
	query := applyDestinasiFilters(h.db.Model(&models.Destinasi{}), options.MinRating, options.MaxHarga)
	if err := query.
		Order(buildListOrderClause(options.SortBy, options.Order)).
		Order("id ASC").
		Find(&destinasi).Error; err != nil {
		return respondError(c, fiber.StatusInternalServerError, "Gagal mengambil data destinasi")
	}

	return respondSuccess(c, fiber.StatusOK, "Berhasil mengambil data destinasi", destinasi)
}

func (h *DestinasiHandler) GetNearestDestinasi(c *fiber.Ctx) error {
	latValue := strings.TrimSpace(c.Query("lat"))
	lngValue := strings.TrimSpace(c.Query("lng"))

	if latValue == "" || lngValue == "" {
		return respondError(c, fiber.StatusBadRequest, "Parameter lat dan lng wajib diisi")
	}

	latUser, err := strconv.ParseFloat(latValue, 64)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "Parameter lat atau lng tidak valid")
	}

	lngUser, err := strconv.ParseFloat(lngValue, 64)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "Parameter lat atau lng tidak valid")
	}

	if latUser < -90 || latUser > 90 {
		return respondError(c, fiber.StatusBadRequest, "Nilai latitude harus berada pada rentang -90 sampai 90")
	}

	if lngUser < -180 || lngUser > 180 {
		return respondError(c, fiber.StatusBadRequest, "Nilai longitude harus berada pada rentang -180 sampai 180")
	}

	options, err := parseNearestDestinasiOptions(c)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	var destinasi []models.Destinasi
	query := applyDestinasiFilters(h.db.Model(&models.Destinasi{}), options.MinRating, options.MaxHarga)
	if err := query.Find(&destinasi).Error; err != nil {
		return respondError(c, fiber.StatusInternalServerError, "Gagal mengambil data destinasi")
	}

	filteredDestinasi := make([]models.Destinasi, 0, len(destinasi))
	for i := range destinasi {
		distance := utils.HaversineDistance(
			latUser,
			lngUser,
			destinasi[i].Latitude,
			destinasi[i].Longitude,
		)
		roundedDistance := utils.RoundDistance(distance)
		if options.MaxJarak != nil && roundedDistance > *options.MaxJarak {
			continue
		}

		destinasi[i].Distance = roundedDistance
		filteredDestinasi = append(filteredDestinasi, destinasi[i])
	}

	sort.Slice(filteredDestinasi, func(i, j int) bool {
		return filteredDestinasi[i].Distance < filteredDestinasi[j].Distance
	})

	return respondSuccess(c, fiber.StatusOK, "Berhasil mengambil destinasi terdekat", filteredDestinasi)
}

func (h *DestinasiHandler) GetDestinasiDetail(c *fiber.Ctx) error {
	destinasiID, err := parseDestinasiID(c.Params("id"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	var destinasi models.Destinasi
	if err := h.db.First(&destinasi, destinasiID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondError(c, fiber.StatusNotFound, "Data destinasi tidak ditemukan")
		}

		return respondError(c, fiber.StatusInternalServerError, "Gagal mengambil detail destinasi")
	}

	var ulasan []models.Ulasan
	if err := h.db.
		Where("destinasi_id = ?", destinasiID).
		Order("created_at DESC").
		Order("id DESC").
		Find(&ulasan).Error; err != nil {
		return respondError(c, fiber.StatusInternalServerError, "Gagal mengambil ulasan destinasi")
	}

	return respondSuccess(c, fiber.StatusOK, "Berhasil mengambil detail destinasi", fiber.Map{
		"destinasi": fiber.Map{
			"id":          destinasi.ID,
			"nama_wisata": destinasi.Nama,
			"deskripsi":   destinasi.Deskripsi,
			"alamat":      destinasi.Alamat,
			"latitude":    destinasi.Latitude,
			"longitude":   destinasi.Longitude,
			"harga_tiket": destinasi.Harga,
			"jam_buka":    destinasi.JamBuka,
			"rating":      destinasi.Rating,
			"foto_url":    destinasi.FotoURL,
		},
		"ulasan": ulasan,
	})
}

func (h *DestinasiHandler) CreateUlasan(c *fiber.Ctx) error {
	destinasiID, err := parseDestinasiID(c.Params("id"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	var request createUlasanRequest
	if err := c.BodyParser(&request); err != nil {
		return respondError(c, fiber.StatusBadRequest, "Body request tidak valid")
	}

	namaUser := strings.TrimSpace(request.NamaUser)
	if namaUser == "" {
		namaUser = "Anonim"
	}

	komentar := strings.TrimSpace(request.Komentar)
	if request.Rating == nil && komentar == "" {
		return respondError(c, fiber.StatusBadRequest, "Rating atau komentar wajib diisi")
	}

	if request.Rating != nil && (*request.Rating < 1 || *request.Rating > 5) {
		return respondError(c, fiber.StatusBadRequest, "Nilai rating harus berada pada rentang 1 sampai 5")
	}

	ulasan := models.Ulasan{
		DestinasiID: destinasiID,
		NamaUser:    namaUser,
		Rating:      request.Rating,
		Komentar:    komentar,
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		var destinasi models.Destinasi
		if err := tx.First(&destinasi, destinasiID).Error; err != nil {
			return err
		}

		if err := tx.Create(&ulasan).Error; err != nil {
			return err
		}

		var rataRata float64
		if err := tx.
			Model(&models.Ulasan{}).
			Where("destinasi_id = ? AND rating IS NOT NULL", destinasiID).
			Select("COALESCE(AVG(rating), 0)").
			Scan(&rataRata).Error; err != nil {
			return err
		}

		if err := tx.
			Model(&models.Destinasi{}).
			Where("id = ?", destinasiID).
			Update("rating_rata_rata", rataRata).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondError(c, fiber.StatusNotFound, "Data destinasi tidak ditemukan")
		}

		return respondError(c, fiber.StatusInternalServerError, "Gagal menambahkan ulasan destinasi")
	}

	return respondSuccess(c, fiber.StatusCreated, "Berhasil menambahkan ulasan destinasi", ulasan)
}

func respondSuccess(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(apiResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func respondError(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(apiResponse{
		Success: false,
		Message: message,
	})
}

func parseDestinasiID(rawID string) (uint, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(rawID), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("ID destinasi tidak valid")
	}

	return uint(id), nil
}

func parseDestinasiListOptions(c *fiber.Ctx) (destinasiListOptions, error) {
	options := destinasiListOptions{
		SortBy: "rating",
		Order:  "desc",
	}

	minRating, err := parseOptionalFloat(c.Query("min_rating"))
	if err != nil {
		return options, errors.New("Parameter min_rating tidak valid")
	}
	if minRating != nil && (*minRating < 0 || *minRating > 5) {
		return options, errors.New("Nilai min_rating harus berada pada rentang 0 sampai 5")
	}

	maxHarga, err := parseOptionalFloat(c.Query("max_harga"))
	if err != nil {
		return options, errors.New("Parameter max_harga tidak valid")
	}
	if maxHarga != nil && *maxHarga < 0 {
		return options, errors.New("Nilai max_harga tidak boleh negatif")
	}

	sortBy := strings.ToLower(strings.TrimSpace(c.Query("sort_by")))
	if sortBy != "" {
		switch sortBy {
		case "rating", "harga", "nama":
			options.SortBy = sortBy
		default:
			return options, errors.New("Parameter sort_by harus berupa rating, harga, atau nama")
		}
	}

	order := strings.ToLower(strings.TrimSpace(c.Query("order")))
	if order != "" {
		switch order {
		case "asc", "desc":
			options.Order = order
		default:
			return options, errors.New("Parameter order harus berupa asc atau desc")
		}
	}

	options.MinRating = minRating
	options.MaxHarga = maxHarga

	return options, nil
}

func parseNearestDestinasiOptions(c *fiber.Ctx) (nearestDestinasiOptions, error) {
	options := nearestDestinasiOptions{}

	minRating, err := parseOptionalFloat(c.Query("min_rating"))
	if err != nil {
		return options, errors.New("Parameter min_rating tidak valid")
	}
	if minRating != nil && (*minRating < 0 || *minRating > 5) {
		return options, errors.New("Nilai min_rating harus berada pada rentang 0 sampai 5")
	}

	maxHarga, err := parseOptionalFloat(c.Query("max_harga"))
	if err != nil {
		return options, errors.New("Parameter max_harga tidak valid")
	}
	if maxHarga != nil && *maxHarga < 0 {
		return options, errors.New("Nilai max_harga tidak boleh negatif")
	}

	maxJarak, err := parseOptionalFloat(c.Query("max_jarak"))
	if err != nil {
		return options, errors.New("Parameter max_jarak tidak valid")
	}
	if maxJarak != nil && *maxJarak < 0 {
		return options, errors.New("Nilai max_jarak tidak boleh negatif")
	}

	options.MinRating = minRating
	options.MaxHarga = maxHarga
	options.MaxJarak = maxJarak

	return options, nil
}

func parseOptionalFloat(rawValue string) (*float64, error) {
	value := strings.TrimSpace(rawValue)
	if value == "" {
		return nil, nil
	}

	parsedValue, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil, err
	}

	return &parsedValue, nil
}

func applyDestinasiFilters(query *gorm.DB, minRating, maxHarga *float64) *gorm.DB {
	if minRating != nil {
		query = query.Where("rating_rata_rata >= ?", *minRating)
	}

	if maxHarga != nil {
		query = query.Where("harga_tiket <= ?", *maxHarga)
	}

	return query
}

func buildListOrderClause(sortBy, order string) string {
	switch sortBy {
	case "harga":
		return "harga_tiket " + order
	case "nama":
		return "nama_wisata " + order
	default:
		return "rating_rata_rata " + order
	}
}
