# SYSTEM BLUEPRINT: Real Estate Hub-and-Spoke Map App

**Objective:** Build a real-estate mapping platform using React, Go, PostgreSQL (with PostGIS), Stripe, and Google Maps APIs. Desktop-first (mobile deferred to future phase).

---

## 0. LOCAL DEV ENVIRONMENT

**Docker Compose** with three services:

| Service    | Image / Build              | Ports         |
|------------|----------------------------|---------------|
| `db`       | `postgis/postgis:16-3.4`  | `5432:5432`   |
| `api`      | Build from `./backend`     | `8080:8080`   |
| `web`      | Vite dev server (`./frontend`) | `3000:3000` |

- **Config:** All secrets and API keys loaded via `.env` file (Google Maps key, Stripe keys, DB URL, Google OAuth client ID/secret). Provide a `.env.example` with placeholder values.
- **CORS:** Go API allows origin `http://localhost:3000` in development.
- **Hot reload:** Use `air` for Go live-reload in development.

---

## 1. DATABASE & SPATIAL STORAGE (PostgreSQL + PostGIS)

*Scope: Tables, spatial indexing, and data persistence. No external API logic.*

### Tables

**users**
| Column        | Type        | Notes                                      |
|---------------|-------------|--------------------------------------------|
| `id`          | UUID PK     | Generated default                          |
| `google_sub`  | TEXT UNIQUE | Google OAuth subject ID (unique per user)  |
| `email`       | TEXT UNIQUE | From Google profile                        |
| `name`        | TEXT        | Display name from Google profile           |
| `role`        | ENUM        | `USER` (default) or `REALTOR`              |
| `created_at`  | TIMESTAMPTZ |                                            |

**subscriptions**
| Column              | Type        | Notes                                          |
|---------------------|-------------|-------------------------------------------------|
| `id`                | UUID PK     |                                                 |
| `user_id`           | FK → users  | UNIQUE (one subscription per user)              |
| `stripe_customer_id`| TEXT        |                                                 |
| `stripe_sub_id`     | TEXT        |                                                 |
| `status`            | ENUM        | `ACTIVE`, `GRACE_PERIOD`, `CANCELLED`, `NONE`  |
| `current_period_end`| TIMESTAMPTZ | When the current billing cycle ends             |
| `grace_expires_at`  | TIMESTAMPTZ | 3 days after `current_period_end` (nullable)    |
| `created_at`        | TIMESTAMPTZ |                                                 |

**properties**
| Column      | Type                   | Notes                                    |
|-------------|------------------------|------------------------------------------|
| `id`        | UUID PK                |                                          |
| `user_id`   | FK → users             | Who searched this address                |
| `address`   | TEXT                   | Raw address string                       |
| `lat`       | DOUBLE PRECISION       |                                          |
| `lng`       | DOUBLE PRECISION       |                                          |
| `geom`      | GEOMETRY(Point, 4326)  | PostGIS point, auto-set from lat/lng     |
| `created_at`| TIMESTAMPTZ            | Used for search history                  |

**property_analytics** *(premium — seeded with fake data for now)*
| Column              | Type    | Notes                                         |
|---------------------|---------|-----------------------------------------------|
| `id`                | UUID PK |                                               |
| `property_id`       | FK → properties |                                       |
| `fema_flood_zone`   | TEXT    | e.g., "Zone AE", "Zone X"                    |
| `flood_risk_level`  | TEXT    | "High", "Moderate", "Low"                    |
| `fire_incidents`    | JSONB   | Array of `{date, type, distance_miles, description}` — includes structure fires and nearby wildfires |
| `wildfire_risk`     | TEXT    | "High", "Moderate", "Low"                    |
| `construction_year` | INT     |                                               |
| `permits`           | JSONB   | Array of `{date, type, description}`          |
| `market_values`     | JSONB   | Array of `{year, value}` for trend chart      |

**poi_cache**
| Column       | Type        | Notes                                     |
|--------------|-------------|-------------------------------------------|
| `id`         | UUID PK     |                                           |
| `cache_key`  | TEXT UNIQUE | Hash of `lat,lng,radius,poi_type`         |
| `response`   | JSONB       | Cached Google API response                |
| `expires_at` | TIMESTAMPTZ | TTL — e.g., 24 hours from creation        |
| `created_at` | TIMESTAMPTZ |                                           |

### Indexes
- `geom`: GiST spatial index on `properties.geom`
- `poi_cache`: B-tree on `cache_key`, B-tree on `expires_at` for cleanup
- `users`: unique on `google_sub`, unique on `email`

### Rules
- All spatial queries use native PostGIS functions (`ST_DWithin`, `ST_MakePoint`, etc.)
- `property_analytics` is seeded with fake but realistic data. Schema is designed so real API sources (FEMA, ATTOM, etc.) can replace the seeder without schema changes.

---

## 2. CONCURRENT BACKEND API (Go)

*Scope: REST API routing, Google API fan-out, caching, auth, billing, and rate limiting.*

### Project Structure
```
backend/
├── cmd/
│   ├── server/main.go        # API entrypoint
│   └── seed/main.go          # DB seeder
├── internal/
│   ├── handlers/              # HTTP handlers (auth, search, analytics, billing)
│   ├── middleware/             # JWT validation, rate limiter, CORS, premium guard
│   ├── models/                # DB models and queries
│   ├── google/                # Google Maps API clients (geocoding, places, distance matrix)
│   ├── cache/                 # POI cache read/write logic
│   └── stripe/                # Stripe checkout + webhook handling
├── migrations/                # SQL migration files (manual for now)
├── go.mod
└── go.sum
```

### Auth Flow (Google OAuth)
1. Frontend initiates Google Sign-In via Google Identity Services SDK.
2. Frontend receives a Google ID token and sends it to `POST /api/auth/google`.
3. Go backend verifies the ID token with Google, extracts `sub`, `email`, `name`.
4. Upsert into `users` table (create if new, update name/email if changed).
5. Return a signed JWT containing `{user_id, role, subscription_status}`.
6. Frontend stores JWT and includes it as `Authorization: Bearer <token>` on all subsequent requests.

### API Endpoints

| Method | Path                        | Auth     | Description                                    |
|--------|-----------------------------|----------|------------------------------------------------|
| POST   | `/api/auth/google`          | Public   | Exchange Google ID token for app JWT           |
| GET    | `/api/user/profile`         | JWT      | Return user profile + subscription status      |
| POST   | `/api/search`               | JWT      | Geocode address, save property, return lat/lng + POI + distances. **Rate limited: 10/hr for free users.** |
| GET    | `/api/search/history`       | JWT      | Return user's past searched properties         |
| GET    | `/api/analytics/:property_id` | Premium | Return property_analytics data (flood, fire, construction, market values) |
| POST   | `/api/billing/checkout`     | JWT      | Create Stripe Checkout Session, return URL     |
| POST   | `/api/billing/webhook`      | Stripe   | Handle Stripe subscription events              |
| GET    | `/api/billing/status`       | JWT      | Return current subscription status + grace info|

### Search Endpoint Detail (`POST /api/search`)

**Request body:**
```json
{
  "address": "123 Main St, Austin, TX",
  "poi_types": ["grocery", "schools", "hospitals", "custom:dog park"],
  "radius_miles": 5
}
```

**Processing:**
1. Check rate limit (10/hr free users, unlimited premium). Return `429` if exceeded.
2. Call Google Geocoding API → get lat/lng.
3. Insert/upsert property into `properties` table. Return the `property_id`.
4. For each `poi_type`, check `poi_cache` first:
   - **Cache hit** (not expired): use cached response.
   - **Cache miss**: fan out with goroutines to Google Places API (Nearby Search). Store result in `poi_cache` with 24hr TTL.
5. Collect all POI results. Fan out with goroutines to Google Distance Matrix API — for every POI, request all 4 travel modes (`driving`, `walking`, `bicycling`, `transit`) concurrently.
6. Return unified JSON response.

**Response shape:**
```json
{
  "property_id": "uuid",
  "address": "123 Main St, Austin, TX",
  "lat": 30.2672,
  "lng": -97.7431,
  "poi_results": [
    {
      "type": "grocery",
      "places": [
        {
          "name": "H-E-B",
          "lat": 30.271,
          "lng": -97.740,
          "address": "...",
          "google_place_id": "...",
          "distances": {
            "driving":   { "distance_miles": 1.2, "duration_min": 4 },
            "walking":   { "distance_miles": 1.1, "duration_min": 22 },
            "bicycling": { "distance_miles": 1.2, "duration_min": 8 },
            "transit":   { "distance_miles": 1.3, "duration_min": 15 }
          }
        }
      ]
    }
  ]
}
```

### Rate Limiting
- Tracked per `user_id` using an in-memory sliding window (or Redis if added later).
- Free users: **10 searches per hour**.
- Premium users: **unlimited**.
- Returns `429 Too Many Requests` with a `Retry-After` header.

### Stripe Billing
- **Product:** "Lokaia Premium" — $20/month recurring.
- **Checkout:** `POST /api/billing/checkout` creates a Stripe Checkout Session and returns the URL. Frontend redirects the user.
- **Webhook events to handle:**
  - `checkout.session.completed` → set subscription status to `ACTIVE`, role to `REALTOR`.
  - `invoice.paid` → refresh `current_period_end`.
  - `customer.subscription.deleted` → set `grace_expires_at` = `current_period_end + 3 days`, status = `GRACE_PERIOD`.
- **Grace period enforcement:** Middleware checks `grace_expires_at`. If current time > `grace_expires_at`, flip status to `CANCELLED`, role back to `USER`. Premium endpoints return `403`.

---

## 3. FRONTEND HUB-AND-SPOKE UI (React + Tailwind)

*Scope: Map rendering, UI state, visual interactivity. No direct database queries.*

### Project Structure
```
frontend/
├── src/
│   ├── components/
│   │   ├── layout/            # AppShell, Navbar, GraceAlertBanner
│   │   ├── search/            # SearchBar, POIFilterPanel, POIToggle
│   │   ├── map/               # MapContainer, CenterPin, POIPin, SpokeLine, MidpointLabel
│   │   ├── analytics/         # FloodCard, FireCard, ConstructionCard, MarketChart (Premium)
│   │   ├── billing/           # UpgradeBanner, BillingPage, PremiumGate
│   │   └── export/            # PDFExportButton, PDFReportLayout
│   ├── hooks/                 # useAuth, useSearch, useAnalytics, useBilling
│   ├── context/               # AuthContext (JWT + user state)
│   ├── services/              # api.ts (Axios/fetch wrapper for all backend calls)
│   ├── utils/                 # Helpers (midpoint calc, Google Maps Directions URL builder)
│   ├── App.tsx
│   └── main.tsx
├── public/
├── index.html
├── tailwind.config.js
├── vite.config.ts
└── package.json
```

### Auth UI
- **Login page:** Single "Sign in with Google" button using Google Identity Services SDK.
- **Post-login:** JWT stored in memory (React state/context). Refreshed on page reload via silent token check.
- **No email/password form.** Google OAuth only.

### Search & Filters
- **SearchBar:** Text input with autocomplete (Google Places Autocomplete API). On submit, calls `POST /api/search`.
- **POI Filter Panel:** Grid of toggle buttons for predefined categories:
  > Grocery, Schools, Hospitals, Urgent Care, Pharmacies, Gas Stations, Parks, Gyms, Restaurants, Coffee Shops, Shopping Malls, Public Transit Stops, Places of Worship, Banks, Post Office
- **Custom POI Input:** Text field where user types any string (e.g., "dog park"). Added as a temporary toggle button.
- Toggling a category ON/OFF dynamically updates the map — re-calls the search endpoint with the updated `poi_types` array.

### Map Visualization (Google Maps JS API)
- **Central Pin:** Distinct large marker (different color/icon) for the searched address.
- **POI Pins:** Colored markers grouped by category. Each category gets a unique color.
- **Hub-and-Spoke Lines:** `google.maps.Polyline` from center pin to every active POI pin.
- **Midpoint Labels:** At the midpoint of each polyline, render an `OverlayView` showing:
  - Distance (miles)
  - Travel time for the currently selected mode (default: driving)
- **Travel Mode Selector:** Small toggle group (Car | Walk | Bike | Transit) that updates all midpoint labels to show the selected mode's time.
- **Click-to-Directions:** Clicking a polyline or POI pin opens a new tab to Google Maps Directions: `https://www.google.com/maps/dir/?api=1&origin=LAT,LNG&destination=LAT,LNG&travelmode=MODE`

### Grace Period Alert Banner
- When subscription status is `GRACE_PERIOD`:
  - A banner slides down from the top of the browser window.
  - Text: *"Your premium subscription has expired. You have X days remaining to renew before losing access."*
  - Includes a "Renew Now" button linking to the billing page.
  - Banner is dismissible but reappears on each page load during grace period.

### Rate Limit UI
- When a free user hits 10 searches/hour and receives a `429`:
  - Disable the search button.
  - Show inline message: *"Search limit reached. Try again in X minutes, or upgrade to Premium for unlimited searches."*

---

## 4. PREMIUM ANALYTICS & REALTOR EXPORT

*Scope: Gated UI components, data visualization, and PDF generation. Requires active PREMIUM subscription (or grace period).*

### Premium Gate
- All premium components wrapped in a `<PremiumGate>` component.
- If user is not premium: show a blurred/locked overlay with an "Upgrade to Premium — $20/mo" CTA.
- If user is premium or in grace period: render normally.

### Property Analytics Dashboard
Displayed below the map when a property is selected. Data fetched from `GET /api/analytics/:property_id`.

**Cards:**
1. **Flood Risk** — FEMA flood zone designation, risk level, brief description.
2. **Fire History** — List of fire incidents (structure fires + nearby wildfires) with dates, distances, and descriptions. Overall wildfire risk rating.
3. **Construction & Permits** — Year built, list of permits with dates and types.
4. **Market Value Trend** — Line chart (using **Recharts**) showing historical property values by year.

### PDF Export
- **Trigger:** "Export Report" button visible only to premium users.
- **Map image:** Call **Google Maps Static API** with center pin + POI markers + polyline paths encoded. This produces a reliable image (no canvas screenshot issues).
- **PDF assembly:** Use **react-pdf (@react-pdf/renderer)** to build the document:
  - Page 1: Static map image with hub-and-spoke overlay, property address, POI summary table (name, distance, times for all 4 modes).
  - Page 2+: Analytics dashboard content — flood card, fire history, construction/permits, market value chart (rendered as a static image via Recharts `toDataURL`).
  - Header: "Property Report — [Address]" with generation date.
  - Footer: "Generated by Lokaia"
- **Download:** Browser triggers a PDF download. No backend rendering needed.

---

## 5. TESTING & SEEDING UTILITY (Go)

*Scope: Local development data generation. Not for production.*

**Location:** `backend/cmd/seed/main.go`

### Behavior
1. Connect to PostgreSQL.
2. Truncate all tables (cascade) for a clean slate.
3. Insert test users.
4. Insert sample properties with analytics data.

### Test Users
| Email              | Role    | Subscription Status | Google Sub (fake) |
|--------------------|---------|--------------------|--------------------|
| `free@test.com`    | USER    | NONE               | `google-sub-free`  |
| `premium@test.com` | REALTOR | ACTIVE             | `google-sub-premium` |

*Note: Since auth is Google OAuth, these users exist directly in the DB for testing. To test locally, the backend should accept a `DEV_MODE=true` env var that allows a `POST /api/auth/dev-login` endpoint accepting an email to issue a JWT — bypassing Google OAuth. This endpoint must not exist in production.*

### Sample Properties (3–5)
Each seeded property gets a corresponding `property_analytics` row with realistic fake data:
- Addresses in different US cities (e.g., Austin TX, Denver CO, Miami FL)
- Varied flood zones (Zone AE high risk, Zone X minimal)
- 2–4 fire incidents per property (mix of structure fires and wildfires at varying distances)
- Construction years ranging 1960–2020
- 2–3 permits per property
- 10–15 years of market value history with realistic price trajectories

---

## 6. IMPLEMENTATION ORDER

| Phase | Module                     | Depends On  |
|-------|----------------------------|-------------|
| 1     | Docker Compose + `.env`    | —           |
| 2     | Database schema + seeder   | Phase 1     |
| 3     | Go API scaffolding + auth (Google OAuth + dev-login) | Phase 2 |
| 4     | Search endpoint (geocoding + Places + Distance Matrix + caching) | Phase 3 |
| 5     | React app scaffolding + Google Sign-In + search UI | Phase 3 |
| 6     | Map visualization (pins, spokes, midpoint labels, click-to-directions) | Phase 4, 5 |
| 7     | Stripe billing integration (checkout, webhooks, grace period) | Phase 3 |
| 8     | Premium analytics dashboard | Phase 6, 7  |
| 9     | PDF export                 | Phase 8     |
| 10    | Rate limiting + polish     | Phase 4     |

---

## EXECUTION RULES
1. **Wait for Commands:** Execute one phase at a time upon request.
2. **Strict Boundaries:** Keep Go backend code out of the React module. Keep Postgres query logic in the models layer, not in HTTP handlers.
3. **Plan First:** Generate a detailed plan before writing code for any phase.
4. **Desktop-First:** Optimize layout for 1280px+ screens. Do not spend time on mobile responsiveness now.
5. **Dev-Login Escape Hatch:** Always support `DEV_MODE=true` for local testing without real Google OAuth credentials.
