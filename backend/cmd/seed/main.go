package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://lokaia:lokaia_dev@localhost:5432/lokaia?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("failed to connect to db:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping db:", err)
	}

	fmt.Println("Connected to database. Seeding...")

	// Truncate all tables
	tables := []string{"property_analytics", "poi_cache", "properties", "subscriptions", "users"}
	for _, t := range tables {
		if _, err := db.Exec(fmt.Sprintf("TRUNCATE TABLE %s CASCADE", t)); err != nil {
			log.Fatalf("failed to truncate %s: %v", t, err)
		}
	}
	fmt.Println("Tables truncated.")

	// Insert test users
	freeUserID := ""
	premiumUserID := ""

	err = db.QueryRow(`
		INSERT INTO users (google_sub, email, name, role)
		VALUES ('google-sub-free', 'free@test.com', 'Free User', 'USER')
		RETURNING id
	`).Scan(&freeUserID)
	if err != nil {
		log.Fatal("failed to insert free user:", err)
	}

	err = db.QueryRow(`
		INSERT INTO users (google_sub, email, name, role)
		VALUES ('google-sub-premium', 'premium@test.com', 'Premium Realtor', 'REALTOR')
		RETURNING id
	`).Scan(&premiumUserID)
	if err != nil {
		log.Fatal("failed to insert premium user:", err)
	}

	// Subscription for premium user
	_, err = db.Exec(`
		INSERT INTO subscriptions (user_id, status, current_period_end)
		VALUES ($1, 'ACTIVE', NOW() + INTERVAL '30 days')
	`, premiumUserID)
	if err != nil {
		log.Fatal("failed to insert subscription:", err)
	}

	// Subscription placeholder for free user
	_, err = db.Exec(`
		INSERT INTO subscriptions (user_id, status)
		VALUES ($1, 'NONE')
	`, freeUserID)
	if err != nil {
		log.Fatal("failed to insert free subscription:", err)
	}

	fmt.Println("Users seeded.")

	// Sample properties
	type seedProperty struct {
		address         string
		lat, lng        float64
		userID          string
		floodZone       string
		floodRisk       string
		wildfireRisk    string
		constructionYr  int
		fireIncidents   string
		permits         string
		marketValues    string
	}

	properties := []seedProperty{
		{
			address: "1100 Congress Ave, Austin, TX 78701", lat: 30.2747, lng: -97.7404, userID: freeUserID,
			floodZone: "Zone X", floodRisk: "Low", wildfireRisk: "Moderate", constructionYr: 1985,
			fireIncidents: `[
				{"date":"2022-06-15","type":"structure","distance_miles":0.3,"description":"Kitchen fire in adjacent building"},
				{"date":"2021-09-02","type":"wildfire","distance_miles":12.5,"description":"Bastrop County wildfire"}
			]`,
			permits: `[
				{"date":"2019-03-10","type":"renovation","description":"Full kitchen remodel"},
				{"date":"2022-11-01","type":"electrical","description":"Panel upgrade to 200A"}
			]`,
			marketValues: `[
				{"year":2014,"value":285000},{"year":2015,"value":298000},{"year":2016,"value":315000},
				{"year":2017,"value":340000},{"year":2018,"value":365000},{"year":2019,"value":390000},
				{"year":2020,"value":410000},{"year":2021,"value":475000},{"year":2022,"value":520000},
				{"year":2023,"value":505000},{"year":2024,"value":515000}
			]`,
		},
		{
			address: "1600 Larimer St, Denver, CO 80202", lat: 39.7478, lng: -104.9997, userID: premiumUserID,
			floodZone: "Zone AE", floodRisk: "High", wildfireRisk: "High", constructionYr: 1962,
			fireIncidents: `[
				{"date":"2023-01-20","type":"structure","distance_miles":0.1,"description":"Electrical fire in basement"},
				{"date":"2022-12-30","type":"wildfire","distance_miles":8.0,"description":"Marshall Fire proximity"},
				{"date":"2020-08-15","type":"wildfire","distance_miles":25.0,"description":"Cameron Peak Fire smoke impact"},
				{"date":"2019-05-10","type":"structure","distance_miles":0.5,"description":"Grease fire at neighboring restaurant"}
			]`,
			permits: `[
				{"date":"2018-06-20","type":"structural","description":"Foundation repair and waterproofing"},
				{"date":"2021-02-14","type":"plumbing","description":"Full re-pipe copper to PEX"},
				{"date":"2023-04-01","type":"roofing","description":"Complete roof replacement - hail damage"}
			]`,
			marketValues: `[
				{"year":2014,"value":220000},{"year":2015,"value":245000},{"year":2016,"value":270000},
				{"year":2017,"value":310000},{"year":2018,"value":345000},{"year":2019,"value":360000},
				{"year":2020,"value":375000},{"year":2021,"value":430000},{"year":2022,"value":465000},
				{"year":2023,"value":450000},{"year":2024,"value":460000}
			]`,
		},
		{
			address: "200 S Biscayne Blvd, Miami, FL 33131", lat: 25.7743, lng: -80.1890, userID: premiumUserID,
			floodZone: "Zone AE", floodRisk: "High", wildfireRisk: "Low", constructionYr: 2005,
			fireIncidents: `[
				{"date":"2023-07-04","type":"structure","distance_miles":0.8,"description":"Fireworks-related balcony fire"},
				{"date":"2021-03-22","type":"structure","distance_miles":1.2,"description":"Warehouse fire in Wynwood district"}
			]`,
			permits: `[
				{"date":"2020-09-15","type":"hurricane_hardening","description":"Impact window installation - all units"},
				{"date":"2022-06-01","type":"electrical","description":"Generator backup system installation"}
			]`,
			marketValues: `[
				{"year":2014,"value":380000},{"year":2015,"value":405000},{"year":2016,"value":425000},
				{"year":2017,"value":440000},{"year":2018,"value":460000},{"year":2019,"value":475000},
				{"year":2020,"value":465000},{"year":2021,"value":530000},{"year":2022,"value":610000},
				{"year":2023,"value":640000},{"year":2024,"value":665000}
			]`,
		},
		{
			address: "500 108th Ave NE, Bellevue, WA 98004", lat: 47.6168, lng: -122.1980, userID: freeUserID,
			floodZone: "Zone X", floodRisk: "Low", wildfireRisk: "Low", constructionYr: 2018,
			fireIncidents: `[
				{"date":"2023-09-10","type":"structure","distance_miles":2.0,"description":"Construction site fire"}
			]`,
			permits: `[
				{"date":"2017-01-15","type":"new_construction","description":"Original building permit"},
				{"date":"2023-08-20","type":"interior","description":"Tenant improvement - office conversion"}
			]`,
			marketValues: `[
				{"year":2018,"value":750000},{"year":2019,"value":785000},{"year":2020,"value":810000},
				{"year":2021,"value":890000},{"year":2022,"value":950000},{"year":2023,"value":920000},
				{"year":2024,"value":940000}
			]`,
		},
	}

	for _, p := range properties {
		var propID string
		err := db.QueryRow(`
			INSERT INTO properties (user_id, address, lat, lng)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, p.userID, p.address, p.lat, p.lng).Scan(&propID)
		if err != nil {
			log.Fatalf("failed to insert property %s: %v", p.address, err)
		}

		_, err = db.Exec(`
			INSERT INTO property_analytics (property_id, fema_flood_zone, flood_risk_level, fire_incidents, wildfire_risk, construction_year, permits, market_values)
			VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7::jsonb, $8::jsonb)
		`, propID, p.floodZone, p.floodRisk, p.fireIncidents, p.wildfireRisk, p.constructionYr, p.permits, p.marketValues)
		if err != nil {
			log.Fatalf("failed to insert analytics for %s: %v", p.address, err)
		}

		fmt.Printf("  Property seeded: %s\n", p.address)
	}

	fmt.Println("Seeding complete!")
}
