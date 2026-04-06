package cache

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/charlie/lokaia-realestate/backend/internal/models"
)

const cacheTTL = 24 * time.Hour

func MakeCacheKey(lat, lng float64, radiusMeters int, poiType string) string {
	raw := fmt.Sprintf("%.6f,%.6f,%d,%s", lat, lng, radiusMeters, poiType)
	hash := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", hash)
}

func Get(cacheKey string) (json.RawMessage, bool) {
	var response json.RawMessage
	var expiresAt time.Time

	err := models.DB.QueryRow(`
		SELECT response, expires_at FROM poi_cache WHERE cache_key = $1
	`, cacheKey).Scan(&response, &expiresAt)

	if err == sql.ErrNoRows || err != nil {
		return nil, false
	}

	if time.Now().After(expiresAt) {
		// Expired — delete and return miss
		models.DB.Exec("DELETE FROM poi_cache WHERE cache_key = $1", cacheKey)
		return nil, false
	}

	return response, true
}

func Set(cacheKey string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	_, err = models.DB.Exec(`
		INSERT INTO poi_cache (cache_key, response, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (cache_key) DO UPDATE SET response = $2, expires_at = $3
	`, cacheKey, jsonData, time.Now().Add(cacheTTL))

	return err
}
