import { useState } from 'react'
import { useAuth } from './context/AuthContext'
import { useSearch } from './hooks/useSearch'
import Navbar from './components/layout/Navbar'
import SearchBar from './components/search/SearchBar'
import POIFilterPanel from './components/search/POIFilterPanel'
import MapContainer from './components/map/MapContainer'

function LoginPage() {
  const { login } = useAuth()
  const [email, setEmail] = useState('free@test.com')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleDevLogin = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    try {
      await login(email)
    } catch {
      setError('Login failed. Make sure the user exists in the database.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-lokaia-900 via-lokaia-700 to-lokaia-500 flex items-center justify-center">
      <div className="bg-white rounded-2xl shadow-2xl p-8 w-full max-w-md">
        <div className="text-center mb-8">
          <h1 className="text-3xl font-bold text-lokaia-900">Lokaia</h1>
          <p className="text-gray-500 mt-2">Real Estate Intelligence Platform</p>
        </div>

        {/* Dev Login */}
        <div className="border border-dashed border-amber-300 bg-amber-50 rounded-lg p-4 mb-6">
          <p className="text-xs text-amber-700 font-medium mb-3">Dev Mode Login</p>
          <form onSubmit={handleDevLogin} className="space-y-3">
            <select
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:ring-2 focus:ring-lokaia-500 outline-none"
            >
              <option value="free@test.com">free@test.com (Free User)</option>
              <option value="premium@test.com">premium@test.com (Premium Realtor)</option>
            </select>
            <button
              type="submit"
              disabled={loading}
              className="w-full py-2.5 bg-lokaia-600 text-white rounded-lg font-medium text-sm hover:bg-lokaia-700 disabled:opacity-50 transition-colors"
            >
              {loading ? 'Signing in...' : 'Dev Sign In'}
            </button>
          </form>
          {error && <p className="text-red-600 text-xs mt-2">{error}</p>}
        </div>

        <div className="relative my-6">
          <div className="absolute inset-0 flex items-center">
            <div className="w-full border-t border-gray-200" />
          </div>
          <div className="relative flex justify-center">
            <span className="bg-white px-3 text-xs text-gray-400">or</span>
          </div>
        </div>

        {/* Google Sign In placeholder */}
        <button
          disabled
          className="w-full py-2.5 border border-gray-300 rounded-lg text-sm text-gray-400 cursor-not-allowed flex items-center justify-center gap-2"
        >
          <svg className="w-4 h-4" viewBox="0 0 24 24">
            <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z" />
            <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
            <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" />
            <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" />
          </svg>
          Sign in with Google (requires OAuth setup)
        </button>
      </div>
    </div>
  )
}

function MainApp() {
  const { user } = useAuth()
  const { results, loading, error, rateLimited, search } = useSearch()
  const [selectedPOIs, setSelectedPOIs] = useState<string[]>(['grocery', 'schools', 'hospitals'])
  const [radiusMiles, setRadiusMiles] = useState(5)

  const handleSearch = (address: string) => {
    search(address, selectedPOIs, radiusMiles)
  }

  return (
    <div className="h-screen flex flex-col">
      <Navbar />

      {/* Grace period banner */}
      {user?.subscription_status === 'GRACE_PERIOD' && (
        <div className="bg-amber-500 text-white px-4 py-2 text-sm text-center">
          Your premium subscription has expired. Renew soon to keep access to premium features.
        </div>
      )}

      {/* Search panel */}
      <div className="bg-white border-b border-gray-200 px-6 py-4 space-y-3">
        <div className="flex items-end gap-4">
          <div className="flex-1">
            <SearchBar onSearch={handleSearch} loading={loading} disabled={rateLimited} />
          </div>
          <div className="flex items-center gap-2">
            <label className="text-xs text-gray-500">Radius:</label>
            <select
              value={radiusMiles}
              onChange={(e) => setRadiusMiles(Number(e.target.value))}
              className="px-2 py-2.5 border border-gray-300 rounded-lg text-sm focus:ring-1 focus:ring-lokaia-500 outline-none"
            >
              <option value={1}>1 mi</option>
              <option value={3}>3 mi</option>
              <option value={5}>5 mi</option>
              <option value={10}>10 mi</option>
              <option value={15}>15 mi</option>
            </select>
          </div>
        </div>
        <POIFilterPanel selectedTypes={selectedPOIs} onToggle={setSelectedPOIs} />
        {error && (
          <div className="bg-red-50 border border-red-200 text-red-700 px-3 py-2 rounded-lg text-xs">
            {error}
          </div>
        )}
      </div>

      {/* Map area */}
      <div className="flex-1 relative">
        {results ? (
          <MapContainer searchResults={results} />
        ) : (
          <div className="flex items-center justify-center h-full bg-gray-100">
            <div className="text-center text-gray-400">
              <svg className="w-16 h-16 mx-auto mb-4 opacity-30" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1} d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1} d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
              <p className="text-lg font-medium">Search an address to get started</p>
              <p className="text-sm mt-1">Enter a property address and select POI categories to visualize nearby amenities</p>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default function App() {
  const { user, loading } = useAuth()

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin h-8 w-8 border-4 border-lokaia-500 border-t-transparent rounded-full" />
      </div>
    )
  }

  return user ? <MainApp /> : <LoginPage />
}
