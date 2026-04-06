package google

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

type Place struct {
	Name          string  `json:"name"`
	Lat           float64 `json:"lat"`
	Lng           float64 `json:"lng"`
	Address       string  `json:"address"`
	GooglePlaceID string  `json:"google_place_id"`
}

// POI type to Google Places API type mapping
var poiTypeMapping = map[string]string{
	"grocery":        "supermarket",
	"schools":        "school",
	"hospitals":      "hospital",
	"urgent_care":    "doctor",
	"pharmacies":     "pharmacy",
	"gas_stations":   "gas_station",
	"parks":          "park",
	"gyms":           "gym",
	"restaurants":    "restaurant",
	"coffee_shops":   "cafe",
	"shopping_malls": "shopping_mall",
	"transit_stops":  "transit_station",
	"worship":        "church",
	"banks":          "bank",
	"post_office":    "post_office",
}

type placesResponse struct {
	Results []struct {
		Name     string `json:"name"`
		PlaceID  string `json:"place_id"`
		Geometry struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
		Vicinity string `json:"vicinity"`
	} `json:"results"`
	Status string `json:"status"`
}

// NearbySearch queries Google Places API for POIs near a location.
func NearbySearch(lat, lng float64, radiusMeters int, poiType string) ([]Place, error) {
	apiKey := os.Getenv("GOOGLE_MAPS_API_KEY")

	// Map our POI type to Google's type, or use as keyword for custom types
	googleType, mapped := poiTypeMapping[poiType]

	var u string
	if mapped {
		u = fmt.Sprintf("https://maps.googleapis.com/maps/api/place/nearbysearch/json?location=%f,%f&radius=%d&type=%s&key=%s",
			lat, lng, radiusMeters, googleType, apiKey)
	} else {
		// Custom POI — use keyword search
		u = fmt.Sprintf("https://maps.googleapis.com/maps/api/place/nearbysearch/json?location=%f,%f&radius=%d&keyword=%s&key=%s",
			lat, lng, radiusMeters, url.QueryEscape(poiType), apiKey)
	}

	resp, err := http.Get(u)
	if err != nil {
		return nil, fmt.Errorf("places request failed: %w", err)
	}
	defer resp.Body.Close()

	var result placesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("places decode failed: %w", err)
	}

	var places []Place
	for _, r := range result.Results {
		places = append(places, Place{
			Name:          r.Name,
			Lat:           r.Geometry.Location.Lat,
			Lng:           r.Geometry.Location.Lng,
			Address:       r.Vicinity,
			GooglePlaceID: r.PlaceID,
		})
		// Limit to top 5 results per category
		if len(places) >= 5 {
			break
		}
	}

	return places, nil
}
