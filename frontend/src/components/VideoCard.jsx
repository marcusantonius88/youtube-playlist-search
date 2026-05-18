function highlight(text, term) {
  if (!term?.trim()) return text
  const normalized = term.toLowerCase()
  const escaped = term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const regex = new RegExp(`(${escaped})`, 'ig')
  const parts = String(text || '').split(regex)
  return parts.map((part, idx) =>
    part.toLowerCase() === normalized ? (
      <mark key={idx} className="rounded bg-accent/30 px-0.5 text-slate-100">{part}</mark>
    ) : (
      <span key={idx}>{part}</span>
    )
  )
}

export default function VideoCard({ video, term }) {
  const youtubeUrl = `https://www.youtube.com/watch?v=${video.id}`

  return (
    <article className="rounded-xl border border-border bg-surface p-3">
      <a href={youtubeUrl} target="_blank" rel="noreferrer noopener" className="group relative mb-3 block overflow-hidden rounded-lg">
        <img
          src={video.thumbnail || 'https://via.placeholder.com/640x360?text=No+Thumb'}
          alt={video.title}
          className="h-56 w-full object-cover md:h-72"
          loading="lazy"
        />
        <span className="pointer-events-none absolute inset-0 flex items-center justify-center">
          <span className="flex h-14 w-14 items-center justify-center rounded-full bg-primary/65 shadow-lg transition group-hover:bg-primary/80">
            <span
              className="ml-1 h-0 w-0 border-y-[10px] border-y-transparent border-l-[16px] border-l-white/90"
              aria-hidden="true"
            />
          </span>
        </span>
      </a>

      <div className="flex gap-3">
        <div className="min-w-0">
          <a href={youtubeUrl} target="_blank" rel="noreferrer noopener" className="mb-1 block text-lg font-semibold leading-snug text-zinc-100 hover:text-primary">
            {highlight(video.title, term)}
          </a>
          <a href={youtubeUrl} target="_blank" rel="noreferrer noopener" className="line-clamp-3 text-sm text-zinc-400 hover:text-zinc-200">
            {highlight(video.description || 'No description', term)}
          </a>
        </div>
      </div>
    </article>
  )
}
