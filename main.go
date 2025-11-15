package main

import (
	"dog-walk-alert/config"
	"dog-walk-alert/email"
	"dog-walk-alert/weather"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"
)

var (
	lastAlertTime = make(map[string]time.Time)
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize clients
	weatherClient := weather.NewClient()
	emailSender := email.NewSender(
		cfg.SMTPHost,
		cfg.SMTPPort,
		cfg.SMTPUsername,
		cfg.SMTPPassword,
		cfg.FromEmail,
		cfg.ToEmail,
	)

	// Set up timezone
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatalf("Failed to load timezone: %v", err)
	}

	// Create cron scheduler
	c := cron.New(cron.WithLocation(loc))

	// Define walk times and their check times (1 hour before)
	walkSchedule := map[string]string{
		"08:30": "07:30", // Check at 7:30 AM for 8:30 AM walk
		"16:00": "15:00", // Check at 3:00 PM for 4:00 PM walk
		"22:00": "21:00", // Check at 9:00 PM for 10:00 PM walk
	}

	// Schedule checks
	for walkTime, checkTime := range walkSchedule {
		walkTime := walkTime
		checkTime := checkTime
		
		// Parse check time to get hour and minute
		checkTimeParsed, err := time.ParseInLocation("15:04", checkTime, loc)
		if err != nil {
			log.Fatalf("Failed to parse check time %s: %v", checkTime, err)
		}
		
		// Cron format: "minute hour day month weekday"
		cronExpr := fmt.Sprintf("%d %d * * *", checkTimeParsed.Minute(), checkTimeParsed.Hour())
		
		_, err = c.AddFunc(cronExpr, func() {
			checkAndAlert(weatherClient, emailSender, cfg, walkTime, loc)
		})
		if err != nil {
			log.Fatalf("Failed to schedule check for %s: %v", walkTime, err)
		}
		log.Printf("Scheduled weather check at %s for walk at %s", checkTime, walkTime)
	}

	// Start cron scheduler
	c.Start()
	log.Println("Dog walk rain alert service started. Waiting for scheduled checks...")

	// Run an initial check if we're close to a walk time
	go runInitialCheck(weatherClient, emailSender, cfg, walkSchedule, loc)

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	c.Stop()
}

func checkAndAlert(wc *weather.Client, es *email.Sender, cfg *config.Config, walkTimeStr string, loc *time.Location) {
	now := time.Now().In(loc)
	
	// Parse walk time for today
	walkTime, err := time.ParseInLocation("15:04", walkTimeStr, loc)
	if err != nil {
		log.Printf("Error parsing walk time %s: %v", walkTimeStr, err)
		return
	}

	// Set to today's date
	today := time.Date(now.Year(), now.Month(), now.Day(), walkTime.Hour(), walkTime.Minute(), 0, 0, loc)
	
	// If the walk time has already passed today, check for tomorrow
	if today.Before(now) {
		today = today.Add(24 * time.Hour)
	}

	log.Printf("Checking weather for walk at %s (in %v)", today.Format("15:04"), time.Until(today))

	// Get precipitation probability
	probability, err := wc.GetPrecipitationProbability(cfg.Latitude, cfg.Longitude, today)
	if err != nil {
		log.Printf("Error fetching weather data: %v", err)
		return
	}

	log.Printf("Precipitation probability for %s: %.1f%%", walkTimeStr, probability)

	// Check if we should alert
	if weather.WillRain(probability, cfg.RainThreshold) {
		// Prevent duplicate alerts (only send once per walk time per day)
		alertKey := today.Format("2006-01-02") + walkTimeStr
		if lastAlert, ok := lastAlertTime[alertKey]; ok && lastAlert.Day() == today.Day() {
			log.Printf("Already sent alert for %s today, skipping", walkTimeStr)
			return
		}

		// Send email alert
		if err := es.SendRainAlert(walkTimeStr, probability, cfg.Location); err != nil {
			log.Printf("Error sending email alert: %v", err)
			return
		}

		lastAlertTime[alertKey] = now
		log.Printf("Rain alert sent for %s walk (%.1f%% chance)", walkTimeStr, probability)
	} else {
		log.Printf("No alert needed - rain probability (%.1f%%) is below threshold (%.1f%%)", 
			probability, cfg.RainThreshold)
	}
}

func runInitialCheck(wc *weather.Client, es *email.Sender, cfg *config.Config, walkSchedule map[string]string, loc *time.Location) {
	// Wait a moment for the service to fully start
	time.Sleep(2 * time.Second)

	now := time.Now().In(loc)
	
	// Check if we're within 2 hours of any walk time
	for walkTimeStr := range walkSchedule {
		walkTime, err := time.ParseInLocation("15:04", walkTimeStr, loc)
		if err != nil {
			continue
		}

		today := time.Date(now.Year(), now.Month(), now.Day(), walkTime.Hour(), walkTime.Minute(), 0, 0, loc)
		
		// If walk time has passed, check tomorrow
		if today.Before(now) {
			today = today.Add(24 * time.Hour)
		}

		// If walk is within 2 hours, check now
		timeUntilWalk := time.Until(today)
		if timeUntilWalk > 0 && timeUntilWalk <= 2*time.Hour {
			log.Printf("Running initial check for upcoming walk at %s", walkTimeStr)
			checkAndAlert(wc, es, cfg, walkTimeStr, loc)
		}
	}
}

