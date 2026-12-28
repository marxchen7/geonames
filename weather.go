package geonames

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// BoundingBox specifies latitude and longitude limits in decimal degrees.
type BoundingBox struct {
	North, South, East, West float64
}

// WeatherObservation identifies a station and its latest weather report.
type WeatherObservation struct {
	Position
	StationName string `json:"stationName"`
	ICAO        string `json:"ICAO"`
	CountryCode string `json:"countryCode"`
	Datetime    string `json:"datetime"`
	Observation string `json:"observation"`
}

// GetWeatherStations returns the most recent observation for each station
// within bounds, up to maxResults stations.
func (c Client) GetWeatherStations(ctx context.Context, bounds BoundingBox, maxResults int) ([]WeatherObservation, error) {
	if maxResults < 1 {
		return nil, fmt.Errorf("invalid max results: %d", maxResults)
	}
	params := url.Values{
		"north":    {strconv.FormatFloat(bounds.North, 'f', -1, 64)},
		"south":    {strconv.FormatFloat(bounds.South, 'f', -1, 64)},
		"east":     {strconv.FormatFloat(bounds.East, 'f', -1, 64)},
		"west":     {strconv.FormatFloat(bounds.West, 'f', -1, 64)},
		"maxRows":  {strconv.Itoa(maxResults)},
		"username": {c.UserName},
	}
	var response struct {
		Observations []WeatherObservation `json:"weatherObservations"`
		Status       *struct {
			Value   int    `json:"value"`
			Message string `json:"message"`
		} `json:"status"`
	}
	if err := c.get(ctx, c.BaseURL+"/weatherJSON?"+params.Encode(), &response); err != nil {
		return nil, err
	}
	if response.Status != nil {
		return nil, fmt.Errorf("weatherJSON status %d: %s", response.Status.Value, response.Status.Message)
	}
	return response.Observations, nil
}

// GetWeatherStations lists weather stations using the GEONAMES_USER environment variable.
func GetWeatherStations(bounds BoundingBox, maxResults int) ([]WeatherObservation, error) {
	return ClientFromEnv.GetWeatherStations(context.Background(), bounds, maxResults)
}
