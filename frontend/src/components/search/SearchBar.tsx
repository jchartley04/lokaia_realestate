import { useState } from 'react'

interface SearchBarProps {
  onSearch: (address: string) => void
  loading: boolean
  disabled: boolean
}

export default function SearchBar({ onSearch, loading, disabled }: SearchBarProps) {
  const [address, setAddress] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (address.trim()) {
      onSearch(address.trim())
    }
  }

  return (
    <form onSubmit={handleSubmit} className="flex gap-2">
      <input
        type="text"
        value={address}
        onChange={(e) => setAddress(e.target.value)}
        placeholder="Enter an address (e.g., 123 Main St, Austin, TX)"
        className="flex-1 px-4 py-2.5 border border-gray-300 rounded-lg focus:ring-2 focus:ring-lokaia-500 focus:border-lokaia-500 outline-none text-sm"
        disabled={disabled}
      />
      <button
        type="submit"
        disabled={loading || disabled || !address.trim()}
        className="px-6 py-2.5 bg-lokaia-600 text-white rounded-lg font-medium text-sm hover:bg-lokaia-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors whitespace-nowrap"
      >
        {loading ? (
          <span className="flex items-center gap-2">
            <svg className="animate-spin h-4 w-4" viewBox="0 0 24 24">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" fill="none" />
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
            </svg>
            Searching...
          </span>
        ) : (
          'Search'
        )}
      </button>
    </form>
  )
}
