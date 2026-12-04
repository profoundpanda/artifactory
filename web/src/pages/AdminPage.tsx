import { NavLink, Navigate, Route, Routes } from 'react-router-dom'
import { PageHeader } from '../components/ui'
import { useSession } from '../context/session'
import { PeopleTab } from './admin/PeopleTab'
import { OverviewTab } from './admin/OverviewTab'
import { SettingsTab } from './admin/SettingsTab'
import { BackupsTab } from './admin/BackupsTab'
import { ArtifactsTab } from './admin/ArtifactsTab'
import { AuditTab } from './admin/AuditTab'
import { AppsTab } from './admin/AppsTab'
import { KeysTab } from './admin/KeysTab'
import { TagsTab } from './admin/TagsTab'

const tabs = [
  { path: 'overview', label: 'Overview', element: <OverviewTab /> },
  { path: 'people', label: 'People', element: <PeopleTab /> },
  { path: 'artifacts', label: 'Artifacts', element: <ArtifactsTab /> },
  { path: 'tags', label: 'Tags', element: <TagsTab /> },
  { path: 'settings', label: 'Settings', element: <SettingsTab /> },
  { path: 'backups', label: 'Backups', element: <BackupsTab /> },
  { path: 'apps', label: 'Connected apps', element: <AppsTab /> },
  { path: 'keys', label: 'API keys', element: <KeysTab /> },
  { path: 'audit', label: 'Audit log', element: <AuditTab /> },
]

export function AdminPage() {
  const { session } = useSession()
  if (session?.user?.role !== 'admin') return <Navigate to="/" replace />
  return (
    <>
      <PageHeader title="Admin" description="Manage who can sign in and how this instance behaves." />
      <nav className="mb-6 flex gap-1 overflow-x-auto border-b border-zinc-200 dark:border-zinc-800">
        {tabs.map((t) => (
          <NavLink
            key={t.path}
            to={`/admin/${t.path}`}
            className={({ isActive }) =>
              `-mb-px whitespace-nowrap border-b-2 px-3 py-2 text-sm font-medium ${isActive ? 'border-accent text-zinc-900 dark:text-white' : 'border-transparent text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200'}`
            }
          >
            {t.label}
          </NavLink>
        ))}
      </nav>
      <Routes>
        <Route index element={<Navigate to="overview" replace />} />
        {tabs.map((t) => (
          <Route key={t.path} path={t.path} element={t.element} />
        ))}
      </Routes>
    </>
  )
}
