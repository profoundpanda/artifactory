import { Pencil, Plus } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { NewTagInput, TagChip, ToggleChip } from './Tags'

// EditableText shows a value and turns into a field on click. Enter or leaving the field saves; Escape cancels.
export function EditableText({
  value,
  onSave,
  editable,
  placeholder,
  multiline,
  maxLength,
  className = '',
  fieldClassName = '',
  normalize,
  hint,
}: {
  value: string
  onSave: (v: string) => Promise<void>
  editable: boolean
  placeholder: string
  multiline?: boolean
  maxLength?: number
  className?: string
  fieldClassName?: string
  normalize?: (v: string) => string
  hint?: string
}) {
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(value)
  const [saving, setSaving] = useState(false)
  const ref = useRef<HTMLInputElement & HTMLTextAreaElement>(null)

  useEffect(() => {
    if (!editing) setDraft(value)
  }, [value, editing])
  useEffect(() => {
    if (editing) ref.current?.select()
  }, [editing])

  if (!editable) return value ? <div className={className}>{value}</div> : null

  async function commit() {
    const next = draft.trim()
    if (next === value) {
      setEditing(false)
      return
    }
    setSaving(true)
    try {
      await onSave(next)
      setEditing(false)
    } catch {
      ref.current?.focus()
    } finally {
      setSaving(false)
    }
  }

  if (editing) {
    const props = {
      ref,
      value: draft,
      maxLength,
      disabled: saving,
      'aria-label': placeholder,
      onChange: (e: React.ChangeEvent<HTMLInputElement & HTMLTextAreaElement>) => setDraft(normalize ? normalize(e.target.value) : e.target.value),
      onBlur: commit,
      onKeyDown: (e: React.KeyboardEvent) => {
        if (e.key === 'Escape') {
          setDraft(value)
          setEditing(false)
        } else if (e.key === 'Enter' && !e.shiftKey) {
          e.preventDefault()
          commit()
        }
      },
      className: `w-full rounded-md border border-accent bg-white px-2 py-1 -mx-2 -my-1 outline-none ring-2 ring-accent/15 dark:bg-zinc-900 ${className} ${fieldClassName}`,
    }
    return (
      <div>
        {multiline ? <textarea rows={2} {...props} /> : <input {...props} />}
        {(hint || maxLength) && (
          <p className="mt-1.5 text-xs text-zinc-500">
            {hint}
            {hint && maxLength ? ' · ' : ''}
            {maxLength ? `${draft.length}/${maxLength}` : ''}
          </p>
        )}
      </div>
    )
  }

  return (
    <button
      type="button"
      onClick={() => setEditing(true)}
      className={`group -mx-2 -my-1 flex w-[calc(100%+1rem)] items-start gap-2 rounded-md px-2 py-1 text-left hover:bg-zinc-100 dark:hover:bg-zinc-800/60 ${className}`}
    >
      <span className={value ? '' : 'text-zinc-400'}>{value || placeholder}</span>
      <Pencil size={14} className="mt-[0.35em] shrink-0 text-zinc-400 opacity-0 transition-opacity group-hover:opacity-100" aria-hidden />
    </button>
  )
}

// TagEditor shows an artifact's tags and, for people who can manage it, toggles them or creates new ones.
export function TagEditor({
  value,
  available,
  editable,
  onSave,
  onCreate,
}: {
  value: string[]
  available: string[] | null
  editable: boolean
  onSave: (tags: string[]) => Promise<void>
  onCreate: (name: string) => Promise<string>
}) {
  const [open, setOpen] = useState(false)
  const box = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: MouseEvent) => box.current && !box.current.contains(e.target as Node) && setOpen(false)
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', esc)
    return () => {
      document.removeEventListener('mousedown', close)
      document.removeEventListener('keydown', esc)
    }
  }, [open])

  if (!editable && value.length === 0) return null
  const toggle = (t: string) => onSave(value.includes(t) ? value.filter((x) => x !== t) : [...value, t].sort()).catch(() => {})

  return (
    <div ref={box} className="relative flex flex-wrap items-center gap-1">
      {value.map((t) => (
        <TagChip key={t} name={t} to={`/?tag=${encodeURIComponent(t)}`} />
      ))}
      {editable && (
        <button
          type="button"
          onClick={() => setOpen(!open)}
          aria-expanded={open}
          className="inline-flex items-center gap-0.5 rounded-full border border-dashed border-zinc-300 px-2 py-0.5 text-xs font-medium text-zinc-500 hover:border-zinc-400 hover:text-zinc-800 dark:border-zinc-700 dark:hover:text-zinc-200"
        >
          <Plus size={12} /> {value.length ? 'Edit tags' : 'Add tags'}
        </button>
      )}
      {open && (
        <div className="absolute left-0 top-full z-30 mt-2 w-72 rounded-lg border border-zinc-200 bg-white p-3 shadow-lg dark:border-zinc-700 dark:bg-zinc-900">
          {!available ? (
            <p className="text-sm text-zinc-500">Loading…</p>
          ) : (
            <div className="space-y-3">
              {available.length > 0 && (
                <div className="flex flex-wrap gap-1.5">
                  {available.map((t) => (
                    <ToggleChip key={t} label={t} selected={value.includes(t)} onClick={() => toggle(t)} />
                  ))}
                </div>
              )}
              <NewTagInput onCreate={async (n) => onSave([...value, await onCreate(n)].sort())} />
            </div>
          )}
        </div>
      )}
    </div>
  )
}
