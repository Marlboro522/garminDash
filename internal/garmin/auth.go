package garmin

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"garminDash/internal/loggers"

	"github.com/joho/godotenv"
)

// types
type AccessToken struct {
	Token     string
	ExpiresAt time.Time
}

type APIAccess struct {
	APIKey      string
	AccessToken AccessToken
}

type TokenClaims struct {
	Iat int64 `json:"iat"`
	Exp int64 `json:"exp"`
}

var authLogger = loggers.AuthLogger()

// Populate the AccessToken and API access struct
func (apiAccess *APIAccess) Populate() bool {

	// Load .env if available (local development).
	if err := godotenv.Load(); err != nil {
		authLogger.Debug("No .env file found, using system environment variables")
	}

	// Read the API key from the environment.
	apiAccess.APIKey = os.Getenv("API_KEY")

	if apiAccess.APIKey == "" {
		authLogger.Error("API KEY NOT FOUND")
		return false
	}

	return true
}

// if the token is invalid, request a new token,
func (accessToken *AccessToken) GetAccessToken(api APIAccess) bool {

	if !accessToken.valid() || accessToken.Token == "" {
		//get a new token
		client := &http.Client{
			Timeout: 10 * time.Second,
		}
		request, err := http.NewRequest(http.MethodPost, GarminTokenURL, nil)
		if err != nil {
			authLogger.Debug("Request failed.",
				"error", err)
			return false
		}
		request.Header.Set("Authorization", "ApiKey "+api.APIKey)
		// request.Header.Set("Accept","application/json")

		resp, err := client.Do(request)
		if err != nil {
			authLogger.Debug("Failed to get a response",
				"error", err,
			)
			return false
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			authLogger.Debug("Token request rejected",
				"status", resp.StatusCode,
			)
			return false
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			authLogger.Debug("Body Reading Error",
				"error", err)
			return false
		}

		accessToken.Token = strings.TrimSpace(string(body))

		//split the token into its parts of JWT
		tokenSplits := strings.Split(accessToken.Token, ".")
		// fmt.Printf("%s is the part of the jwt\n", tokenSplits[1])
		decodedPart, err := base64.RawURLEncoding.DecodeString(tokenSplits[1])
		if err != nil {
			authLogger.Error("decoding failed",
				"error", err)
		}
		var claims TokenClaims
		err = json.Unmarshal(decodedPart, &claims)
		if err != nil {
			authLogger.Error("Unmarshall error",
				"error:", err)
		}
		accessToken.ExpiresAt = time.Unix(claims.Exp, 0)
		authLogger.Info("New Access token Created")
		return true
	}
	authLogger.Info("Using the existing token")

	return true
}

func (accessToken AccessToken) valid() bool {
	// if time now is with in 5 minutes of the expiration then we are good.
	timeNow := time.Now()
	return timeNow.Before(accessToken.ExpiresAt)
}
