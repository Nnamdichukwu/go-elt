package main

import (
	"fmt"
	"log"

	"github.com/Nnamdichukwu/go-elt/config"
	"github.com/Nnamdichukwu/go-elt/extract"
	"github.com/Nnamdichukwu/go-elt/load"
	"github.com/Nnamdichukwu/go-elt/models"
)

func main() {
	if err := config.LoadEnvVars(); err != nil {
		log.Fatal(err)

	}
	if err := config.ConnectPostgres(config.PgConfig); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connecting to database...")
	sqlDB, err := config.PostgresDB.DB()
	if err != nil {
		log.Fatal("Failed to get raw DB connection:", err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatal("Cannot reach DB:", err)
	}
	fmt.Println("DB ping successful")

	if err := config.PostgresDB.AutoMigrate(&models.ForHireVehicleModel{}); err != nil {
		log.Fatal(err)
	}
	exists := config.PostgresDB.Migrator().HasTable(&models.ForHireVehicleModel{})
	fmt.Println("Table exists?", exists)

	numFetchers := 5
	active := "YES"
	limit := 5000
	batchSize := 1000
	filters := extract.FilterExtraction{
		Active: &active,
		Limit:  &limit,
	}

	extractChan := make(chan []extract.JsonResponse, numFetchers)
	for i := 0; i < numFetchers; i++ {
		go func() {
			req, err := extract.ReadJson(filters, batchSize)
			if err != nil {
				log.Fatal(err)
			}
			extractChan <- req
		}()
		fmt.Println("Number of rows read:", len(extractChan))
	}

	fmt.Println("Fetching Data from the Source...")
	for i := 0; i < numFetchers; i++ {
		resp := <-extractChan
		loadChan := make([]models.ForHireVehicleModel, len(resp))
		for j, r := range resp {
			loadChan[j] = models.ForHireVehicleModel{
				JsonResponse: r,
			}
			fmt.Println("Number of rows to insert:", len(loadChan))
		}
		if err := load.LoadJsonToDb(loadChan, batchSize); err != nil {
			log.Fatal(err)

		}

		fmt.Println("Loading Data from the Source...")
	}

	fmt.Println("Done!")

}
