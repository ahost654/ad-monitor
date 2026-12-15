import { useState, type ReactNode } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { apiRequest, ApiError } from '@/lib/api'
import { AuthContext } from '@/hooks/use-auth'
import type { User } from '@/types/api'

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const [isSigningOut, setIsSigningOut] = useState(false)

  const query = useQuery<User | null, Error>({
    queryKey: ['auth', 'me'],
    queryFn: async () => {
      try {
        return await apiRequest<User>('/api/v1/auth/me')
      } catch (err) {
        if (err instanceof ApiError && err.status === 401) {
          return null
        }
        throw err
      }
    },
    staleTime: 60_000,
    retry: false,
  })

  const setUser = (next: User | null) => {
    setIsSigningOut(false)
    queryClient.setQueryData(['auth', 'me'], next)
  }

  const logout = async () => {
    setIsSigningOut(true)
    try {
      await apiRequest('/api/v1/auth/logout', { method: 'POST' })
    } finally {
      queryClient.setQueryData(['auth', 'me'], null)
      queryClient.clear()
    }
  }

  return (
    <AuthContext.Provider
      value={{
        user: query.data ?? null,
        isLoading: query.isLoading,
        isSigningOut,
        error: query.error ?? null,
        refetch: query.refetch,
        setUser,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}
