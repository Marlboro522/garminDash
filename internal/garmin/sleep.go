package garmin

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

//get the value of sleep score, it is nested as follows.
//sleepScores.overall.value

func (sleepjson *SleepJson) FillSleep(client *http.Client, token string) {
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -6)

	request, err := http.NewRequest(http.MethodGet, GarminSleepURL, nil)
	if err != nil {
		actLogger.Error("SLEEP: Making Request Error", "error", err)
		return
	}

	params := request.URL.Query()
	params.Set("startDate", startDate.Format("2006-01-02"))
	params.Set("endDate", endDate.Format("2006-01-02"))
	request.URL.RawQuery = params.Encode()
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/json")
	// fmt.Println(request)

	resp, err := client.Do(request)
	if err != nil {
		actLogger.Error("SLEEP: Making Response Error", "error", err)
		return
	}
	defer resp.Body.Close()

	//check the status code of the response
	if resp.StatusCode != http.StatusOK {
		actLogger.Error("SLEEP: Status Code Error",
			"recieved_code", resp.StatusCode)
		return
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		actLogger.Error("SLEEP: IO ReadALL error",
			"error", err)
		return
	}
	//marshal the data into sleepjson
	err = json.Unmarshal(data, sleepjson)
	if err != nil {
		actLogger.Error("SLEEP: Unmarshall Error",
			"error", err)
		return
	}
}

func (SleepScore *SleepScore) FillSleepScore(sleepjson SleepJson) {
	if len(sleepjson) == 0 {
		actLogger.Error("SLEEP: Empty struct")
		return
	}
	SleepScore.Current = int32(sleepjson[len(sleepjson)-1].SleepScores.Overall.Value)

	average := 0.0
	for _, data := range sleepjson {
		average += float64(data.SleepScores.Overall.Value)
	}
	SleepScore.Average7d = average / float64(len(sleepjson))

	SleepScore.DeltaPercent7d = ((float64(SleepScore.Current) - SleepScore.Average7d) / SleepScore.Average7d) * 100
}
