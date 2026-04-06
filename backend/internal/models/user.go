package models

import (
	"database/sql"
	"time"
)

type User struct {
	ID        string    `json:"id"`
	GoogleSub string    `json:"google_sub"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type UserWithSubscription struct {
	User
	SubscriptionStatus string     `json:"subscription_status"`
	GraceExpiresAt     *time.Time `json:"grace_expires_at,omitempty"`
}

// UpsertByGoogleSub creates or updates a user by Google subject ID.
func UpsertByGoogleSub(googleSub, email, name string) (*UserWithSubscription, error) {
	var u UserWithSubscription
	var graceExp sql.NullTime

	err := DB.QueryRow(`
		INSERT INTO users (google_sub, email, name)
		VALUES ($1, $2, $3)
		ON CONFLICT (google_sub) DO UPDATE SET email = $2, name = $3
		RETURNING id, google_sub, email, name, role, created_at
	`, googleSub, email, name).Scan(&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Ensure subscription row exists
	_, err = DB.Exec(`
		INSERT INTO subscriptions (user_id, status)
		VALUES ($1, 'NONE')
		ON CONFLICT (user_id) DO NOTHING
	`, u.ID)
	if err != nil {
		return nil, err
	}

	err = DB.QueryRow(`
		SELECT status, grace_expires_at FROM subscriptions WHERE user_id = $1
	`, u.ID).Scan(&u.SubscriptionStatus, &graceExp)
	if err != nil {
		u.SubscriptionStatus = "NONE"
	}
	if graceExp.Valid {
		u.GraceExpiresAt = &graceExp.Time
	}

	return &u, nil
}

// GetByEmail fetches a user by email (used for dev-login).
func GetByEmail(email string) (*UserWithSubscription, error) {
	var u UserWithSubscription
	var graceExp sql.NullTime

	err := DB.QueryRow(`
		SELECT u.id, u.google_sub, u.email, u.name, u.role, u.created_at,
		       COALESCE(s.status, 'NONE'), s.grace_expires_at
		FROM users u
		LEFT JOIN subscriptions s ON s.user_id = u.id
		WHERE u.email = $1
	`, email).Scan(&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Role, &u.CreatedAt,
		&u.SubscriptionStatus, &graceExp)
	if err != nil {
		return nil, err
	}
	if graceExp.Valid {
		u.GraceExpiresAt = &graceExp.Time
	}

	return &u, nil
}

// GetByID fetches a user by their UUID.
func GetByID(id string) (*UserWithSubscription, error) {
	var u UserWithSubscription
	var graceExp sql.NullTime

	err := DB.QueryRow(`
		SELECT u.id, u.google_sub, u.email, u.name, u.role, u.created_at,
		       COALESCE(s.status, 'NONE'), s.grace_expires_at
		FROM users u
		LEFT JOIN subscriptions s ON s.user_id = u.id
		WHERE u.id = $1
	`, id).Scan(&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Role, &u.CreatedAt,
		&u.SubscriptionStatus, &graceExp)
	if err != nil {
		return nil, err
	}
	if graceExp.Valid {
		u.GraceExpiresAt = &graceExp.Time
	}

	return &u, nil
}
