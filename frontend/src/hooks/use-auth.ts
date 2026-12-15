import { createContext, useContext } from 'react'
import type { User } from '@/types/api'

export interface AuthContextValue {
  user: User | null
  isLoading: boolean
  isSigningOut: boolean
  error: Error | null
  refetch: () => Promise<unknown>
  setUser: (user: User | null) => void
  logout: () => Promise<void>
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used inside AuthProvider')
  }
  return ctx
}
