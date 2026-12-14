import { KeyRound } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { ApiError, authApi } from '../lib/api'
import { useSession } from '../store/session'
import { useToast } from '../store/toast'
import { Button } from './ui/Button'
import { TextField } from './ui/Field'
import { Modal } from './ui/Modal'

const encoder = new TextEncoder()

/** Cambio de contraseña del usuario autenticado. Al terminar cierra la sesión
 *  (el backend revoca todas las sesiones anteriores) para forzar un re-login. */
export function PasswordModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { logout } = useSession()
  const toast = useToast()
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const reset = () => {
    setCurrent('')
    setNext('')
    setConfirm('')
    setError(null)
  }

  const close = () => {
    if (submitting) return
    reset()
    onClose()
  }

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (!current) return setError('Escribe tu contraseña actual.')
    if (encoder.encode(next).length < 8) return setError('La nueva contraseña debe tener al menos 8 caracteres.')
    if (encoder.encode(next).length > 72) return setError('La nueva contraseña no puede exceder 72 bytes.')
    if (next !== confirm) return setError('La confirmación no coincide con la nueva contraseña.')
    if (next === current) return setError('La nueva contraseña debe ser distinta de la actual.')

    setSubmitting(true)
    setError(null)
    try {
      await authApi.changePassword(current, next)
      toast('Contraseña actualizada. Inicia sesión de nuevo.')
      reset()
      onClose()
      await logout()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'No se pudo cambiar la contraseña.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={close}
      title="Cambiar contraseña"
      footer={
        <>
          <Button variant="secondary" onClick={close} disabled={submitting}>
            Cancelar
          </Button>
          <Button type="submit" form="password-form" icon={KeyRound} disabled={submitting}>
            {submitting ? 'Actualizando…' : 'Cambiar contraseña'}
          </Button>
        </>
      }
    >
      <form id="password-form" onSubmit={submit} className="space-y-4" noValidate>
        <TextField
          label="Contraseña actual"
          type="password"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setCurrent(e.target.value)}
        />
        <TextField
          label="Nueva contraseña"
          type="password"
          autoComplete="new-password"
          hint="Mínimo 8 caracteres."
          value={next}
          onChange={(e) => setNext(e.target.value)}
        />
        <TextField
          label="Confirmar nueva contraseña"
          type="password"
          autoComplete="new-password"
          value={confirm}
          onChange={(e) => setConfirm(e.target.value)}
        />
        {error && (
          <p className="text-sm font-medium text-danger-fg" role="alert">
            {error}
          </p>
        )}
        <p className="text-xs text-fg-muted">Por seguridad, al cambiarla se cerrarán todas tus sesiones y deberás iniciar sesión otra vez.</p>
      </form>
    </Modal>
  )
}
