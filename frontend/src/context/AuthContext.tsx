import React, { createContext, useContext, useState, useEffect, useCallback } from 'react'
import { User, devLogin as apiDevLogin, googleLogin as apiGoogleLogin, getProfile } from '../services/api'

interface AuthContextType {
  user: User | null
  loading: boolean
  login: (email: string) => Promise<void>
  googleSignIn: (idToken: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  // Check for existing token on mount
  useEffect(() => {
    const token = localStorage.getItem('lokaia_token')
    if (token) {
      getProfile()
        .then((res) => setUser(res.data))
        .catch(() => {
          localStorage.removeItem('lokaia_token')
        })
        .finally(() => setLoading(false))
    } else {
      setLoading(false)
    }
  }, [])

  const login = useCallback(async (email: string) => {
    const res = await apiDevLogin(email)
    localStorage.setItem('lokaia_token', res.data.token)
    setUser(res.data.user)
  }, [])

  const googleSignIn = useCallback(async (idToken: string) => {
    const res = await apiGoogleLogin(idToken)
    localStorage.setItem('lokaia_token', res.data.token)
    setUser(res.data.user)
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem('lokaia_token')
    setUser(null)
  }, [])

  return (
    <AuthContext.Provider value={{ user, loading, login, googleSignIn, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
