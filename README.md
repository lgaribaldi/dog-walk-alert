# Dog Walk Rain Alert

A Go application that checks weather forecasts and sends email notifications when rain is likely during your scheduled dog walking times.
I made it for myself so it defaults to Caxias do Sul, Brazil, but can be configured to check other place. It also uses Sao Paulo time

## Features

- Automatically checks weather forecasts for three daily walk times: 8:30 AM, 4:00 PM, and 10:00 PM
- Sends email alerts 1 hour before each walk if rain probability exceeds threshold
- Uses free Open-Meteo weather API
- Low cost: only requires email SMTP access

## Prerequisites

- Go 1.22 or later
- Email account with SMTP access

## Installation

1. Clone or download this repository
2. Install dependencies:
   ```bash
   go mod download
   ```

## Configuration

Set the following environment variables:

### Required Environment Variables

- `SMTP_USERNAME` - Your email username (e.g., your Gmail address)
- `SMTP_PASSWORD` - Your email password or app password
- `FROM_EMAIL` - Email address to send from (usually same as SMTP_USERNAME)
- `TO_EMAIL` - Email address to receive alerts

### Optional Environment Variables

- `SMTP_HOST` - SMTP server hostname (default: `smtp.gmail.com`)
- `SMTP_PORT` - SMTP server port (default: `587`)
- `LATITUDE` - Location latitude (default: `-29.1681` for Caxias do Sul)
- `LONGITUDE` - Location longitude (default: `-51.1794` for Caxias do Sul)
- `LOCATION` - Location name for email alerts (default: `Caxias do Sul, Brazil`)
- `RAIN_THRESHOLD` - Rain probability threshold in percentage (default: `30.0`)

## Usage

### Running Locally

1. Set environment variables:

   ```bash
   export SMTP_USERNAME="your-email@gmail.com"
   export SMTP_PASSWORD="your-app-password"
   export FROM_EMAIL="your-email@gmail.com"
   export TO_EMAIL="your-email@gmail.com"
   ```

2. Run the application:
   ```bash
   go run main.go
   ```

The application will run continuously and check weather at:

- 7:30 AM (for 8:30 AM walk)
- 3:00 PM (for 4:00 PM walk)
- 9:00 PM (for 10:00 PM walk)

### Building for Production

```bash
go build -o dog-walk-alert main.go
```

### Running as a Service

#### systemd (Linux)

Create `/etc/systemd/system/dog-walk-alert.service`:

```ini
[Unit]
Description=Dog Walk Rain Alert Service
After=network.target

[Service]
Type=simple
User=your-username
WorkingDirectory=/path/to/dog-walk-alert
Environment="ADD_A_LINE=foreachenvvaryouneed"
ExecStart=/path/to/dog-walk-alert/dog-walk-alert
Restart=always
RestartSec=25
StartLimitIntervalSec=60
StartLimitBurst=3

[Install]
WantedBy=multi-user.target
```

Then:

```bash
sudo systemctl daemon-reload
sudo systemctl enable dog-walk-alert
sudo systemctl start dog-walk-alert
```

#### Docker

Create `Dockerfile`:

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o dog-walk-alert main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/dog-walk-alert .
CMD ["./dog-walk-alert"]
```

Build and run:

```bash
docker build -t dog-walk-alert .
docker run -d --name dog-walk-alert \
  -e SMTP_USERNAME="your-email@gmail.com" \
  -e SMTP_PASSWORD="your-app-password" \
  -e FROM_EMAIL="your-email@gmail.com" \
  -e TO_EMAIL="your-email@gmail.com" \
  --restart unless-stopped \
  dog-walk-alert
```

## Troubleshooting

### Email not sending

- Verify SMTP credentials are correct
- Check firewall settings if running on a server
- Verify SMTP port (587 for TLS) is not blocked

### Weather data not available

- Check internet connectivity
- Verify latitude/longitude coordinates are correct
- Open-Meteo API is free but may have rate limits

### Alerts not triggering

- Check logs to see if weather checks are running
- Verify rain threshold is set appropriately
- Ensure timezone is correct (America/Sao_Paulo)
