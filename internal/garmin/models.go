package garmin

// Shape for Steps Struct
//this is for one data sample.

type Steps []struct {
	CalendarDate  string `json:"calendarDate"`
	TotalSteps    int    `json:"totalSteps"`
	TotalDistance int    `json:"totalDistance"`
	StepGoal      int    `json:"stepGoal"`
}

type StepsResponse struct {
	Current        int     `json:"current"`
	Average7d      float64 `json:"average7d"`
	DeltaPercent7d float64 `json:"deltaPercent7d"`
}

type SleepJson []struct {
	SleepScores struct {
		Overall struct {
			Value int `json:"value"`
		} `json:"overall"`
	} `json:"sleepScores"`
}

type SleepScore struct {
	Current        int32   `json:"current"`
	Average7d      float64 `json:"average7d"`
	DeltaPercent7d float64 `json:"deltaPercent7d"`
}

type BodyBattery struct {
	Current float64 `json:"current"`
}

type RestingHeartRate struct {
	Current        int32   `json:"current"`
	Average7d      float64 `json:"average7d"`
	DeltaPercent7d float64 `json:"deltaPercent7d"`
}
type MetricsResponse struct {
	Steps       StepsResponse    `json:"steps"`
	Sleep       SleepScore       `json:"sleepScore"`
	BodyBattery BodyBattery      `json:"bodyBattery"`
	HeartRate   RestingHeartRate `json:"restingHeartRate"`
}

type Step7d struct {
	Date  string `json:"date"`
	Value int    `json:"value"`
}

type Battery24h struct {
	Time  string `json:"time"`
	Value int    `json:"value"`
}
type HistoryResponse struct {
	Steps7d        []Step7d     `json:"steps7d"`
	BodyBattery24h []Battery24h `json:"bodyBattery24h"`
}

type FinalTelemetryResponse struct {
	UpdatedAt string          `json:"updatedAt"`
	Metrics   MetricsResponse `json:"metrics"`
	History   HistoryResponse `json:"history"`
}
