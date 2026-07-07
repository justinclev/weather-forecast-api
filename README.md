# Weather Forecast API

An HTTP service that fetches today's weather forecast from the National Weather Service (NWS) API.

## Configuration

Configure the service using the following environment variables:

* `PORT` (default: `8080`)
* `NWS_BASE_URL` (default: `https://api.weather.gov`)
* `USER_AGENT` (default: `WeatherForecastAPI/1.0`)
* `CLIENT_TIMEOUT` (default: `10s`)

## Build & Test

To build the binary:
```bash
go build -o server cmd/server/main.go
```

To run the unit tests:
```bash
go test -v ./...
```

## Running & Usage

Start the server:
```bash
PORT=8080 ./server
```

Query the `/weather` endpoint with coordinate parameters:
```bash
curl "http://localhost:8080/weather?lat=39.7456&lon=-97.0892"
```

Response format:
```json
{
  "short_forecast": "Sunny",
  "temperature": 72,
  "temperature_unit": "F",
  "characterization": "moderate"
}
```

## Shortcuts

* No caching of NWS `/points` lookups — each request re-resolves the grid endpoint.
* No rate limiting or retry/backoff on upstream NWS calls.
* Hot/cold/moderate thresholds (<55°F cold, >85°F hot) are a rough heuristic, not season/region-aware.
