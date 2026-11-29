package main

import (
	"encoding/json"
	"fmt"
	"garminDash/internal/garmin"
	"garminDash/internal/loggers"
	"net/http"

	// "strconv"
	"time"
)

var logger = loggers.InfoLogger()

func PrintTelemetryResponse(steps garmin.Steps, sleep garmin.SleepScore, battery24h []garmin.Battery24h, battery garmin.BodyBattery, heartRate garmin.RestingHeartRate) {
	response := garmin.TelemetryResponse(steps, sleep, battery24h, battery, heartRate)

	data, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		logger.Error("Failed to marshal telemetry:",
			"error", err)
		return
	}

	fmt.Println(string(data))
}

func main() {
	//make the types.
	var accessToken garmin.AccessToken
	var api garmin.APIAccess
	if apiresult := api.Populate(); !apiresult {
		return
	}
	//get the access token
	if tokenResult := accessToken.GetAccessToken(api); !tokenResult {
		logger.Error("Access token problem")
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	stepsDataset := make(garmin.Steps, 7)
	stepsDataset.FillSteps(client, accessToken)
	// PrintStepsTelemetry(stepsDataset)
	jsonForSleep := make(garmin.SleepJson, 7)
	jsonForSleep.FillSleep(client, accessToken.Token)
	var sleepData garmin.SleepScore
	sleepData.FillSleepScore(jsonForSleep)
	batteryDataset, battery := garmin.FillBattery24h(client, accessToken.Token)
	heartRateDataset := garmin.GetHeartRate(client, accessToken.Token)
	PrintTelemetryResponse(stepsDataset, sleepData, batteryDataset, battery, heartRateDataset)

}
