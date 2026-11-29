package garmin

import "time"

func TelemetryResponse(steps Steps, sleep SleepScore, battery24h []Battery24h, battery BodyBattery, heartRate RestingHeartRate) *FinalTelemetryResponse {
	response := &FinalTelemetryResponse{}
	//Update to the current time.
	response.UpdatedAt = time.Now().Format(time.RFC3339)

	// fill the Metrics struct which in turn needs the Steps(stepsResponse) struct.
	//current gives the steps of today.
	response.Metrics.Steps = fillStepsResponse(steps)
	response.Metrics.Sleep = sleep
	response.Metrics.HeartRate = heartRate
	response.Metrics.BodyBattery = battery

	response.History.Steps7d = fillHistory(steps)
	response.History.BodyBattery24h = battery24h

	return response
}
