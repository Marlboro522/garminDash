package garmin

import (
	"encoding/json"
	"fmt"
	"garminDash/internal/loggers"
	"io"
	"net/http"
	"time"
)

var actLogger = loggers.ActivityLogger()

//contact the steps api.

func (steps *Steps) FillSteps(client *http.Client, token AccessToken) {
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -7)
	requestURL := fmt.Sprintf("%s/%s/%s", GarminStepsURL, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	request, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		actLogger.Error("STEPS: Request Error ",
			"error", err)
		return
	}
	request.Header.Set("Authorization", "Bearer "+token.Token)
	request.Header.Set("Accept", "application/json")
	resp, err := client.Do(request)
	if err != nil {
		actLogger.Debug("STEPS: Failed to get a response",
			"error", err,
		)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		actLogger.Error("STEPS: 200 Not Recieved",
			"Recieved", resp.StatusCode)
		return
	}
	//read the body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		actLogger.Debug("STEPS: Body Reading Error",
			"error", err)
		return
	}
	if err := json.Unmarshal(body, steps); err != nil {
		actLogger.Error("STEPS: JSON unmarshalling failed",
			"error", err,
		)
		return
	}
}

// helperFunctions

func fillStepsResponse(data Steps) StepsResponse {
	result := StepsResponse{}

	today := time.Now()
	todayDate := today.Format("2006-01-02")
	startDate := today.AddDate(0, 0, -7).Format("2006-01-02")

	var total float64
	var count int

	for _, step := range data {
		if step.CalendarDate == todayDate {
			result.Current = step.TotalSteps
		} else if step.CalendarDate >= startDate &&
			step.CalendarDate < todayDate {
			total += float64(step.TotalSteps)
			count++
		}
	}

	if count > 0 {
		result.Average7d = total / float64(count)

		if result.Average7d != 0 {
			result.DeltaPercent7d =
				(float64(result.Current) - result.Average7d) /
					result.Average7d * 100
		}
	}

	if count != 7 {
		actLogger.Warn("STEPS: Incomplete seven-day history",
			"days_available", count)
	}

	return result
}

func fillHistory(data Steps) []Step7d {
	today := time.Now()
	todayDate := today.Format("2006-01-02")
	startDate := today.AddDate(0, 0, -7).Format("2006-01-02")

	steps7d := make([]Step7d, 0, 7)

	for _, step := range data {
		if step.CalendarDate >= startDate &&
			step.CalendarDate < todayDate {
			steps7d = append(steps7d, Step7d{
				Date:  step.CalendarDate,
				Value: step.TotalSteps,
			})
		}
	}

	return steps7d
}
