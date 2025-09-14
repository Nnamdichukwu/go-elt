package config

import (
	"errors"
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	Database string
}

var PgConfig PostgresConfig

var PostgresDB *gorm.DB

func LoadPostgresConfig() error {
	host, exist := os.LookupEnv("POSTGRES_HOST")
	if !exist {
		return errors.New("environment variable 'POSTGRES_HOST' required")
	}
	port, exist := os.LookupEnv("POSTGRES_PORT")
	if !exist {
		return errors.New("environment variable 'POSTGRES_PORT' required")
	}
	username, exist := os.LookupEnv("POSTGRES_USER")
	if !exist {
		return errors.New("environment variable 'POSTGRES_USER' required")
	}
	password, exist := os.LookupEnv("POSTGRES_PASSWORD")
	if !exist {
		return errors.New("environment variable 'POSTGRES_PASSWORD' required")
	}
	dbName, exist := os.LookupEnv("POSTGRES_DB")
	PgConfig = PostgresConfig{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		Database: dbName,
	}
	return nil

}

func ConnectPostgres(credentials PostgresConfig) error {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		credentials.Host,
		credentials.Username,
		credentials.Password,
		credentials.Database,
		credentials.Port,
	)

	//jdbc:postgresql://192.168.0.38:5432/cbt_therapy
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	PostgresDB = db

	return nil
}
