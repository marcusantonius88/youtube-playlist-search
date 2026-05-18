export default function Header({ onLogout }) {
  return (
    <header className="border-b border-border bg-surface/80 px-6 py-4 backdrop-blur">
      <div className="mx-auto flex max-w-7xl items-center justify-between">
        <div>
          <h1 className="flex items-center gap-2 text-xl font-bold text-white">
            <span aria-hidden="true">🎬</span>
            <span>Playlist Search</span>
            <span aria-hidden="true">🔎</span>
          </h1>
          <p className="text-sm text-zinc-500">Search inside your YouTube playlists — even private ones, instantly.</p>
        </div>
        <button
          onClick={onLogout}
          className="rounded-lg border border-border px-4 py-2 text-sm font-medium text-zinc-200 transition hover:border-primary hover:text-primary"
        >
          Logout
        </button>
      </div>
    </header>
  )
}
