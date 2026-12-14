import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { authApi, clearStoredTokens, loadStoredTokens, setUnauthorizedHandler, type ApiUserProfile } from '../lib/api'

export type Session =
  | {
      role: 'admin'
      userId: number
      name: string
      email: string
      user: ApiUserProfile
    }
  | {
      role: 'member'
      userId: number
      memberId: string
      memberNumber: string | null
      name: string
      email: string
      user: ApiUserProfile
    }

interface SessionCtx {
  session: Session | null
  ready: boolean
  login: (identifier: string, password: string) => Promise<void>
  logout: () => Promise<void>
}

const Ctx = createContext<SessionCtx | null>(null)
const USER_KEY = 'cf-session-user'

function toSession(user: ApiUserProfile): Session {
  if (user.rol === 'ADMIN') {
    return {
      role: 'admin',
      userId: user.id_usuario,
      name: user.nombre_completo,
      email: user.correo,
      user,
    }
  }
  return {
    role: 'member',
    userId: user.id_usuario,
    memberId: String(user.id_usuario),
    memberNumber: user.numero_socio,
    name: user.nombre_completo,
    email: user.correo,
    user,
  }
}

function loadCachedSession(): Session | null {
  try {
    if (!loadStoredTokens()) return null
    const raw = sessionStorage.getItem(USER_KEY)
    return raw ? toSession(JSON.parse(raw) as ApiUserProfile) : null
  } catch {
    return null
  }
}

function saveCachedUser(user: ApiUserProfile | null) {
  if (!user) {
    sessionStorage.removeItem(USER_KEY)
    return
  }
  sessionStorage.setItem(USER_KEY, JSON.stringify(user))
}

export function SessionProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(loadCachedSession)
  const [ready, setReady] = useState<boolean>(() => !loadStoredTokens())

  const clearLocalSession = useCallback(() => {
    clearStoredTokens()
    saveCachedUser(null)
    setSession(null)
    location.hash = '/'
  }, [])

  useEffect(() => {
    setUnauthorizedHandler(clearLocalSession)
    return () => setUnauthorizedHandler(null)
  }, [clearLocalSession])

  useEffect(() => {
    if (!loadStoredTokens()) {
      setReady(true)
      return
    }
    let active = true
    authApi
      .me()
      .then((user) => {
        if (!active) return
        saveCachedUser(user)
        setSession(toSession(user))
      })
      .catch(() => {
        if (!active) return
        clearLocalSession()
      })
      .finally(() => {
        if (active) setReady(true)
      })
    return () => {
      active = false
    }
  }, [clearLocalSession])

  const login = useCallback(async (identifier: string, password: string) => {
    const res = await authApi.login(identifier, password)
    saveCachedUser(res.user)
    const next = toSession(res.user)
    setSession(next)
    location.hash = next.role === 'admin' ? '/admin' : '/mi-cuenta'
  }, [])

  const logout = useCallback(async () => {
    await authApi.logout()
    clearLocalSession()
  }, [clearLocalSession])

  const value = useMemo(() => ({ session, ready, login, logout }), [session, ready, login, logout])
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>
}

export function useSession() {
  const ctx = useContext(Ctx)
  if (!ctx) throw new Error('useSession fuera de SessionProvider')
  return ctx
}
