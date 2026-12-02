package main

import (
	"encoding/json"
	"fmt"
	"garminDash/internal/garmin"
	"garminDash/internal/loggers"
	"log"
	"net/http"

	// "strconv"
	"time"
)

var logger = loggers.InfoLogger()

type spyWriter struct {
	http.ResponseWriter
	bytesWritten int
	statusCode   int
}

func (w *spyWriter) Write(p []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytesWritten += n
	return n, err
}
func (w *spyWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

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

var requestLog = loggers.RequestLogger()

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		clientIP := r.Header.Get("X-Real-IP")

		if clientIP == "" {
			clientIP = r.RemoteAddr
		}

		requestLog.Info("Request Received",
			"method", r.Method,
			"path", r.URL.Path,
			"client_ip", clientIP,
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
			"forwarded_for", r.Header.Get("X-Forwarded-For"),
		)

		modifiedResponse := &spyWriter{
			ResponseWriter: w,
		}
		next.ServeHTTP(modifiedResponse, r)

		requestLog.Info("HTTP request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"Response Sent:", modifiedResponse.statusCode,
			"duration", time.Since(start),
		)
	})
}

func main() {

	genLogger := loggers.InfoLogger()

	var accessToken garmin.AccessToken
	var api garmin.APIAccess
	if apiresult := api.Populate(); !apiresult {
		return
	}
	//get the access token
	if !accessToken.GetAccessToken(api) {
		genLogger.Error("Access token problem")
		return
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/telemetry",
		telemetryHandler(client, &accessToken, api))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      requestLogger(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		genLogger.Error("MAIN: ListenAndServe failed",
			"error", err,
		)
	}
}

func telemetryHandler(client *http.Client, accessToken *garmin.AccessToken, api garmin.APIAccess) http.HandlerFunc {
	// make the types.
	return func(w http.ResponseWriter, r *http.Request) {
		//accestoken check
		if !accessToken.GetAccessToken(api) {
			http.Error(w, "Authentication failed",
				http.StatusBadGateway)
			return
		}
		stepsDataset := make(garmin.Steps, 7)
		stepsDataset.FillSteps(client, *accessToken)
		// PrintStepsTelemetry(stepsDataset)
		jsonForSleep := make(garmin.SleepJson, 7)
		jsonForSleep.FillSleep(client, accessToken.Token)
		var sleepData garmin.SleepScore
		sleepData.FillSleepScore(jsonForSleep)
		batteryDataset, battery := garmin.FillBattery24h(client, accessToken.Token)
		heartRateDataset := garmin.GetHeartRate(client, accessToken.Token)
		// PrintTelemetryResponse(stepsDataset, sleepData, batteryDataset, battery, heartRateDataset)

		w.Header().Set("Content-Type", "application/json")
		// Replace this with your actual Garmin telemetry response.
		response := garmin.TelemetryResponse(stepsDataset, sleepData, batteryDataset, battery, heartRateDataset)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Println("Failed to encode response:", err)
		}
	}
}
