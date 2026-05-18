const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080'

async function request(path, opts = {}) {
  const res = await fetch(`${API_BASE}${path}`, {
    credentials: 'include',
    ...opts
  })

  if (res.status === 401) {
    const err = new Error('unauthorized')
    err.code = 401
    throw err
  }

  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data?.error || 'request failed')
  }
  return data
}

export const api = {
  base: API_BASE,
  playlists: () => request('/playlists'),
  playlistVideos: (id, name) => request(`/playlists/${id}/videos?name=${encodeURIComponent(name || '')}`),
  search: (q) => request(`/search?q=${encodeURIComponent(q)}`),
  logout: () => request('/auth/logout', { method: 'POST' })
}
