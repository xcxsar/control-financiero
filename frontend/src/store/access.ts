import { useMemo } from 'react'
import { buildStatement } from '../domain/ledger'
import { useFinanceStore } from './finance'
import { useSession } from './session'

export class AccessError extends Error {
  constructor(message = 'No tienes permiso para consultar esta información.') {
    super(message)
    this.name = 'AccessError'
  }
}

/**
 * Acceso completo (lectura y escritura). Solo el administrador.
 * Un miembro que intente abrir una ruta de administración recibe AccessError.
 */
export function useAdminFinance() {
  const { session } = useSession()
  const store = useFinanceStore()
  if (!session || session.role !== 'admin') {
    throw new AccessError('Esta sección es exclusiva del administrador del sitio.')
  }
  return { ...store, actor: session.name }
}

/**
 * Estado de cuenta con aislamiento por perfil (prevención de IDOR):
 * - Un miembro SIEMPRE recibe su propio estado de cuenta; si pide otro id, se rechaza.
 * - El administrador puede consultar cualquier miembro indicando su id.
 * Solo expone datos de lectura: no regresa ninguna acción de escritura.
 *
 * Nota: en producción esta misma regla debe aplicarse en el backend; el cliente
 * nunca es una barrera de seguridad suficiente.
 */
export function useStatement(requestedMemberId?: string) {
  const { session } = useSession()
  const { data } = useFinanceStore()

  let targetId: string | null = null
  let denied: string | null = null
  if (!session) denied = 'Inicia sesión para consultar tu estado de cuenta.'
  else if (session.role === 'member') {
    if (requestedMemberId && requestedMemberId !== session.memberId) {
      denied = 'Solo puedes consultar tu propia información financiera.'
    } else targetId = session.memberId
  } else if (requestedMemberId) targetId = requestedMemberId
  else denied = 'Selecciona un miembro.'

  const statement = useMemo(() => (targetId ? buildStatement(data, targetId) : null), [data, targetId])
  if (denied) throw new AccessError(denied)
  if (!statement) throw new AccessError('El miembro solicitado no existe.')
  return statement
}
