import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' },
})

// Attach JWT to every request
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('lokaia_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export interface User {
  id: string
  google_sub: string
  email: string
  name: string
  role: 'USER' | 'REALTOR'
  subscription_status: 'ACTIVE' | 'GRACE_PERIOD' | 'CANCELLED' | 'NONE'
  grace_expires_at?: string
}

export interface AuthResponse {
  token: string
  user: User
}

export interface DistanceResult {
  distance_miles: number
  duration_min: number
}

export interface PlaceWithDistances {
  name: string
  lat: number
  lng: number
  address: string
  google_place_id: string
  distances: Record<string, DistanceResult>
}

export interface POIResult {
  type: string
  places: PlaceWithDistances[]
}

export interface SearchResponse {
  property_id: string
  address: string
  lat: number
  lng: number
  poi_results: POIResult[]
}

export interface Property {
  id: string
  address: string
  lat: number
  lng: number
  created_at: string
}

// Auth
export const devLogin = (email: string) =>
  api.post<AuthResponse>('/auth/dev-login', { email })

export const googleLogin = (idToken: string) =>
  api.post<AuthResponse>('/auth/google', { id_token: idToken })

export const getProfile = () =>
  api.get<User>('/user/profile')

// Search
export const searchAddress = (address: string, poiTypes: string[], radiusMiles: number) =>
  api.post<SearchResponse>('/search', { address, poi_types: poiTypes, radius_miles: radiusMiles })

export const getSearchHistory = () =>
  api.get<Property[]>('/search/history')

export default api
