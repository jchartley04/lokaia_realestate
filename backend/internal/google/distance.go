package google

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
)

type DistanceResult struct {
	DistanceMiles float64 `json:"distance_miles"`
	DurationMin   float64 `json:"duration_min"`
}

type distanceMatrixResponse struct {
	Rows []struct {
		Elements []struct {
			Distance struct {
				Value int `json:"value"` // meters
			} `json:"distance"`
			Duration struct {
				Value int `json:"value"` // seconds
			} `json:"duration"`
			Status string `json:"status"`
		} `json:"elements"`
	} `json:"rows"`
	Status string `json:"status"`
}

var travelModes = []string{"driving", "walking", "bicycling", "transit"}

// GetDistances fetches distance/duration for all 4 travel modes concurrently.
func GetDistances(originLat, originLng, destLat, destLng float64) (map[string]DistanceResult, error) {
	apiKey := os.Getenv("GOOGLE_MAPS_API_KEY")
	results := make(map[string]DistanceResult)
	var mu sync.Mutex
	var wg sync.WaitGroup
	errCh := make(chan error, len(travelModes))

	for _, mode := range travelModes {
		wg.Add(1)
		go func(mode string) {
			defer wg.Done()

			u := fmt.Sprintf(
				"https://maps.googleapis.com/maps/api/distancematrix/json?origins=%f,%f&destinations=%f,%f&mode=%s&key=%s",
				originLat, originLng, destLat, destLng, mode, apiKey,
			)

			resp, err := http.Get(u)
			if err != nil {
				errCh <- fmt.Errorf("distance matrix %s failed: %w", mode, err)
				return
			}
			defer resp.Body.Close()

			var dmResp distanceMatrixResponse
			if err := json.NewDecoder(resp.Body).Decode(&dmResp); err != nil {
				errCh <- fmt.Errorf("distance matrix %s decode failed: %w", mode, err)
				return
			}

			if dmResp.Status == "OK" && len(dmResp.Rows) > 0 && len(dmResp.Rows[0].Elements) > 0 {
				elem := dmResp.Rows[0].Elements[0]
				if elem.Status == "OK" {
					mu.Lock()
					results[mode] = DistanceResult{
						DistanceMiles: float64(elem.Distance.Value) / 1609.34,
						DurationMin:   float64(elem.Duration.Value) / 60.0,
					}
					mu.Unlock()
				}
			}
		}(mode)
	}

	wg.Wait()
	close(errCh)

	// Return partial results even if some modes fail
	return results, nil
}
