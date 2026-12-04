import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Check, Copy, Eye, EyeOff } from 'lucide-react'
import { Card, ErrorBanner, Select, Spinner } from '../../components/ui'
import { api } from '../../lib/api'
import { accessLabel } from '../../lib/access'
import { bytes, relativeTime } from '../../lib/format'
import type { Artifact, User } from '../../lib/types'

type Row = Artifact & { fileBytes: number; dataBytes: number }

export function ArtifactsTab() {
  const [rows, setRows] = useState<Row[] | null>(null)
  const [users, setUsers] = useState<User[]>([])
  const [error, setError] = useState<unknown>(null)

  const load = useCallback(async () => {
    try {
      const [a, p] = await Promise.all([api.get<{ artifacts: Row[] }>('/_api/admin/artifacts'), api.get<{ users: User[] }>('/_api/people')])
      setRows(a.artifacts)
      setUsers(p.users)
    } catch (e) {
      setError(e)
    }
  }, [])
  useEffect(() => {
    load()
  }, [load])

  if (!rows) return error ? <ErrorBanner error={error} /> : <Spinner />
  const total = rows.reduce((n, r) => n + r.fileBytes + r.dataBytes, 0)
  return (
    <div className="space-y-3">
      <ErrorBanner error={error} />
      <p className="text-sm text-zinc-500">
        {rows.length} artifacts using {bytes(total)}. Archived artifacts are on the{' '}
        <Link to="/" className="underline">
          Artifacts
        </Link>{' '}
        page under Archived.
      </p>
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-zinc-200 text-xs uppercase tracking-wide text-zinc-500 dark:border-zinc-800">
            <tr>
              <th className="px-4 py-2 font-medium">Artifact</th>
              <th className="px-4 py-2 font-medium">Access</th>
              <th className="px-4 py-2 font-medium">Files</th>
              <th className="px-4 py-2 font-medium">Data</th>
              <th className="px-4 py-2 font-medium">Updated</th>
              <th className="px-4 py-2 font-medium">Owner</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-zinc-100 dark:divide-zinc-800">
            {rows.map((r) => (
              <tr key={r.id}>
                <td className="max-w-64 truncate px-4 py-2">
                  <Link to={`/a/${r.slug}`} className="font-medium hover:underline">
                    {r.title}
                  </Link>
                </td>
                <td className="whitespace-nowrap px-4 py-2">
                  {accessLabel(r.access)}
                  {r.access === 'public_password' && <PasswordReveal artifactId={r.id} />}
                </td>
                <td className="whitespace-nowrap px-4 py-2 tabular-nums">{bytes(r.fileBytes)}</td>
                <td className="whitespace-nowrap px-4 py-2 tabular-nums">{r.dataBytes ? bytes(r.dataBytes) : '–'}</td>
                <td className="whitespace-nowrap px-4 py-2 text-zinc-500">{relativeTime(r.updatedAt)}</td>
                <td className="px-4 py-2">
                  <Select
                    aria-label={`Owner of ${r.title}`}
                    value={r.ownerId}
                    className="min-w-44"
                    onChange={(e) => api.patch(`/_api/artifacts/${r.id}`, { ownerId: e.target.value }).then(load).catch(setError)}
                  >
                    {users.map((u) => (
                      <option key={u.id} value={u.id}>
                        {u.email}
                      </option>
                    ))}
                  </Select>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </Card>
    </div>
  )
}

function PasswordReveal({ artifactId }: { artifactId: string }) {
  const [password, setPassword] = useState<string | null>(null)
  const [error, setError] = useState('')
  const [copied, setCopied] = useState(false)

  async function reveal() {
    setError('')
    try {
      const r = await api.get<{ password: string }>(`/_api/admin/artifacts/${artifactId}/password`)
      setPassword(r.password)
    } catch (e) {
      const message = e instanceof Error ? e.message : String(e)
      setError(message.charAt(0).toUpperCase() + message.slice(1))
    }
  }
  async function copy() {
    if (!password) return
    await navigator.clipboard.writeText(password)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  const iconButton = 'rounded p-1 text-zinc-400 hover:bg-zinc-100 hover:text-zinc-700 dark:hover:bg-zinc-800 dark:hover:text-zinc-200'
  return (
    <div className="mt-1 text-xs">
      {password === null ? (
        <button type="button" onClick={reveal} className="inline-flex items-center gap-1 text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200">
          <Eye size={13} /> Show password
        </button>
      ) : (
        <span className="inline-flex items-center gap-0.5">
          <code className="mr-1 rounded bg-zinc-100 px-1.5 py-0.5 font-mono text-zinc-800 dark:bg-zinc-800 dark:text-zinc-100">{password}</code>
          <button type="button" onClick={copy} className={iconButton} aria-label="Copy password" title="Copy">
            {copied ? <Check size={13} /> : <Copy size={13} />}
          </button>
          <button type="button" onClick={() => setPassword(null)} className={iconButton} aria-label="Hide password" title="Hide">
            <EyeOff size={13} />
          </button>
        </span>
      )}
      {error && <p className="mt-1 max-w-56 whitespace-normal text-red-600 dark:text-red-400">{error}</p>}
    </div>
  )
}
