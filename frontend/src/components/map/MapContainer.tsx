import { useCallback, useState, useRef, useEffect } from 'react'
import { GoogleMap, useJsApiLoader, Marker, Polyline, OverlayView } from '@react-google-maps/api'
import { SearchResponse, PlaceWithDistances } from '../../services/api'
import TravelModeSelector from './TravelModeSelector'

// Category color mapping
const CATEGORY_COLORS: Record<string, string> = {
  grocery: '#22c55e',
  schools: '#3b82f6',
  hospitals: '#ef4444',
  urgent_care: '#f97316',
  pharmacies: '#8b5cf6',
  gas_stations: '#6b7280',
  parks: '#16a34a',
  gyms: '#ec4899',
  restaurants: '#f59e0b',
  coffee_shops: '#92400e',
  shopping_malls: '#06b6d4',
  transit_stops: '#0ea5e9',
  worship: '#a855f7',
  banks: '#14b8a6',
  post_office: '#64748b',
}

const DEFAULT_COLOR = '#6366f1'

const containerStyle = { width: '100%', height: '100%' }

function getColor(type: string): string {
  return CATEGORY_COLORS[type] || DEFAULT_COLOR
}

function midpoint(lat1: number, lng1: number, lat2: number, lng2: number) {
  return { lat: (lat1 + lat2) / 2, lng: (lng1 + lng2) / 2 }
}

function buildDirectionsUrl(
  originLat: number, originLng: number,
  destLat: number, destLng: number,
  mode: string
) {
  const modeMap: Record<string, string> = {
    driving: 'driving',
    walking: 'walking',
    bicycling: 'bicycling',
    transit: 'transit',
  }
  return `https://www.google.com/maps/dir/?api=1&origin=${originLat},${originLng}&destination=${destLat},${destLng}&travelmode=${modeMap[mode] || 'driving'}`
}

interface MapContainerProps {
  searchResults: SearchResponse
}

export default function MapContainer({ searchResults }: MapContainerProps) {
  const { isLoaded } = useJsApiLoader({
    googleMapsApiKey: import.meta.env.VITE_GOOGLE_MAPS_API_KEY || '',
  })

  const [travelMode, setTravelMode] = useState('driving')
  const [selectedPlace, setSelectedPlace] = useState<PlaceWithDistances | null>(null)
  const [selectedType, setSelectedType] = useState<string | null>(null)
  const mapRef = useRef<google.maps.Map | null>(null)

  const center = { lat: searchResults.lat, lng: searchResults.lng }

  const onLoad = useCallback((map: google.maps.Map) => {
    mapRef.current = map
  }, [])

  // Fit bounds to include all POIs
  useEffect(() => {
    if (!mapRef.current || !isLoaded) return
    const bounds = new google.maps.LatLngBounds()
    bounds.extend(center)
    searchResults.poi_results.forEach((poi) => {
      poi.places.forEach((place) => {
        bounds.extend({ lat: place.lat, lng: place.lng })
      })
    })
    mapRef.current.fitBounds(bounds, 60)
  }, [searchResults, isLoaded])

  if (!isLoaded) {
    return (
      <div className="flex items-center justify-center h-full bg-gray-100 rounded-lg">
        <div className="text-gray-500">Loading map...</div>
      </div>
    )
  }

  return (
    <div className="relative w-full h-full">
      <GoogleMap
        mapContainerStyle={containerStyle}
        center={center}
        zoom={13}
        onLoad={onLoad}
        options={{
          styles: [
            { featureType: 'poi', stylers: [{ visibility: 'off' }] },
          ],
          mapTypeControl: false,
          streetViewControl: false,
          fullscreenControl: false,
        }}
      >
        {/* Center pin */}
        <Marker
          position={center}
          icon={{
            path: google.maps.SymbolPath.CIRCLE,
            scale: 14,
            fillColor: '#1e3a5f',
            fillOpacity: 1,
            strokeColor: '#ffffff',
            strokeWeight: 3,
          }}
          title={searchResults.address}
          zIndex={1000}
        />

        {/* POI pins, spoke lines, and midpoint labels */}
        {searchResults.poi_results.map((poi) =>
          poi.places.map((place, placeIdx) => {
            const color = getColor(poi.type)
            const mid = midpoint(center.lat, center.lng, place.lat, place.lng)
            const dist = place.distances[travelMode]

            return (
              <div key={`${poi.type}-${placeIdx}`}>
                {/* Spoke line */}
                <Polyline
                  path={[center, { lat: place.lat, lng: place.lng }]}
                  options={{
                    strokeColor: color,
                    strokeOpacity: 0.6,
                    strokeWeight: 2,
                    clickable: true,
                  }}
                  onClick={() => {
                    window.open(
                      buildDirectionsUrl(center.lat, center.lng, place.lat, place.lng, travelMode),
                      '_blank'
                    )
                  }}
                />

                {/* POI marker */}
                <Marker
                  position={{ lat: place.lat, lng: place.lng }}
                  icon={{
                    path: google.maps.SymbolPath.CIRCLE,
                    scale: 8,
                    fillColor: color,
                    fillOpacity: 0.9,
                    strokeColor: '#ffffff',
                    strokeWeight: 2,
                  }}
                  title={`${place.name} (${poi.type})`}
                  onClick={() => {
                    setSelectedPlace(place)
                    setSelectedType(poi.type)
                  }}
                />

                {/* Midpoint label */}
                {dist && (
                  <OverlayView
                    position={mid}
                    mapPaneName={OverlayView.OVERLAY_MOUSE_TARGET}
                  >
                    <div
                      className="bg-white/90 backdrop-blur-sm px-2 py-1 rounded shadow-sm border border-gray-200 text-[10px] font-medium text-gray-700 whitespace-nowrap cursor-pointer select-none transform -translate-x-1/2 -translate-y-1/2"
                      onClick={() => {
                        window.open(
                          buildDirectionsUrl(center.lat, center.lng, place.lat, place.lng, travelMode),
                          '_blank'
                        )
                      }}
                    >
                      {dist.distance_miles.toFixed(1)} mi &middot; {Math.round(dist.duration_min)} min
                    </div>
                  </OverlayView>
                )}
              </div>
            )
          })
        )}
      </GoogleMap>

      {/* Travel mode selector overlay */}
      <div className="absolute top-4 right-4 z-10">
        <TravelModeSelector selected={travelMode} onChange={setTravelMode} />
      </div>

      {/* Selected place info panel */}
      {selectedPlace && selectedType && (
        <div className="absolute bottom-4 left-4 right-4 z-10 bg-white rounded-lg shadow-lg border border-gray-200 p-4 max-w-md">
          <div className="flex justify-between items-start">
            <div>
              <h4 className="font-semibold text-sm">{selectedPlace.name}</h4>
              <p className="text-xs text-gray-500 mt-0.5">{selectedPlace.address}</p>
              <span
                className="inline-block mt-1 px-2 py-0.5 rounded-full text-[10px] font-medium text-white"
                style={{ backgroundColor: getColor(selectedType) }}
              >
                {selectedType}
              </span>
            </div>
            <button
              onClick={() => setSelectedPlace(null)}
              className="text-gray-400 hover:text-gray-600 text-lg leading-none"
            >
              &times;
            </button>
          </div>
          <div className="grid grid-cols-4 gap-2 mt-3">
            {(['driving', 'walking', 'bicycling', 'transit'] as const).map((mode) => {
              const d = selectedPlace.distances[mode]
              return (
                <div
                  key={mode}
                  className={`text-center p-2 rounded text-xs ${
                    travelMode === mode ? 'bg-lokaia-50 ring-1 ring-lokaia-500' : 'bg-gray-50'
                  }`}
                >
                  <div className="font-medium text-gray-900">
                    {d ? `${d.distance_miles.toFixed(1)} mi` : 'N/A'}
                  </div>
                  <div className="text-gray-500">
                    {d ? `${Math.round(d.duration_min)} min` : ''}
                  </div>
                  <div className="text-gray-400 capitalize mt-0.5">{mode}</div>
                </div>
              )
            })}
          </div>
          <button
            onClick={() =>
              window.open(
                buildDirectionsUrl(
                  searchResults.lat, searchResults.lng,
                  selectedPlace.lat, selectedPlace.lng,
                  travelMode
                ),
                '_blank'
              )
            }
            className="mt-3 w-full py-2 bg-lokaia-600 text-white rounded-lg text-xs font-medium hover:bg-lokaia-700 transition-colors"
          >
            Get Directions
          </button>
        </div>
      )}
    </div>
  )
}
