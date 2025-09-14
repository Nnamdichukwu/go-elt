package models

import (
	"github.com/Nnamdichukwu/go-elt/extract"
	"time"
)

type ForHireVehicleModel struct {
	ID           string               `gorm:"primaryKey;type:uuid"`
	JsonResponse extract.JsonResponse `gorm:"embedded"`
	EtlSyncDate  time.Time
	EtlLoader    string
}

func (ForHireVehicleModel) TableName() string {
	return "for_hire_vehicle"
}
