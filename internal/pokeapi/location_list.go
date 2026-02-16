package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ListLocations -
func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	cached, ok := c.cache.Get(url)
	if ok {
		locationsResp := RespShallowLocations{}
		err := json.Unmarshal(cached, &locationsResp)
		if err != nil {
			return RespShallowLocations{}, err
		}
		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowLocations{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}

	locationsResp := RespShallowLocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	c.cache.Add(url, dat)

	return locationsResp, nil
}

// Location Area Details
func (c *Client) LocationArea(locationName string) (LocationDetails, error) {
	if locationName == "" {
		return LocationDetails{}, fmt.Errorf("Location name required")
	}
	url := baseURL + "/location-area/" + locationName

	cached, ok := c.cache.Get(url)
	if ok {
		locationArea := LocationDetails{}
		err := json.Unmarshal(cached, &locationArea)
		if err != nil {
			return LocationDetails{}, err
		}
		return locationArea, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationDetails{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationDetails{}, err
	}
	defer res.Body.Close()

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationDetails{}, err
	}

	locationDetails := LocationDetails{}
	err = json.Unmarshal(dat, &locationDetails)
	if err != nil {
		return LocationDetails{}, err
	}

	c.cache.Add(url, dat)

	return locationDetails, nil
}
