package weather

import (
	"context"
	"fmt"
	"strings"
)

type ForecastProvider interface {
	GetForecastURL(ctx context.Context, lat, lon float64) (string, error)
	GetForecast(ctx context.Context, forecastURL string) ([]Period, error)
}

type Service struct {
	provider ForecastProvider
}

func NewService(provider ForecastProvider) *Service {
	return &Service{
		provider: provider,
	}
}

func (s *Service) GetForecastForCoords(ctx context.Context, lat, lon float64) (*ForecastResult, error) {
	forecastURL, err := s.provider.GetForecastURL(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("failed to get forecast URL: %w", err)
	}

	periods, err := s.provider.GetForecast(ctx, forecastURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get forecast periods: %w", err)
	}

	if len(periods) == 0 {
		return nil, fmt.Errorf("no forecast periods returned")
	}

	var todayPeriod *Period
	for _, p := range periods {
		if strings.EqualFold(p.Name, "today") {
			todayPeriod = &p
			break
		}
	}

	if todayPeriod == nil {
		todayPeriod = &periods[0]
	}

	char := characterizeTemp(todayPeriod.Temperature, todayPeriod.TemperatureUnit)

	return &ForecastResult{
		ShortForecast:    todayPeriod.ShortForecast,
		Temperature:      todayPeriod.Temperature,
		TemperatureUnit:  todayPeriod.TemperatureUnit,
		Characterization: char,
	}, nil
}

func characterizeTemp(temp int, unit string) string {
	fTemp := temp
	if strings.EqualFold(unit, "C") {
		fTemp = int(float64(temp)*9.0/5.0 + 32.0)
	}
	if fTemp < 55 {
		return "cold"
	} else if fTemp > 85 {
		return "hot"
	}
	return "moderate"
}
