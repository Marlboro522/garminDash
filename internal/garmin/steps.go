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
	err = json.Unmarshal(body, steps)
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
	//current is the last element of the list.
	current := data[7].TotalSteps
	result.Current = current
	average := 0.00
	for _, element := range data[:7] {
		average += float64(element.TotalSteps)
	}
	average /= 7
	result.Average7d = average
	if average != 0 {
		result.DeltaPercent7d =
			(float64(current) - average) / average * 100
	}
	return result
}

func fillHistory(data Steps) []Step7d {

	steps7d := make([]Step7d, 7)
	for index, step := range data[1:] {
		steps7d[index] = Step7d{
			Date:  step.CalendarDate,
			Value: step.TotalSteps,
		}
	}
	return steps7d
}
