import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { EyeOff, Lock, Globe, Users, Plus, Search } from 'lucide-react'
import { Badge, Button, Card, Empty, ErrorBanner, Input, PageHeader, Spinner } from '../components/ui'
import { KindIcon, kindLabels } from '../components/KindIcon'
import { PublishDialog } from '../components/PublishDialog'
import { api } from '../lib/api'
import { accessLabel } from '../lib/access'
import { relativeTime } from '../lib/format'
import type { Artifact } from '../lib/types'

type Scope = 'all' | 'mine' | 'trash'

export function ArtifactsPage() {
  const [artifacts, setArtifacts] = useState<Artifact[] | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [scope, setScope] = useState<Scope>('all')
  const [query, setQuery] = useState('')
  const [publishing, setPublishing] = useState(false)
  const navigate = useNavigate()

  const load = useCallback(() => {
    const params = new URLSearchParams()
    if (scope === 'mine') params.set('mine', '1')
    if (scope === 'trash') params.set('trash', '1')
    if (query) params.set('q', query)
    api
      .get<{ artifacts: Artifact[] }>(`/_api/artifacts?${params}`)
      .then((r) => setArtifacts(r.artifacts))
      .catch(setError)
  }, [scope, query])

  useEffect(() => {
    const t = setTimeout(load, query ? 200 : 0)
    return () => clearTimeout(t)
  }, [load, query])

  return (
    <>
      <PageHeader
        title="Artifacts"
        description="Everything your team has published. Ask your assistant to publish, or upload here."
        actions={
          <Button onClick={() => setPublishing(true)}>
            <Plus size={16} /> Publish
          </Button>
        }
      />
      <div className="mb-5 flex flex-wrap items-center gap-3">
        <div className="flex rounded-md border border-zinc-200 p-0.5 text-sm dark:border-zinc-800">
          {(['all', 'mine', 'trash'] as Scope[]).map((s) => (
            <button
              key={s}
              onClick={() => setScope(s)}
              className={`rounded px-3 py-1 ${scope === s ? 'bg-zinc-100 font-medium dark:bg-zinc-800' : 'text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200'}`}
            >
              {s === 'all' ? 'All' : s === 'mine' ? 'Mine' : 'Archived'}
            </button>
          ))}
        </div>
        <div className="relative min-w-48 flex-1 sm:max-w-xs">
          <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400" />
          <Input aria-label="Search" placeholder="Search" value={query} onChange={(e) => setQuery(e.target.value)} className="pl-8" />
        </div>
      </div>
      <ErrorBanner error={error} />
      {!artifacts ? (
        <Spinner />
      ) : artifacts.length === 0 ? (
        <Empty title={scope === 'trash' ? 'Nothing is archived' : 'Nothing published yet'}>
          {scope !== 'trash' && (
            <>
              Ask your assistant to publish something, or <button className="text-accent hover:underline" onClick={() => setPublishing(true)}>upload a file</button>.
              <br />
              <Link to="/connect" className="text-accent hover:underline">
                Connect your assistant
              </Link>{' '}
              first if you haven't.
            </>
          )}
        </Empty>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {artifacts.map((a) => (
            <ArtifactCard key={a.id} artifact={a} />
          ))}
        </div>
      )}
      {publishing && <PublishDialog onClose={() => setPublishing(false)} onPublished={(r) => navigate(`/a/${r.artifact.slug}`)} />}
    </>
  )
}

function AccessIcon({ level }: { level: Artifact['access'] }) {
  if (level === 'public') return <Globe size={13} />
  if (level === 'public_password') return <Lock size={13} />
  if (level === 'private') return <EyeOff size={13} />
  return <Users size={13} />
}

function ArtifactCard({ artifact: a }: { artifact: Artifact }) {
  return (
    <Link to={`/a/${a.slug}`} className="group">
      <Card className="flex h-full flex-col gap-3 p-4 transition-colors group-hover:border-zinc-400 dark:group-hover:border-zinc-600">
        <div className="flex items-start gap-3">
          <span className="rounded-md bg-zinc-100 p-2 text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300">
            <KindIcon kind={a.kind} />
          </span>
          <div className="min-w-0 flex-1">
            <h2 className="truncate font-medium">{a.title}</h2>
            <p className="truncate text-xs text-zinc-500">{kindLabels[a.kind] ?? a.kind} · v{a.currentVersion}</p>
          </div>
        </div>
        <div className="mt-auto flex flex-wrap items-center gap-2 text-xs text-zinc-500">
          <Badge tone={a.access.startsWith('public') ? 'warn' : 'neutral'}>
            <AccessIcon level={a.access} /> {accessLabel(a.access)}
          </Badge>
          <span className="truncate">
            {a.owner?.name || a.owner?.email} · {relativeTime(a.updatedAt)}
          </span>
        </div>
      </Card>
    </Link>
  )
}
