import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'

export type Session = { role: 'admin'; name: string } | { role: 'member'; memberId: string }

interface SessionCtx {
  session: Session | null
  login: (s: Session) => void
  logout: () => void
}

const Ctx = createContext<SessionCtx | null>(null)
const KEY = 'cf-session'

function load(): Session | null {
  try {
    const raw = sessionStorage.getItem(KEY)
    return raw ? (JSON.parse(raw) as Session) : null
  } catch {
    return null
  }
}

/**
 * Sesión simulada para el prototipo. En producción la identidad y el rol
 * deben venir del backend (token/cookie) y nunca del cliente.
 */
export function SessionProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(load)
  const login = useCallback((s: Session) => {
    sessionStorage.setItem(KEY, JSON.stringify(s))
    setSession(s)
    location.hash = s.role === 'admin' ? '/admin' : '/mi-cuenta'
  }, [])
  const logout = useCallback(() => {
    sessionStorage.removeItem(KEY)
    setSession(null)
    location.hash = '/'
  }, [])
  const value = useMemo(() => ({ session, login, logout }), [session, login, logout])
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>
}

export function useSession() {
  const ctx = useContext(Ctx)
  if (!ctx) throw new Error('useSession fuera de SessionProvider')
  return ctx
}
