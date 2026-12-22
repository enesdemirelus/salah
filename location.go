package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type Place struct {
	Name     string
	Endpoint string
	Query    url.Values
}

type IPInfo struct {
	City    string `json:"city"`
	Region  string `json:"region"`
	Country string `json:"country"`
	Loc     string `json:"loc"`
}

func placeFromAddress(address string) Place {
	return Place{
		Name:     formatPlace(address),
		Endpoint: "timingsByAddress",
		Query:    url.Values{"address": {address}},
	}
}

func placeFromInfo(info IPInfo) (Place, error) {
	latitude, longitude, found := strings.Cut(info.Loc, ",")
	if !found {
		return Place{}, errors.New("no coordinates in response")
	}

	name := "Current location"
	for _, candidate := range []string{info.City, info.Region, info.Country} {
		if candidate != "" {
			name = candidate
			break
		}
	}
	return Place{
		Name:     name,
		Endpoint: "timings",
		Query:    url.Values{"latitude": {latitude}, "longitude": {longitude}},
	}, nil
}

func placeFromIP() (Place, error) {
	resp, err := client.Get("https://ipinfo.io/json")
	if err != nil {
		return Place{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Place{}, fmt.Errorf("status: %s", resp.Status)
	}

	var info IPInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return Place{}, err
	}
	return placeFromInfo(info)
}

func resolvePlace(location string) (Place, error) {
	location = strings.TrimSpace(location)
	if location != "" {
		return placeFromAddress(location), nil
	}

	place, err := placeFromIP()
	if err != nil {
		return Place{}, fmt.Errorf("could not detect your location, try salah -location \"city\": %w", err)
	}
	return place, nil
}
