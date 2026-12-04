import type { AccessLevel } from './types'

export const accessLevels: { value: AccessLevel; label: string; description: string }[] = [
  { value: 'private', label: 'Only me', description: 'Only you and admins can view and publish changes.' },
  { value: 'internal_view', label: 'Internal · view', description: 'Signed-in members can view. Only you and admins can publish changes.' },
  { value: 'internal_write', label: 'Internal · edit', description: 'Signed-in members can view and publish new versions.' },
  { value: 'public_password', label: 'External · password', description: 'Anyone with the link and the password can view.' },
  { value: 'public', label: 'External · public link', description: 'Anyone with the link can view.' },
]

export function accessLabel(level: AccessLevel): string {
  return accessLevels.find((l) => l.value === level)?.label ?? level
}
