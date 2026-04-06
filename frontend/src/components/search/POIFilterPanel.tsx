import { useState } from 'react'

const DEFAULT_CATEGORIES = [
  'grocery', 'schools', 'hospitals', 'urgent_care', 'pharmacies',
  'gas_stations', 'parks', 'gyms', 'restaurants', 'coffee_shops',
  'shopping_malls', 'transit_stops', 'worship', 'banks', 'post_office',
]

const CATEGORY_LABELS: Record<string, string> = {
  grocery: 'Grocery',
  schools: 'Schools',
  hospitals: 'Hospitals',
  urgent_care: 'Urgent Care',
  pharmacies: 'Pharmacies',
  gas_stations: 'Gas Stations',
  parks: 'Parks',
  gyms: 'Gyms',
  restaurants: 'Restaurants',
  coffee_shops: 'Coffee Shops',
  shopping_malls: 'Shopping Malls',
  transit_stops: 'Transit Stops',
  worship: 'Places of Worship',
  banks: 'Banks',
  post_office: 'Post Office',
}

interface POIFilterPanelProps {
  selectedTypes: string[]
  onToggle: (types: string[]) => void
}

export default function POIFilterPanel({ selectedTypes, onToggle }: POIFilterPanelProps) {
  const [customPOI, setCustomPOI] = useState('')
  const [customPOIs, setCustomPOIs] = useState<string[]>([])

  const toggle = (type: string) => {
    if (selectedTypes.includes(type)) {
      onToggle(selectedTypes.filter((t) => t !== type))
    } else {
      onToggle([...selectedTypes, type])
    }
  }

  const addCustom = () => {
    const value = customPOI.trim()
    if (value && !customPOIs.includes(value) && !DEFAULT_CATEGORIES.includes(value)) {
      setCustomPOIs([...customPOIs, value])
      onToggle([...selectedTypes, value])
      setCustomPOI('')
    }
  }

  const removeCustom = (poi: string) => {
    setCustomPOIs(customPOIs.filter((p) => p !== poi))
    onToggle(selectedTypes.filter((t) => t !== poi))
  }

  return (
    <div className="space-y-3">
      <h3 className="text-sm font-semibold text-gray-700">Points of Interest</h3>
      <div className="flex flex-wrap gap-2">
        {DEFAULT_CATEGORIES.map((cat) => (
          <button
            key={cat}
            onClick={() => toggle(cat)}
            className={`px-3 py-1.5 rounded-full text-xs font-medium transition-colors ${
              selectedTypes.includes(cat)
                ? 'bg-lokaia-600 text-white'
                : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
            }`}
          >
            {CATEGORY_LABELS[cat] || cat}
          </button>
        ))}
        {customPOIs.map((poi) => (
          <button
            key={poi}
            onClick={() => removeCustom(poi)}
            className={`px-3 py-1.5 rounded-full text-xs font-medium transition-colors ${
              selectedTypes.includes(poi)
                ? 'bg-purple-600 text-white'
                : 'bg-purple-100 text-purple-700 hover:bg-purple-200'
            }`}
          >
            {poi} &times;
          </button>
        ))}
      </div>
      <div className="flex gap-2">
        <input
          type="text"
          value={customPOI}
          onChange={(e) => setCustomPOI(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), addCustom())}
          placeholder="Add custom POI (e.g., dog park)"
          className="flex-1 px-3 py-1.5 border border-gray-300 rounded-lg text-xs focus:ring-1 focus:ring-lokaia-500 outline-none"
        />
        <button
          onClick={addCustom}
          disabled={!customPOI.trim()}
          className="px-3 py-1.5 bg-gray-200 text-gray-700 rounded-lg text-xs font-medium hover:bg-gray-300 disabled:opacity-50 transition-colors"
        >
          Add
        </button>
      </div>
    </div>
  )
}
