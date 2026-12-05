import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Hash, Plus } from 'lucide-react'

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

// TagPicker chooses from the existing tags, and creates a new one when nothing fits.
export function TagPicker({
  available,
  value,
  onChange,
  onCreate,
}: {
  available: string[]
  value: string[]
  onChange: (tags: string[]) => void
  onCreate: (name: string) => Promise<string>
}) {
  const toggle = (t: string) => onChange(value.includes(t) ? value.filter((x) => x !== t) : [...value, t].sort())
  return (
    <div className="space-y-2">
      {available.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {available.map((t) => (
            <ToggleChip key={t} label={t} selected={value.includes(t)} onClick={() => toggle(t)} />
          ))}
        </div>
      )}
      <NewTagInput onCreate={async (n) => onChange([...value, await onCreate(n)].sort())} />
    </div>
  )
}

// NewTagInput creates a tag for everyone to use.
export function NewTagInput({ onCreate }: { onCreate: (name: string) => Promise<void> }) {
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  async function submit() {
    if (!name.trim()) return
    setBusy(true)
    setError('')
    try {
      await onCreate(name.trim())
      setName('')
    } catch (e) {
      const m = e instanceof Error ? e.message : String(e)
      setError(m.charAt(0).toUpperCase() + m.slice(1))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div>
      <div className="flex items-center gap-1.5">
        <input
          aria-label="New tag"
          placeholder="new-tag"
          value={name}
          disabled={busy}
          onChange={(e) => setName(e.target.value.toLowerCase().replace(/\s+/g, '-'))}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              submit()
            }
          }}
          className="w-36 rounded-md border border-zinc-300 bg-white px-2 py-1 text-xs placeholder:text-zinc-400 focus:border-accent focus:outline-none dark:border-zinc-700 dark:bg-zinc-900"
        />
        <button
          type="button"
          onClick={submit}
          disabled={busy || !name.trim()}
          className="inline-flex items-center gap-0.5 rounded-md px-1.5 py-1 text-xs font-medium text-zinc-600 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-40 dark:text-zinc-400 dark:hover:bg-zinc-800 dark:hover:text-zinc-100"
        >
          <Plus size={12} /> Create tag
        </button>
      </div>
      {error && <p className="mt-1 text-xs text-red-600 dark:text-red-400">{error}</p>}
    </div>
  )
}
