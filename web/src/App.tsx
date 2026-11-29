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
            element={
              <RequireUser>
                <Layout />
              </RequireUser>
            }
          >
            <Route path="/" element={<ArtifactsPage />} />
            <Route path="/a/:slug" element={<ArtifactPage />} />
            <Route path="/admin/*" element={<AdminPage />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </SessionProvider>
  )
}
