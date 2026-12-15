import { useQuery } from '@tanstack/react-query'
import { apiRequest } from '@/lib/api'
import type { PublicSettings } from '@/types/api'

export function usePublicSettings() {
  return useQuery<PublicSettings>({
    queryKey: ['public-settings'],
    queryFn: () => apiRequest<PublicSettings>('/api/v1/settings/public'),
    staleTime: 300_000,
  })
}
