package extract

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type FilterExtraction struct {
	Active *string
	Limit  *int
}
type JsonResponse struct {
	Active               string `json:"active"`
	VehicleLicenseNumber string `json:"vehicle_license_number"`
	Name                 string `json:"name"`
	LicenseType          string `json:"license_type"`
	ExpirationDate       string `json:"expiration_date"`
	PermitLicenseNumber  string `json:"permit_license_number"`
	VehicleVINNumber     string `json:"vehicle_vin_number"`
	WheelchairAccessible string `json:"wheelchair_accessible"`
	CertificationDate    string `json:"certification_date"`
	HackUpDate           string `json:"hack_up_date"`
	VehicleYear          string `json:"vehicle_year"`
	BaseNumber           string `json:"base_number"`
	BaseName             string `json:"base_name"`
	BaseType             string `json:"base_type"`
	Veh                  string `json:"veh"`
	BaseTelephoneNumber  string `json:"base_telephone_number"`
	Website              string `json:"website"`
	BaseAddress          string `json:"base_address"`
	Reason               string `json:"reason"`
	OrderDate            string `json:"order_date"`
	LastDateUpdated      string `json:"last_date_updated"`
	LastTimeUpdated      string `json:"last_time_updated"`
}

func ReadJson(filters FilterExtraction, batchSize int) ([]JsonResponse, error) {
	if filters.Limit != nil {
		defaultLimit := 1000
		filters.Limit = &defaultLimit
	}
	if filters.Active != nil {
		defaultActive := "YES"
		filters.Active = &defaultActive
	}
	url := fmt.Sprintf("https://data.cityofnewyork.us/resource/8wbx-tsch.json?active=%s&$limit=%d", *filters.Active, *filters.Limit)
	fmt.Println(url)
	resp, err := http.Get(url)

	if err != nil {
		return []JsonResponse{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return []JsonResponse{}, fmt.Errorf("invalid status code: %d", resp.StatusCode)
	}
	fmt.Println("I got here")
	decoder := json.NewDecoder(resp.Body)
	tok, err := decoder.Token()
	if err != nil {
		return []JsonResponse{}, err
	}
	if tok != json.Delim('[') {
		return []JsonResponse{}, fmt.Errorf("expected array start, got %v", tok)
	}
	fmt.Println(tok)

	var results []JsonResponse

	for decoder.More() {
		var jsonResponse JsonResponse
		if err := decoder.Decode(&jsonResponse); err != nil {
			return []JsonResponse{}, err
		}

		results = append(results, jsonResponse)
		if len(results) >= batchSize {

			fmt.Println("batch full:", len(results))
			batch := results
			fmt.Println("Number of rows in Reader:", len(results))
			results = results[:0]
			fmt.Println("Reset result count:", len(results))
			time.Sleep(500 * time.Millisecond)
			return batch, nil

		}

	}
	// if there are any extra records left
	if len(results) >= 0 {
		return results, nil
	}

	return []JsonResponse{}, nil
}
