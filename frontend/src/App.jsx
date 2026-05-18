import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { api } from './api/client'
import { useDebounce } from './lib/debounce'
import { useAuthState } from './hooks/useAuthState'
import Header from './components/Header'
import VideoCard from './components/VideoCard'

function LoginScreen() {
  return (
    <main className="flex min-h-screen items-center justify-center bg-bg px-4">
      <div className="w-full max-w-xl rounded-2xl border border-border bg-surface p-8 text-center">
        <h1 className="mb-2 flex items-center justify-center gap-2 text-3xl font-bold text-white">
          <span aria-hidden="true">🎬</span>
          <span>Playlist Search</span>
          <span aria-hidden="true">🔎</span>
        </h1>
        <p className="mb-6 text-sm text-zinc-400">Search inside your YouTube playlists — even private ones, instantly.</p>
        <a
          href={`${api.base}/auth/login`}
          className="inline-flex items-center gap-2 rounded-lg bg-primary px-5 py-3 font-semibold text-white transition hover:bg-red-500"
        >
          Login with Google
        </a>
        <p className="mt-3 text-xs font-medium text-zinc-500">
          Secure login via Google OAuth. Read-only access (`youtube.readonly`) only.
        </p>
      </div>
    </main>
  )
}

function filterVideos(videos, term) {
  const q = term.trim().toLowerCase()
  if (!q) return []
  return videos.filter((v) =>
    String(v.title || '').toLowerCase().includes(q) ||
    String(v.description || '').toLowerCase().includes(q)
  )
}

export default function App() {
  const { isLoading: authLoading, isAuthenticated } = useAuthState()
  const [playlistTerm, setPlaylistTerm] = useState('')
  const [selectedPlaylist, setSelectedPlaylist] = useState(null)
  const [videoTerm, setVideoTerm] = useState('')

  const debouncedPlaylist = useDebounce(playlistTerm, 250)
  const debouncedVideo = useDebounce(videoTerm, 300)

  const playlistsQuery = useQuery({
    queryKey: ['playlists'],
    queryFn: () => api.playlists(),
    enabled: isAuthenticated
  })

  const playlists = playlistsQuery.data?.data || []

  const filteredPlaylists = useMemo(() => {
    const q = debouncedPlaylist.trim().toLowerCase()
    if (!q) return []
    return playlists.filter((p) => String(p.title || '').toLowerCase().includes(q)).slice(0, 8)
  }, [debouncedPlaylist, playlists])

  const videosQuery = useQuery({
    queryKey: ['playlist-videos', selectedPlaylist?.id],
    queryFn: () => api.playlistVideos(selectedPlaylist.id, selectedPlaylist.title),
    enabled: isAuthenticated && !!selectedPlaylist
  })

  const selectedVideos = videosQuery.data?.data || []
  const videoResults = useMemo(() => filterVideos(selectedVideos, debouncedVideo), [selectedVideos, debouncedVideo])

  if (authLoading) {
    return <div className="grid min-h-screen place-items-center text-zinc-300">Loading...</div>
  }

  if (!isAuthenticated) return <LoginScreen />

  return (
    <div className="min-h-screen bg-bg text-zinc-100">
      <Header
        onLogout={async () => {
          await api.logout()
          window.location.reload()
        }}
      />

      <main className="mx-auto w-full max-w-3xl px-4 py-10">
        <div className="mb-5 rounded-lg border border-primary/30 bg-primary/10 px-4 py-3 text-sm text-zinc-200">
          Note: YouTube system playlists like <strong>Watch Later (Assistir mais tarde)</strong> may not appear due to YouTube API limitations.
        </div>

        <section className="rounded-xl border border-border bg-surface p-5">
          <label className="mb-2 block text-xs font-semibold uppercase tracking-wide text-zinc-500">Step 1: Playlist</label>
          <input
            value={playlistTerm}
            onChange={(e) => {
              setPlaylistTerm(e.target.value)
              setSelectedPlaylist(null)
              setVideoTerm('')
            }}
            placeholder="Type playlist name"
            className="w-full rounded-lg border border-border bg-black px-4 py-3 text-sm text-zinc-100 outline-none transition placeholder:text-zinc-600 focus:border-primary"
          />

          {!selectedPlaylist && debouncedPlaylist.trim() !== '' && (
            <div className="mt-3 space-y-2">
              {filteredPlaylists.length === 0 && <p className="text-sm text-zinc-500">No playlist found.</p>}
              {filteredPlaylists.map((p) => (
                <button
                  key={p.id}
                  onClick={() => {
                    setSelectedPlaylist(p)
                    setPlaylistTerm(p.title)
                  }}
                  className="w-full rounded-lg border border-border bg-black px-3 py-2 text-left text-sm text-zinc-200 transition hover:border-primary"
                >
                  {p.title}
                </button>
              ))}
            </div>
          )}
        </section>

        {selectedPlaylist && (
          <section className="mt-5 rounded-xl border border-border bg-surface p-5">
            <p className="mb-3 text-xs uppercase tracking-wide text-zinc-500">Selected playlist</p>
            <p className="mb-5 text-base font-semibold text-white">{selectedPlaylist.title}</p>

            <label className="mb-2 block text-xs font-semibold uppercase tracking-wide text-zinc-500">Step 2: Video</label>
            <input
              value={videoTerm}
              onChange={(e) => setVideoTerm(e.target.value)}
              placeholder="Search video title or description"
              className="w-full rounded-lg border border-border bg-black px-4 py-3 text-sm text-zinc-100 outline-none transition placeholder:text-zinc-600 focus:border-primary"
            />

            {videosQuery.isLoading && <p className="mt-4 text-sm text-zinc-500">Loading videos...</p>}
            {videosQuery.isError && <p className="mt-4 text-sm text-red-300">Failed to load this playlist videos.</p>}

            {debouncedVideo.trim() !== '' && !videosQuery.isLoading && (
              <div className="mt-4 space-y-3">
                {videoResults.length === 0 && <p className="text-sm text-zinc-500">No videos found for this term.</p>}
                {videoResults.map((video) => (
                  <VideoCard key={`${video.playlistId}-${video.id}`} video={video} term={debouncedVideo} />
                ))}
              </div>
            )}
          </section>
        )}
      </main>
    </div>
  )
}
