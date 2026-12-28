package geonames_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/qba73/geonames"
)

func TestGetWeatherStations(t *testing.T) {
	t.Parallel()

	requestURI := make(chan string, 1)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("got method %s, want GET", r.Method)
		}
		requestURI <- r.RequestURI
		fmt.Fprint(w, `{"weatherObservations":[
			{"stationName":"Dublin","ICAO":"EIDW","countryCode":"IE","lat":53.42,"lng":-6.27,
			 "datetime":"2024-01-02 12:00:00","observation":"EIDW 021200Z 24010KT CAVOK 10/05 Q1013"},
			{"stationName":"Cork","ICAO":"EICK","lat":51.84,"lng":-8.49}
		]}`)
	}))
	defer ts.Close()

	client := geonames.NewClient("a+b")
	client.BaseURL = ts.URL
	bounds := geonames.BoundingBox{North: 55.25, South: 51, East: -5, West: -10.75}
	got, err := client.GetWeatherStations(context.Background(), bounds, 2)
	if err != nil {
		t.Fatal(err)
	}
	verifyURIs("/weatherJSON?north=55.25&south=51&east=-5&west=-10.75&maxRows=2&username=a%2Bb", <-requestURI, t)
	want := []geonames.WeatherObservation{
		{
			StationName: "Dublin", ICAO: "EIDW", CountryCode: "IE",
			Position: geonames.Position{Lat: 53.42, Lng: -6.27},
			Datetime: "2024-01-02 12:00:00", Observation: "EIDW 021200Z 24010KT CAVOK 10/05 Q1013",
		},
		{StationName: "Cork", ICAO: "EICK", Position: geonames.Position{Lat: 51.84, Lng: -8.49}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("weather observations (-want +got):\n%s", diff)
	}
}

func TestGetWeatherStationsEmptyAndErrors(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		code    int
		body    string
		wantErr bool
	}{
		{"empty", 200, `{"weatherObservations":[]}`, false},
		{"service error", 200, `{"status":{"value":10,"message":"invalid username"}}`, true},
		{"invalid JSON", 200, `{`, true},
		{"HTTP error", 503, `{}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.body)
			}))
			defer ts.Close()
			client := geonames.NewClient("DummyUser")
			client.BaseURL = ts.URL
			got, err := client.GetWeatherStations(context.Background(), geonames.BoundingBox{}, 1)
			if (err != nil) != tc.wantErr || len(got) != 0 {
				t.Errorf("got %v, %v, want no stations and error=%t", got, err, tc.wantErr)
			}
		})
	}
}

func TestGetWeatherStationsRejectsInvalidLimit(t *testing.T) {
	t.Parallel()
	client := geonames.Client{}
	if _, err := client.GetWeatherStations(context.Background(), geonames.BoundingBox{}, 0); err == nil {
		t.Error("expected error for zero limit")
	}
}
