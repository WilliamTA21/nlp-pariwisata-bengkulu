package config

import (
	"fmt"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDB() (*gorm.DB, error) {
	host, err := getRequiredEnv("DB_HOST")
	if err != nil {
		return nil, err
	}

	port, err := getRequiredEnv("DB_PORT")
	if err != nil {
		return nil, err
	}

	user, err := getRequiredEnv("DB_USER")
	if err != nil {
		return nil, err
	}

	name, err := getRequiredEnv("DB_NAME")
	if err != nil {
		return nil, err
	}

	password := os.Getenv("DB_PASSWORD")

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user,
		password,
		host,
		port,
		name,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

func getRequiredEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("environment variable %s belum diatur", key)
	}

	return value, nil
}
