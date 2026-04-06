package handlers

import (
	"encoding/json"
	"math"
	"net/http"
	"sync"

	"github.com/charlie/lokaia-realestate/backend/internal/cache"
	gmaps "github.com/charlie/lokaia-realestate/backend/internal/google"
	"github.com/charlie/lokaia-realestate/backend/internal/middleware"
	"github.com/charlie/lokaia-realestate/backend/internal/models"
)

type SearchRequest struct {
	Address     string   `json:"address"`
	POITypes    []string `json:"poi_types"`
	RadiusMiles float64  `json:"radius_miles"`
}

type PlaceWithDistances struct {
	Name          string                         `json:"name"`
	Lat           float64                        `json:"lat"`
	Lng           float64                        `json:"lng"`
	Address       string                         `json:"address"`
	GooglePlaceID string                         `json:"google_place_id"`
	Distances     map[string]gmaps.DistanceResult `json:"distances"`
}

type POIResult struct {
	Type   string               `json:"type"`
	Places []PlaceWithDistances `json:"places"`
}

type SearchResponse struct {
	PropertyID string      `json:"property_id"`
	Address    string      `json:"address"`
	Lat        float64     `json:"lat"`
	Lng        float64     `json:"lng"`
	POIResults []POIResult `json:"poi_results"`
}

func Search(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)

	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Address == "" {
		http.Error(w, `{"error":"address is required"}`, http.StatusBadRequest)
		return
	}
	if req.RadiusMiles <= 0 {
		req.RadiusMiles = 5
	}
	if len(req.POITypes) == 0 {
		req.POITypes = []string{"grocery", "schools", "hospitals"}
	}

	// 1. Geocode address
	geo, err := gmaps.Geocode(req.Address)
	if err != nil {
		http.Error(w, `{"error":"geocoding failed: `+err.Error()+`"}`, http.StatusBadGateway)
		return
	}

	// 2. Save property
	prop, err := models.UpsertProperty(userID, geo.FormattedAddress, geo.Lat, geo.Lng)
	if err != nil {
		http.Error(w, `{"error":"failed to save property"}`, http.StatusInternalServerError)
		return
	}

	// 3. Fan out POI searches
	radiusMeters := int(math.Round(req.RadiusMiles * 1609.34))
	poiResults := make([]POIResult, len(req.POITypes))
	var wg sync.WaitGroup

	for i, poiType := range req.POITypes {
		wg.Add(1)
		go func(idx int, pt string) {
			defer wg.Done()

			cacheKey := cache.MakeCacheKey(geo.Lat, geo.Lng, radiusMeters, pt)

			var places []gmaps.Place

			// Check cache
			if cached, ok := cache.Get(cacheKey); ok {
				json.Unmarshal(cached, &places)
			} else {
				var err error
				places, err = gmaps.NearbySearch(geo.Lat, geo.Lng, radiusMeters, pt)
				if err != nil {
					places = []gmaps.Place{}
				}
				cache.Set(cacheKey, places)
			}

			// 4. Get distances for each place (all 4 modes concurrently)
			placesWithDist := make([]PlaceWithDistances, len(places))
			var distWg sync.WaitGroup

			for j, place := range places {
				distWg.Add(1)
				go func(jj int, p gmaps.Place) {
					defer distWg.Done()
					distances, err := gmaps.GetDistances(geo.Lat, geo.Lng, p.Lat, p.Lng)
					if err != nil {
						distances = make(map[string]gmaps.DistanceResult)
					}
					placesWithDist[jj] = PlaceWithDistances{
						Name:          p.Name,
						Lat:           p.Lat,
						Lng:           p.Lng,
						Address:       p.Address,
						GooglePlaceID: p.GooglePlaceID,
						Distances:     distances,
					}
				}(j, place)
			}
			distWg.Wait()

			poiResults[idx] = POIResult{
				Type:   pt,
				Places: placesWithDist,
			}
		}(i, poiType)
	}

	wg.Wait()

	resp := SearchResponse{
		PropertyID: prop.ID,
		Address:    geo.FormattedAddress,
		Lat:        geo.Lat,
		Lng:        geo.Lng,
		POIResults: poiResults,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func SearchHistory(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)

	properties, err := models.GetSearchHistory(userID, 20)
	if err != nil {
		http.Error(w, `{"error":"failed to fetch history"}`, http.StatusInternalServerError)
		return
	}

	if properties == nil {
		properties = []models.Property{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(properties)
}
