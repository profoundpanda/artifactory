import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { Archive, ArrowLeft, ExternalLink, History, Settings, Upload, Undo2 } from 'lucide-react'
import { TagChip, TagPicker } from '../components/Tags'
import { AccessIcon } from './ArtifactsPage'
import { useTags } from '../lib/tags'
import { AccessFields } from '../components/AccessFields'
import { DataPanel } from '../components/DataPanel'
import { KindIcon, kindLabels } from '../components/KindIcon'
import { PublishDialog } from '../components/PublishDialog'
import { Avatar, Badge, Button, Card, ErrorBanner, Field, Input, LinkButton, Modal, Spinner, Textarea } from '../components/ui'
import { CopyLine } from './SetupPage'
import { api } from '../lib/api'
import { accessLabel } from '../lib/access'
import { relativeTime } from '../lib/format'
import type { AccessLevel, Artifact, Version } from '../lib/types'

export function ArtifactPage() {
  const { slug = '' } = useParams()
  const navigate = useNavigate()
  const [artifact, setArtifact] = useState<Artifact | null>(null)
  const [versions, setVersions] = useState<Version[]>([])
  const [error, setError] = useState<unknown>(null)
  const [dialog, setDialog] = useState<'publish' | 'settings' | null>(null)

  const load = useCallback(async () => {
    try {
      const a = await api.get<Artifact>(`/_api/artifacts/${slug}`)
      setArtifact(a)
      if (!a.deletedAt) setVersions((await api.get<{ versions: Version[] }>(`/_api/artifacts/${a.id}/versions`)).versions)
    } catch (e) {
      setError(e)
    }
  }, [slug])

  useEffect(() => {
    load()
  }, [load])

  async function run(fn: () => Promise<unknown>) {
    setError(null)
    try {
      await fn()
      await load()
    } catch (e) {
      setError(e)
    }
  }

  if (!artifact) return error ? <ErrorBanner error={error} /> : <Spinner />
  const a = artifact

  return (
    <div className="space-y-6">
      <Link to="/" className="inline-flex items-center gap-1 text-sm text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200">
        <ArrowLeft size={14} /> Artifacts
      </Link>
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex min-w-0 flex-1 items-start gap-4">
          <span className="rounded-xl bg-white p-3 text-zinc-600 shadow-sm ring-1 ring-zinc-200 dark:bg-zinc-900 dark:text-zinc-300 dark:ring-zinc-800">
            <KindIcon kind={a.kind} size={24} />
          </span>
          <div className="min-w-0 space-y-1.5">
            <h1 className="text-2xl font-semibold tracking-tight">{a.title}</h1>
            {a.description && <p className="max-w-2xl text-zinc-600 dark:text-zinc-400">{a.description}</p>}
            {a.tags.length > 0 && (
              <div className="flex flex-wrap gap-1 pt-0.5">
                {a.tags.map((t) => (
                  <TagChip key={t} name={t} to={`/?tag=${encodeURIComponent(t)}`} />
                ))}
              </div>
            )}
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          {a.deletedAt ? (
            a.permissions.canManage && (
              <Button variant="secondary" onClick={() => run(() => api.post(`/_api/artifacts/${a.id}/untrash`))}>
                <Undo2 size={16} /> Restore
              </Button>
            )
          ) : (
            <>
              {a.permissions.canManage && (
                <Button variant="secondary" onClick={() => setDialog('settings')}>
                  <Settings size={16} /> Settings
                </Button>
              )}
              {a.permissions.canWrite && (
                <Button variant="secondary" onClick={() => setDialog('publish')}>
                  <Upload size={16} /> Update
                </Button>
              )}
              <LinkButton href={a.url} variant="primary">
                <ExternalLink size={16} /> Open
              </LinkButton>
            </>
          )}
        </div>
      </div>

      <ErrorBanner error={error} />
      {a.deletedAt && (
        <div className="rounded-md bg-amber-50 px-3 py-2 text-sm text-amber-900 dark:bg-amber-950 dark:text-amber-200">
          This artifact is archived. Its link doesn't work until it is restored.
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_280px]">
        <div className="min-w-0 space-y-6">
          {!a.deletedAt && (
            <Card className="space-y-3 p-4">
              <h2 className="text-sm font-semibold">Share</h2>
              <CopyLine value={a.url} />
              <p className="text-xs text-zinc-500">
                {a.access === 'private' && 'Only you and admins can open it.'}
                {a.access === 'public' && 'Anyone with this link can open it.'}
                {a.access === 'public_password' && 'Anyone with this link and the password can open it.'}
                {a.access === 'internal_view' && 'People who sign in to this instance can open it.'}
                {a.access === 'internal_write' && 'People who sign in to this instance can open it and publish new versions.'}
              </p>
            </Card>
          )}

          {versions.length > 0 && (
            <section>
              <h2 className="mb-2 flex items-center gap-2 text-sm font-semibold">
                <History size={16} /> Versions
              </h2>
              <Card className="divide-y divide-zinc-200 dark:divide-zinc-800">
                {versions.map((v) => (
                  <div key={v.id} className="px-4 py-3">
                    <div className="flex flex-wrap items-center gap-3">
                      <span className="w-10 font-mono text-sm font-medium">v{v.number}</span>
                      {v.number === a.currentVersion && <Badge tone="accent">current</Badge>}
                      <div className="flex min-w-0 flex-1 items-center gap-2 text-sm">
                        {v.author && <Avatar name={v.author.name || v.author.email} src={v.author.avatarUrl} size={20} />}
                        <span className="truncate text-zinc-600 dark:text-zinc-400">
                          {v.message || 'Published'} · {relativeTime(v.updatedAt)}
                        </span>
                      </div>
                      <a href={v.url} className="text-sm text-accent hover:underline" target="_blank" rel="noreferrer">
                        View
                      </a>
                      {a.permissions.canWrite && v.number !== a.currentVersion && (
                        <button
                          type="button"
                          className="text-sm text-zinc-600 hover:underline dark:text-zinc-400"
                          onClick={() => run(() => api.post(`/_api/artifacts/${a.id}/restore`, { version: v.number }))}
                        >
                          Restore
                        </button>
                      )}
                    </div>
                    {v.number === a.currentVersion &&
                      v.revisions?.map((r) => (
                        <div key={r.id} className="ml-[52px] mt-2 flex flex-wrap items-center gap-2 text-xs text-zinc-500">
                          <span>Overwritten {relativeTime(r.replacedAt)}</span>
                          <button
                            type="button"
                            className="text-accent hover:underline"
                            onClick={() => run(() => api.post(`/_api/artifacts/${a.id}/revisions/${r.id}/restore`))}
                          >
                            Undo this overwrite
                          </button>
                        </div>
                      ))}
                  </div>
                ))}
              </Card>
            </section>
          )}

          {a.permissions.canManage && !a.deletedAt && <DataPanel artifactId={a.id} />}
        </div>
        <Details artifact={a} />
      </div>

      {dialog === 'publish' && (
        <PublishDialog
          artifact={a}
          onClose={() => setDialog(null)}
          onPublished={() => {
            setDialog(null)
            load()
          }}
        />
      )}
      {dialog === 'settings' && (
        <SettingsDialog
          artifact={a}
          onClose={() => setDialog(null)}
          onSaved={(updated) => {
            setDialog(null)
            if (updated.slug !== slug) navigate(`/a/${updated.slug}`, { replace: true })
            else load()
          }}
          onTrash={() => run(() => api.del(`/_api/artifacts/${a.id}`)).then(() => navigate('/'))}
        />
      )}
    </div>
  )
}

function Details({ artifact: a }: { artifact: Artifact }) {
  const owner = a.owner?.name || a.owner?.email || ''
  const rows: [string, React.ReactNode][] = [
    ['Type', kindLabels[a.kind] ?? a.kind],
    [
      'Owner',
      <span key="owner" className="flex items-center gap-2">
        {a.owner && <Avatar name={owner} src={a.owner.avatarUrl} size={20} />}
        <span className="truncate">{owner}</span>
      </span>,
    ],
    [
      'Access',
      <span key="access" className="flex items-center gap-1.5">
        <AccessIcon level={a.access} size={13} /> {accessLabel(a.access)}
      </span>,
    ],
    ['Version', `v${a.currentVersion}`],
    ['Updated', relativeTime(a.updatedAt)],
    ['Created', new Date(a.createdAt).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' })],
  ]
  return (
    <aside>
      <Card className="p-4">
        <h2 className="mb-3 text-sm font-semibold">Details</h2>
        <dl className="space-y-2.5 text-sm">
          {rows.map(([k, v]) => (
            <div key={k} className="flex items-center justify-between gap-3">
              <dt className="text-zinc-500">{k}</dt>
              <dd className="min-w-0 text-right text-zinc-800 dark:text-zinc-200">{v}</dd>
            </div>
          ))}
        </dl>
      </Card>
    </aside>
  )
}

function SettingsDialog({
  artifact,
  onClose,
  onSaved,
  onTrash,
}: {
  artifact: Artifact
  onClose: () => void
  onSaved: (a: Artifact) => void
  onTrash: () => void
}) {
  const [title, setTitle] = useState(artifact.title)
  const [description, setDescription] = useState(artifact.description)
  const [tags, setTags] = useState(artifact.tags)
  const available = useTags()
  const [slug, setSlug] = useState(artifact.slug)
  const [level, setLevel] = useState<AccessLevel>(artifact.access)
  const [password, setPassword] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [saving, setSaving] = useState(false)

  async function save() {
    setSaving(true)
    setError(null)
    try {
      onSaved(await api.patch<Artifact>(`/_api/artifacts/${artifact.id}`, { title, description, tags, slug, access: level, ...(password ? { password } : {}) }))
    } catch (e) {
      setError(e)
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      title="Artifact settings"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" className="mr-auto text-red-600" onClick={onTrash}>
            <Archive size={16} /> Archive
          </Button>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button onClick={save} disabled={saving}>
            Save
          </Button>
        </>
      }
    >
      <ErrorBanner error={error} />
      <Field label="Title" htmlFor="s-title">
        <Input id="s-title" value={title} onChange={(e) => setTitle(e.target.value)} />
      </Field>
      <Field label="Description" hint={`${description.length}/300 · One sentence on what it is and who it's for. Used in search.`} htmlFor="s-desc">
        <Textarea id="s-desc" rows={2} maxLength={300} value={description} onChange={(e) => setDescription(e.target.value)} />
      </Field>
      <Field label="Tags">{available ? <TagPicker available={available.map((t) => t.name)} value={tags} onChange={setTags} /> : <Spinner />}</Field>
      <Field label="Link name" hint="Changing it breaks links that were already shared." htmlFor="s-slug">
        <Input id="s-slug" value={slug} onChange={(e) => setSlug(e.target.value.toLowerCase())} />
      </Field>
      <AccessFields level={level} onLevel={setLevel} password={password} onPassword={setPassword} hasPassword={artifact.hasPassword} />
    </Modal>
  )
}
