import type { User } from '../types'

const SESSION_KEY = 'jump-rope-hist-session'
export const SESSION_EXPIRED_EVENT = 'jump-rope-hist-session-expired'

export interface AuthSession {
  token: string
  user: User
}

export function getSession(): AuthSession | null {
  try {
    const stored = localStorage.getItem(SESSION_KEY)
    return stored ? (JSON.parse(stored) as AuthSession) : null
  } catch {
    localStorage.removeItem(SESSION_KEY)
    return null
  }
}

export function saveSession(session: AuthSession) {
  localStorage.setItem(SESSION_KEY, JSON.stringify(session))
}

export function clearSession() {
  localStorage.removeItem(SESSION_KEY)
}

export function expireSession() {
  clearSession()
  window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
}
