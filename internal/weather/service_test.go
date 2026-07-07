package weather

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

type mockProvider struct {
	getForecastURLFn func(ctx context.Context, lat, lon float64) (string, error)
	getForecastFn    func(ctx context.Context, url string) ([]Period, error)
}

func (m *mockProvider) GetForecastURL(ctx context.Context, lat, lon float64) (string, error) {
	return m.getForecastURLFn(ctx, lat, lon)
}

func (m *mockProvider) GetForecast(ctx context.Context, url string) ([]Period, error) {
	return m.getForecastFn(ctx, url)
}

func TestCharacterizeTemp(t *testing.T) {
	tests := []struct {
		temp int
		unit string
		want string
	}{
		{temp: 50, unit: "F", want: "cold"},
		{temp: 54, unit: "F", want: "cold"},
		{temp: 55, unit: "F", want: "moderate"},
		{temp: 70, unit: "F", want: "moderate"},
		{temp: 85, unit: "F", want: "moderate"},
		{temp: 86, unit: "F", want: "hot"},
		{temp: 100, unit: "F", want: "hot"},
		{temp: 10, unit: "C", want: "cold"},
		{temp: 20, unit: "C", want: "moderate"},
		{temp: 35, unit: "C", want: "hot"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d%s", tt.temp, tt.unit), func(t *testing.T) {
			got := characterizeTemp(tt.temp, tt.unit)
			if got != tt.want {
				t.Errorf("characterizeTemp(%d, %s) = %s; want %s", tt.temp, tt.unit, got, tt.want)
			}
		})
	}
}

func TestGetForecastForCoords_Success(t *testing.T) {
	mock := &mockProvider{
		getForecastURLFn: func(ctx context.Context, lat, lon float64) (string, error) {
			return "https://api.weather.gov/gridpoints/TOP/31,80/forecast", nil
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
	res, err := svc.GetForecastForCoords(context.Background(), 39.7456, -97.0892)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.ShortForecast != "Sunny" {
		t.Errorf("expected Sunny, got %s", res.ShortForecast)
	}
	if res.Temperature != 72 {
		t.Errorf("expected 72, got %d", res.Temperature)
	}
	if res.Characterization != "moderate" {
		t.Errorf("expected moderate, got %s", res.Characterization)
	}
}

func TestGetForecastForCoords_Fallbacks(t *testing.T) {
	mock := &mockProvider{
		getForecastURLFn: func(ctx context.Context, lat, lon float64) (string, error) {
			return "https://api.weather.gov/gridpoints/TOP/31,80/forecast", nil
		},
		getForecastFn: func(ctx context.Context, url string) ([]Period, error) {
			return []Period{
				{
					Name:            "Tonight",
					Temperature:     45,
					TemperatureUnit: "F",
					ShortForecast:   "Clear",
				},
			}, nil
		},
	}

	svc := NewService(mock)
	res, err := svc.GetForecastForCoords(context.Background(), 39.7456, -97.0892)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.ShortForecast != "Clear" {
		t.Errorf("expected Clear, got %s", res.ShortForecast)
	}
	if res.Characterization != "cold" {
		t.Errorf("expected cold, got %s", res.Characterization)
	}
}

func TestGetForecastForCoords_Errors(t *testing.T) {
	t.Run("GetForecastURL Error", func(t *testing.T) {
		mock := &mockProvider{
			getForecastURLFn: func(ctx context.Context, lat, lon float64) (string, error) {
				return "", errors.New("nws points api error")
			},
		}
		svc := NewService(mock)
		_, err := svc.GetForecastForCoords(context.Background(), 39.7456, -97.0892)
		if err == nil || !strings.Contains(err.Error(), "nws points api error") {
			t.Errorf("expected points error, got: %v", err)
		}
	})

	t.Run("GetForecast Error", func(t *testing.T) {
		mock := &mockProvider{
			getForecastURLFn: func(ctx context.Context, lat, lon float64) (string, error) {
				return "url", nil
			},
			getForecastFn: func(ctx context.Context, url string) ([]Period, error) {
				return nil, errors.New("nws forecast api error")
			},
		}
		svc := NewService(mock)
		_, err := svc.GetForecastForCoords(context.Background(), 39.7456, -97.0892)
		if err == nil || !strings.Contains(err.Error(), "nws forecast api error") {
			t.Errorf("expected forecast error, got: %v", err)
		}
	})
}
