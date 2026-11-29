package garmin

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func GetHeartRate(client *http.Client, token string) RestingHeartRate {
	result := RestingHeartRate{}

	var temp struct {
		RestingHeartRate                 int32 `json:"restingHeartRate"`
		LastSevenDaysAvgRestingHeartRate int32 `json:"lastSevenDaysAvgRestingHeartRate"`
	}

	req, err := http.NewRequest(http.MethodGet, GarminHeartURL, nil)

	if err != nil {
		actLogger.Error("HEART: Making Request Failed",
			"error", err)
		return result
	}
	date := time.Now().Format("2006-01-02")

	params := req.URL.Query()

	params.Set("date", date)
	req.URL.RawQuery = params.Encode()
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		actLogger.Error("HEART: Making Response Error",
			"error", err)
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		actLogger.Error("HEART: 200 Not Recieved",
			"recieved_code", resp.StatusCode)
		return result
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		actLogger.Error("HEART: io.ReadAll error",
			"error", err)
		return result
	}

	if err := json.Unmarshal(body, &temp); err != nil {
		actLogger.Error("HEART: JSON Unmarshal Error", "error", err)
		return result
	}
	result.Current = temp.RestingHeartRate
	result.Average7d = float64(temp.LastSevenDaysAvgRestingHeartRate)
	if result.Average7d != 0 {
		result.DeltaPercent7d =
			((float64(result.Current) - result.Average7d) /
				result.Average7d) * 100
	}

	return result
}
