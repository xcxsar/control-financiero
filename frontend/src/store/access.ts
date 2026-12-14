import { useCallback, useEffect, useState } from 'react'
import type { Statement } from '../domain/ledger'
import { ApiError, financeApi, mapApiStatement } from '../lib/api'
import { useFinanceStore } from './finance'
import { useSession } from './session'

export class AccessError extends Error {
  constructor(message = 'No tienes permiso para consultar esta información.') {
    super(message)
    this.name = 'AccessError'
  }
}

export function useAdminFinance() {
  const { session } = useSession()
  const store = useFinanceStore()
  if (!session || session.role !== 'admin') {
    throw new AccessError('Esta sección es exclusiva del administrador del sitio.')
  }
  return { ...store, actor: session.name }
}

/**
 * Estado de cuenta respaldado por el backend con aislamiento por perfil:
 * - Un miembro SIEMPRE consulta /api/v1/me/statement (su propio JWT).
 * - El administrador consulta /api/v1/members/{id}/statement.
 */
export function useStatement(requestedMemberId?: string) {
  const { session } = useSession()

  let denied: string | null = null
  let mode: 'me' | 'admin' | null = null
  let targetNumId = 0

  if (!session) {
    denied = 'Inicia sesión para consultar tu estado de cuenta.'
  } else if (session.role === 'member') {
    if (requestedMemberId && requestedMemberId !== session.memberId) {
      denied = 'Solo puedes consultar tu propia información financiera.'
    } else {
      mode = 'me'
    }
  } else if (requestedMemberId) {
    targetNumId = Number(requestedMemberId)
    if (!Number.isInteger(targetNumId) || targetNumId <= 0) {
      denied = 'El miembro solicitado no existe.'
    } else {
      mode = 'admin'
    }
  } else {
    denied = 'Selecciona un miembro.'
  }

  if (denied) throw new AccessError(denied)

  const [statement, setStatement] = useState<Statement | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    if (!mode) return
    setLoading(true)
    setError(null)
    try {
      const res = mode === 'me' ? await financeApi.getMyStatement() : await financeApi.getMemberStatement(targetNumId)
      setStatement(mapApiStatement(res))
    } catch (err) {
      if (err instanceof ApiError && err.status === 403) {
        setError('No tienes permiso para consultar esta información.')
      } else if (err instanceof ApiError) {
        setError(err.message)
      } else {
        setError('No se pudo cargar el estado de cuenta.')
      }
    } finally {
      setLoading(false)
    }
  }, [mode, targetNumId])

  useEffect(() => {
    void load()
  }, [load])

  return { statement, loading, error, reload: load }
}
