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

	//since it's a 24 hour battery, we need to calculate the hourly data from 00:00 to the current time, rounding the hour to lower interval.
	requestTime := time.Now()
	// midnight := time.Date(requestTime.Year(), requestTime.Month(), requestTime.Day(), 0, 0, 0, 0, requestTime.Location())

	// chunks := strconv.Itoa(int(requestTime.Sub(midnight).Seconds()))
	chunks := "24"
	// fmt.Printf("Time now: %v\n", requestTime)
	// fmt.Printf("chunks passed in the request: %s\n", chunks)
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

	// fmt.Println(request)

	resp, err := client.Do(request)
	if err != nil {
		actLogger.Error("BATTERY: Making Response Error",
			"error", err)
		return nil, BodyBat
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		actLogger.Error("BATTERY: 200 Not Recieved",
			"recieved_code", resp.StatusCode)
		return nil, BodyBat
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		actLogger.Error("BATTERY: io.ReadAll error",
			"error", err)
	}
	var rawvalues BodyBatteryValues
	err = json.Unmarshal(body, &rawvalues)

	if err != nil {
		actLogger.Error("BATTERY:  Unmarshalling error",
			"error", err)
		return nil, BodyBat
	}
	// fmt.Println(rawvalues)
	array := sanitizeAndInsert(rawvalues[0].BodyBatteryValuesArray)
	BodyBat.Current = float64(array[len(array)-1].Value)
	// fmt.Println(array)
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
