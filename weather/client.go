package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ForecastResponse represents the Open-Meteo API response
type ForecastResponse struct {
	Hourly struct {
		Time                []string  `json:"time"`
		PrecipitationProb   []float64 `json:"precipitation_probability"`
		Precipitation       []float64 `json:"precipitation"`
		Temperature2m       []float64 `json:"temperature_2m"`
		WeatherCode         []int     `json:"weather_code"`
	} `json:"hourly"`
}

// Client handles weather API requests
type Client struct {
	baseURL string
}

// NewClient creates a new weather client
func NewClient() *Client {
	return &Client{
		baseURL: "https://api.open-meteo.com/v1/forecast",
	}
}

// GetPrecipitationProbability fetches the precipitation probability for a specific time
func (c *Client) GetPrecipitationProbability(lat, lon float64, targetTime time.Time) (float64, error) {
	// Format time for API request (UTC)
	startDate := targetTime.Format("2006-01-02")
	endDate := targetTime.Add(24 * time.Hour).Format("2006-01-02")

	url := fmt.Sprintf("%s?latitude=%.4f&longitude=%.4f&hourly=precipitation_probability,precipitation,temperature_2m,weather_code&timezone=America/Sao_Paulo&start_date=%s&end_date=%s",
		c.baseURL, lat, lon, startDate, endDate)

	resp, err := http.Get(url)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch weather data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("weather API returned status %d: %s", resp.StatusCode, string(body))
	}

	var forecast ForecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&forecast); err != nil {
		return 0, fmt.Errorf("failed to decode weather response: %w", err)
	}

	// Find the hour matching targetTime
	// Open-Meteo returns times in the requested timezone
	targetDate := targetTime.Format("2006-01-02")
	targetHour := targetTime.Hour()
	targetMinute := targetTime.Minute()
	
	// Find the closest hour entry (API typically returns hourly data at :00)
	for i, timeStr := range forecast.Hourly.Time {
		// Parse the time string from API (format: 2024-01-15T08:00)
		apiTime, err := time.Parse("2006-01-02T15:04", timeStr)
		if err != nil {
			continue
		}
		
		// Convert to target timezone
		apiTimeInTZ := apiTime.In(targetTime.Location())
		
		// Match same day and hour (API returns hourly data, so we match the hour)
		if apiTimeInTZ.Format("2006-01-02") == targetDate && 
		   apiTimeInTZ.Hour() == targetHour {
			if i < len(forecast.Hourly.PrecipitationProb) {
				return forecast.Hourly.PrecipitationProb[i], nil
			}
		}
	}

	return 0, fmt.Errorf("could not find precipitation data for time %s %02d:%02d", targetDate, targetHour, targetMinute)
}

// WillRain checks if it's likely to rain based on precipitation probability
func WillRain(probability, threshold float64) bool {
	return probability >= threshold
}

