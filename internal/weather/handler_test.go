package weather

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetWeather_Valid(t *testing.T) {
	mock := &mockProvider{
		getForecastURLFn: func(ctx context.Context, lat, lon float64) (string, error) {
			return "url", nil
		},
		getForecastFn: func(ctx context.Context, url string) ([]Period, error) {
			return []Period{
				{
					Name:            "Today",
					Temperature:     72,
					TemperatureUnit: "F",
					ShortForecast:   "Sunny",
				},
			}, nil
		},
	}

	svc := NewService(mock)
	handler := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/weather?lat=39.7456&lon=-97.0892", nil)
	rr := httptest.NewRecorder()

	handler.GetWeather(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var res ForecastResult
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}

	if res.ShortForecast != "Sunny" {
		t.Errorf("expected Sunny, got %s", res.ShortForecast)
	}
}

func TestGetWeather_InvalidMethod(t *testing.T) {
	svc := NewService(&mockProvider{})
	handler := NewHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/weather?lat=39.7456&lon=-97.0892", nil)
	rr := httptest.NewRecorder()

	handler.GetWeather(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rr.Code)
	}
}

func TestGetWeather_MissingParams(t *testing.T) {
	svc := NewService(&mockProvider{})
	handler := NewHandler(svc)

	tests := []string{
		"/weather?lat=39.7456",
		"/weather?lon=-97.0892",
		"/weather",
	}

	for _, url := range tests {
		t.Run(url, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, url, nil)
			rr := httptest.NewRecorder()

			handler.GetWeather(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d", rr.Code)
			}
		})
	}
}

func TestGetWeather_MalformedParams(t *testing.T) {
	svc := NewService(&mockProvider{})
	handler := NewHandler(svc)

	tests := []string{
		"/weather?lat=abc&lon=-97.0892",
		"/weather?lat=39.7456&lon=xyz",
	}

	for _, url := range tests {
		t.Run(url, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, url, nil)
			rr := httptest.NewRecorder()

			handler.GetWeather(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d", rr.Code)
			}
		})
	}
}

func TestGetWeather_ServiceError(t *testing.T) {
	mock := &mockProvider{
		getForecastURLFn: func(ctx context.Context, lat, lon float64) (string, error) {
			return "", errors.New("nws failure")
		},
	}

	svc := NewService(mock)
	handler := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/weather?lat=39.7456&lon=-97.0892", nil)
	rr := httptest.NewRecorder()

	handler.GetWeather(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rr.Code)
	}

	var res map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !strings.Contains(res["error"], "nws failure") {
		t.Errorf("expected error message to contain 'nws failure', got: %s", res["error"])
	}
}
