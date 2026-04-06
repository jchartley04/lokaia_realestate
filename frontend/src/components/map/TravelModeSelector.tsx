const MODES = [
  { key: 'driving', label: 'Car', icon: '🚗' },
  { key: 'walking', label: 'Walk', icon: '🚶' },
  { key: 'bicycling', label: 'Bike', icon: '🚲' },
  { key: 'transit', label: 'Transit', icon: '🚌' },
] as const

interface TravelModeSelectorProps {
  selected: string
  onChange: (mode: string) => void
}

export default function TravelModeSelector({ selected, onChange }: TravelModeSelectorProps) {
  return (
    <div className="flex bg-white rounded-lg shadow-md border border-gray-200 overflow-hidden">
      {MODES.map(({ key, label, icon }) => (
        <button
          key={key}
          onClick={() => onChange(key)}
          className={`px-3 py-2 text-xs font-medium transition-colors flex items-center gap-1 ${
            selected === key
              ? 'bg-lokaia-600 text-white'
              : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <span>{icon}</span>
          <span>{label}</span>
        </button>
      ))}
    </div>
  )
}
