import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'

export function useAuthState() {
  const query = useQuery({
    queryKey: ['playlists', 'auth-check'],
    queryFn: () => api.playlists(),
    retry: false
  })

  const isAuthenticated = query.isSuccess
  const isUnauthorized = query.error?.code === 401

  return {
    isLoading: query.isLoading,
    isAuthenticated,
    isUnauthorized
  }
}
