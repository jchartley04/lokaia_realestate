package models

import "time"

type Property struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Address   string    `json:"address"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	CreatedAt time.Time `json:"created_at"`
}

// UpsertProperty inserts a property or returns existing one for this user+address.
func UpsertProperty(userID, address string, lat, lng float64) (*Property, error) {
	var p Property
	err := DB.QueryRow(`
		INSERT INTO properties (user_id, address, lat, lng)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, address, lat, lng, created_at
	`, userID, address, lat, lng).Scan(&p.ID, &p.UserID, &p.Address, &p.Lat, &p.Lng, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetSearchHistory returns a user's searched properties, most recent first.
func GetSearchHistory(userID string, limit int) ([]Property, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := DB.Query(`
		SELECT id, user_id, address, lat, lng, created_at
		FROM properties
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var properties []Property
	for rows.Next() {
		var p Property
		if err := rows.Scan(&p.ID, &p.UserID, &p.Address, &p.Lat, &p.Lng, &p.CreatedAt); err != nil {
			return nil, err
		}
		properties = append(properties, p)
	}
	return properties, nil
}
