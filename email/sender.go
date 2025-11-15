package email

import (
	"fmt"

	"gopkg.in/gomail.v2"
)

// Sender handles email notifications
type Sender struct {
	host     string
	port     int
	username string
	password string
	from     string
	to       string
}

// NewSender creates a new email sender
func NewSender(host string, port int, username, password, from, to string) *Sender {
	return &Sender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		to:       to,
	}
}

// SendRainAlert sends an email notification about potential rain
func (s *Sender) SendRainAlert(walkTime string, rainProbability float64, location string) error {
	subject := fmt.Sprintf("🌧️ Rain Alert: %s%% chance of rain during your %s dog walk", 
		fmt.Sprintf("%.0f", rainProbability), walkTime)
	
	body := fmt.Sprintf(`Hello!

This is your dog walk rain alert.

Location: %s
Walk Time: %s
Rain Probability: %.0f%%

It looks like there's a good chance of rain during your scheduled dog walk. You may want to consider rescheduling or bringing an umbrella!

Stay dry!
`, location, walkTime, rainProbability)

	m := gomail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", s.to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/plain", body)

	d := gomail.NewDialer(s.host, s.port, s.username, s.password)

	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

