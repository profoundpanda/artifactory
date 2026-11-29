import { accessLevels } from '../lib/access'
import type { AccessLevel } from '../lib/types'
import { Input } from './ui'

export function AccessFields({
  level,
  onLevel,
  password,
  onPassword,
  hasPassword,
}: {
  level: AccessLevel
  onLevel: (l: AccessLevel) => void
  password: string
  onPassword: (p: string) => void
  hasPassword?: boolean
}) {
  return (
    <fieldset className="space-y-2">
      <legend className="mb-1.5 text-sm font-medium">Who can open it</legend>
      {accessLevels.map((l) => (
        <label
          key={l.value}
          className={`flex cursor-pointer gap-3 rounded-md border px-3 py-2.5 ${level === l.value ? 'border-accent bg-accent-soft/40 dark:bg-teal-950/40' : 'border-zinc-200 dark:border-zinc-800'}`}
        >
          <input type="radio" name="access" className="mt-1 accent-[var(--color-accent)]" checked={level === l.value} onChange={() => onLevel(l.value)} />
          <span>
            <span className="block text-sm font-medium">{l.label}</span>
            <span className="block text-xs text-zinc-500">{l.description}</span>
          </span>
        </label>
      ))}
      {level === 'public_password' && (
        <Input
          type="password"
          aria-label="Password"
          placeholder={hasPassword ? 'Leave empty to keep the current password' : 'Password (at least 6 characters)'}
          value={password}
          onChange={(e) => onPassword(e.target.value)}
          autoComplete="new-password"
        />
      )}
    </fieldset>
  )
}
