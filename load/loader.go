package load

import (
	"errors"
	"time"

	"github.com/Nnamdichukwu/go-elt/config"
	"github.com/google/uuid"

	"github.com/Nnamdichukwu/go-elt/models"
)

func LoadJsonToDb(responses []models.ForHireVehicleModel, batchsize int) error {
	for i := range responses {
		if responses[i].ID == "" {
			responses[i].ID = uuid.New().String()

		}
		responses[i].EtlLoader = "golang"
		responses[i].EtlSyncDate = time.Now()

	}

	result := config.PostgresDB.CreateInBatches(responses, batchsize)
	if result.Error != nil {
		return errors.New("failed to create database connection")

	}
	return nil

}
