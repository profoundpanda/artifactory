import { Link } from 'react-router-dom'
import { Hash } from 'lucide-react'

const base = 'inline-flex items-center gap-0.5 rounded-full border px-2 py-0.5 text-xs font-medium transition-colors'

export function TagChip({ name, to }: { name: string; to?: string }) {
  const cls = `${base} border-zinc-200 bg-white text-zinc-600 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300`
  const body = (
    <>
      <Hash size={11} className="text-zinc-400" aria-hidden />
      {name}
    </>
  )
  return to ? (
    <Link
      to={to}
      className={`${cls} hover:border-zinc-400 hover:text-zinc-900 dark:hover:border-zinc-500 dark:hover:text-white`}
      onClick={(e) => e.stopPropagation()}
    >
      {body}
    </Link>
  ) : (
    <span className={cls}>{body}</span>
  )
}

export function ToggleChip({ label, count, selected, onClick }: { label: string; count?: number; selected: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={selected}
      className={`${base} px-2.5 py-1 ${
        selected
          ? 'border-accent bg-accent text-white'
          : 'border-zinc-200 bg-white text-zinc-600 hover:border-zinc-400 hover:text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:border-zinc-500 dark:hover:text-white'
      }`}
    >
      {label}
      {count !== undefined && <span className={selected ? 'text-white/80' : 'text-zinc-400'}>{count}</span>}
    </button>
  )
}

// TagPicker chooses from the tags admins have set up.
export function TagPicker({ available, value, onChange }: { available: string[]; value: string[]; onChange: (tags: string[]) => void }) {
  if (available.length === 0) return <p className="text-sm text-zinc-500">No tags have been set up yet. Admins add them in Admin → Tags.</p>
  const toggle = (t: string) => onChange(value.includes(t) ? value.filter((x) => x !== t) : [...value, t].sort())
  return (
    <div className="flex flex-wrap gap-1.5">
      {available.map((t) => (
        <ToggleChip key={t} label={t} selected={value.includes(t)} onClick={() => toggle(t)} />
      ))}
    </div>
  )
}
