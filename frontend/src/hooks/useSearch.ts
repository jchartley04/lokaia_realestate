import { useState, useCallback } from 'react'
import { searchAddress, SearchResponse } from '../services/api'

interface UseSearchReturn {
  results: SearchResponse | null
  loading: boolean
  error: string | null
  rateLimited: boolean
  retryAfter: number | null
  search: (address: string, poiTypes: string[], radiusMiles: number) => Promise<void>
  clearResults: () => void
}

export function useSearch(): UseSearchReturn {
  const [results, setResults] = useState<SearchResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [rateLimited, setRateLimited] = useState(false)
  const [retryAfter, setRetryAfter] = useState<number | null>(null)

  const search = useCallback(async (address: string, poiTypes: string[], radiusMiles: number) => {
    setLoading(true)
    setError(null)
    setRateLimited(false)
    setRetryAfter(null)

    try {
      const res = await searchAddress(address, poiTypes, radiusMiles)
      setResults(res.data)
    } catch (err: any) {
      if (err.response?.status === 429) {
        setRateLimited(true)
        const retry = err.response.headers['retry-after']
        if (retry) setRetryAfter(parseInt(retry, 10))
        setError('Search limit reached. Upgrade to Premium for unlimited searches.')
      } else {
        setError(err.response?.data?.error || 'Search failed')
      }
    } finally {
      setLoading(false)
    }
  }, [])

  const clearResults = useCallback(() => {
    setResults(null)
    setError(null)
  }, [])

  return { results, loading, error, rateLimited, retryAfter, search, clearResults }
}
