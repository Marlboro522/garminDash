package garmin

import (
	"encoding/json"
	"fmt"

	// "fmt"
	"io"
	"net/http"
	"time"
)

// we need to fill in two structs. one request per each would be good.
/*
type BodyBattery struct {
	Current        float64 `json:"current"`
}
*/

/*
type Battery24h struct {
	Time  string `json:"time"`
	Value int    `json:"value"`
}
*/

// We need another struct to read the rawvalues array returned int the response.
type BodyBatteryValues []struct {
	BodyBatteryValuesArray [][2]int64 `json:"bodyBatteryValuesArray"`
}

func FillBattery24h(client *http.Client, token string) ([]Battery24h, BodyBattery) {

	requestTime := time.Now()
	chunks := "24"

	BodyBat := BodyBattery{}

	request, err := http.NewRequest(http.MethodGet, GarminBatteryURL, nil)
	if err != nil {
		actLogger.Error("BATTERY: Making Request Failed",
			"error", err)
		return nil, BodyBat
	}

	params := request.URL.Query()
	params.Set("startDate", requestTime.Format("2006-01-02"))
	params.Set("endDate", requestTime.Format("2006-01-02"))
	params.Set("chunks", chunks)
	request.URL.RawQuery = params.Encode()

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/json")

	resp, err := client.Do(request)
	if err != nil {
		actLogger.Error("BATTERY: Making Response Error",
			"error", err)
		return nil, BodyBat
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		actLogger.Error("BATTERY: 200 Not Received",
			"received_code", resp.StatusCode)
		return nil, BodyBat
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		actLogger.Error("BATTERY: io.ReadAll error",
			"error", err)
		return nil, BodyBat
	}

	var rawvalues BodyBatteryValues

	if err := json.Unmarshal(body, &rawvalues); err != nil {
		actLogger.Error("BATTERY: Unmarshalling error",
			"error", err)
		return nil, BodyBat
	}

	// Check whether Garmin returned any daily records.
	if len(rawvalues) == 0 {
		actLogger.Warn("BATTERY: No daily records available")
		return nil, BodyBat
	}

	// Check whether Garmin returned any readings.
	if len(rawvalues[0].BodyBatteryValuesArray) == 0 {
		actLogger.Warn("BATTERY: No Body Battery readings available")
		return nil, BodyBat
	}

	array := sanitizeAndInsert(rawvalues[0].BodyBatteryValuesArray)

	// Sanitization may produce an empty result.
	if len(array) == 0 {
		actLogger.Warn("BATTERY: No usable hourly readings")
		return nil, BodyBat
	}

	BodyBat.Current = float64(array[len(array)-1].Value)

	return array, BodyBat
}

func sanitizeAndInsert(rawValues [][2]int64) []Battery24h {
	loc, err := time.LoadLocation("America/Denver")
	if err != nil {
		return nil
	}

	now := time.Now().In(loc)

	midnight := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0,
		loc,
	)

	result := make([]Battery24h, 0, 24)

	for hour := 0; hour <= now.Hour(); hour++ {
		boundary := time.Date(
			now.Year(), now.Month(), now.Day(),
			hour, 0, 0, 0,
			loc,
		)

		var selected int64
		var latestTimestamp int64
		found := false

		for _, reading := range rawValues {
			timestamp := reading[0]

			if timestamp < midnight.UnixMilli() ||
				timestamp > boundary.UnixMilli() {
				continue
			}

			if !found || timestamp > latestTimestamp {
				latestTimestamp = timestamp
				selected = reading[1]
				found = true
			}
		}

		if found {
			result = append(result, Battery24h{
				Time:  fmt.Sprintf("%02d:00", hour),
				Value: int(selected),
			})
		}
	}

	return result
}
