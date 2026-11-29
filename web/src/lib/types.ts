export type Role = 'admin' | 'member'
export type AccessLevel = 'public' | 'public_password' | 'internal_view' | 'internal_write'

export interface User {
  id: string
  email: string
  name: string
  avatarUrl?: string
  role: Role
  createdAt: string
  disabledAt?: string
}

export interface Invite {
  email: string
  role: Role
  invitedBy: string
  createdAt: string
}

export interface Provider {
  id: string
  name: string
  startUrl: string
}

export interface SessionView {
  user: User | null
  providers: Provider[]
  setupNeeded: boolean
  contentDomain: string
  baseUrl: string
}

export interface Check {
  id: string
  label: string
  ok: boolean
  detail?: string
  blocker: boolean
}

export interface SetupStatus {
  needed: boolean
  checks: Check[]
  googleFromEnv: boolean
  googleReady: boolean
  allowedDomains: string[]
  redirectUri: string
}

export interface AuditEntry {
  id: number
  at: string
  actorEmail?: string
  action: string
  targetType?: string
  targetId?: string
  detail?: unknown
}
