import type { ReactNode } from 'react'
import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { Layout } from './components/Layout'
import { Spinner } from './components/ui'
import { SessionProvider, useSession } from './context/session'
import { AdminPage } from './pages/AdminPage'
import { ArtifactPage } from './pages/ArtifactPage'
import { ArtifactsPage } from './pages/ArtifactsPage'
import { LoginPage } from './pages/LoginPage'
import { SetupPage } from './pages/SetupPage'
import { CLILoginPage } from './pages/CLILoginPage'
import { ConnectPage } from './pages/ConnectPage'
import { TagsPage } from './pages/TagsPage'
import { ConsentPage } from './pages/ConsentPage'
import { UploadLinkPage } from './pages/UploadLinkPage'

function RequireUser({ children }: { children: ReactNode }) {
  const { session, loading } = useSession()
  const location = useLocation()
  if (loading) return <Spinner />
  if (!session?.user) return <Navigate to={`/login?next=${encodeURIComponent(location.pathname + location.search)}`} replace />
  return <>{children}</>
}

export default function App() {
  return (
    <SessionProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/setup" element={<SetupPage />} />
          <Route
            path="/oauth/consent"
            element={
              <RequireUser>
                <ConsentPage />
              </RequireUser>
            }
          />
          <Route
            path="/cli/login"
            element={
              <RequireUser>
                <CLILoginPage />
              </RequireUser>
            }
          />
          <Route
            element={
              <RequireUser>
                <Layout />
              </RequireUser>
            }
          >
            <Route path="/" element={<ArtifactsPage />} />
            <Route path="/a/:slug" element={<ArtifactPage />} />
            <Route path="/tags" element={<TagsPage />} />
            <Route path="/connect" element={<ConnectPage />} />
            <Route path="/upload/:id" element={<UploadLinkPage />} />
            <Route path="/admin/*" element={<AdminPage />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </SessionProvider>
  )
}
