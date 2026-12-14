import { AlertCircle, ChevronDown, Eye, EyeOff, ShieldCheck, UserRound } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { ThemeToggle } from '../components/ThemeToggle'
import { Button } from '../components/ui/Button'
import { TextField } from '../components/ui/Field'
import { ApiError } from '../lib/api'
import { cx } from '../lib/format'
import { useSession } from '../store/session'

const DEMO_PASSWORD = 'Password123!'

const DEMO_ADMIN = {
  name: 'César David Beltrán Loredo',
  email: 'cesar.beltran@controlfinanciero.local',
}

const DEMO_MEMBERS = [
  { number: '0001', name: 'Paola García Félix', email: 'paola.garcia@controlfinanciero.local' },
  { number: '0002', name: 'Omar Del Angel Villa', email: 'omar.delangel@controlfinanciero.local' },
  { number: '0003', name: 'Raymundo Sánchez Alcalde', email: 'raymundo.sanchez@controlfinanciero.local' },
  { number: '0004', name: 'Tomas Cázarez Corrales', email: 'tomas.cazarez@controlfinanciero.local' },
  { number: '0005', name: 'Emmanuel Santos Luna', email: 'emmanuel.santos@controlfinanciero.local' },
  { number: '0006', name: 'Mariana Bernal Gaxiola', email: 'mariana.bernal@controlfinanciero.local' },
  { number: '0007', name: 'Noe Nicolas Luque Graciano', email: 'noe.luque@controlfinanciero.local' },
  { number: '0008', name: 'Rosa Sarahí López Domínguez', email: 'rosa.lopez@controlfinanciero.local' },
]

export default function Login() {
  const { login } = useSession()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [memberMenuOpen, setMemberMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!memberMenuOpen) return
    const onPointerDown = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMemberMenuOpen(false)
      }
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setMemberMenuOpen(false)
    }
    document.addEventListener('mousedown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('mousedown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [memberMenuOpen])

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    if (!email.trim() || !password) {
      setError('Ingresa tu correo electrónico y contraseña.')
      return
    }
    setSubmitting(true)
    try {
      await login(email.trim(), password)
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message)
      } else {
        setError('No se pudo conectar con el servidor.')
      }
    } finally {
      setSubmitting(false)
    }
  }

  const fillCredentials = (targetEmail: string) => {
    setEmail(targetEmail)
    setPassword(DEMO_PASSWORD)
    setError(null)
    setMemberMenuOpen(false)
  }

  return (
    <div className="flex min-h-dvh flex-col">
      <header className="flex items-center justify-between px-4 py-4 sm:px-8">
        <div className="flex items-center gap-3">
          <span className="grid size-9 place-items-center rounded-lg bg-primary text-sm font-semibold text-on-primary">AC</span>
          <span>
            <span className="block text-sm font-semibold">Asociación Civil</span>
            <span className="block text-xs text-fg-muted">Control financiero</span>
          </span>
        </div>
        <ThemeToggle />
      </header>

      <main className="flex flex-1 items-center justify-center px-4 py-8">
        <div className="w-full max-w-md">
          <div className="rounded-xl border border-line bg-surface p-6 shadow-xs sm:p-8">
            <h1 className="text-center text-2xl font-semibold tracking-tight">Iniciar sesión</h1>
            <p className="mt-1.5 text-center text-sm text-fg-muted">
              Ingresa con tu correo electrónico y contraseña.
            </p>

            <form onSubmit={handleSubmit} className="mt-6 space-y-4">
              <TextField
                label="Correo electrónico"
                type="email"
                autoComplete="email"
                placeholder="nombre@controlfinanciero.local"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                disabled={submitting}
                required
              />

              <div className="relative">
                <TextField
                  label="Contraseña"
                  type={showPassword ? 'text' : 'password'}
                  autoComplete="current-password"
                  placeholder="••••••••"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  disabled={submitting}
                  className="pr-10"
                  required
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((v) => !v)}
                  aria-label={showPassword ? 'Ocultar contraseña' : 'Mostrar contraseña'}
                  className="absolute right-2.5 bottom-2 grid size-6 place-items-center rounded text-fg-muted hover:text-fg"
                >
                  {showPassword ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
                </button>
              </div>

              {error && (
                <div role="alert" className="flex items-start gap-2 rounded-md bg-danger-bg px-3 py-2.5 text-xs font-medium text-danger-fg">
                  <AlertCircle className="mt-0.5 size-4 shrink-0" aria-hidden />
                  <span>{error}</span>
                </div>
              )}

              <Button type="submit" className="w-full" disabled={submitting}>
                {submitting ? 'Iniciando sesión...' : 'Iniciar sesión'}
              </Button>
            </form>
          </div>

          <div className="mt-6 space-y-2.5">
            <p className="text-center text-xs text-fg-muted">Autocompletar credenciales de acceso</p>
            <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
              <button
                type="button"
                onClick={() => fillCredentials(DEMO_ADMIN.email)}
                className="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-line/70 bg-surface/50 px-3 text-xs font-medium text-fg/75 backdrop-blur-xs transition hover:border-line hover:bg-surface/85 hover:text-fg"
              >
                <ShieldCheck className="size-4 shrink-0 text-primary/80" aria-hidden />
                <span>Cuenta de administrador</span>
              </button>

              <div ref={menuRef} className="relative">
                <button
                  type="button"
                  aria-haspopup="menu"
                  aria-expanded={memberMenuOpen}
                  onClick={() => setMemberMenuOpen((v) => !v)}
                  className={cx(
                    'inline-flex h-10 w-full items-center justify-center gap-2 rounded-lg border border-line/70 bg-surface/50 px-3 text-xs font-medium text-fg/75 backdrop-blur-xs transition hover:border-line hover:bg-surface/85 hover:text-fg',
                    memberMenuOpen && 'border-line bg-surface/90 text-fg',
                  )}
                >
                  <UserRound className="size-4 shrink-0 text-fg-muted" aria-hidden />
                  <span>Cuenta de miembro</span>
                  <ChevronDown className={cx('size-3.5 shrink-0 transition-transform', memberMenuOpen && 'rotate-180')} aria-hidden />
                </button>

                {memberMenuOpen && (
                  <div
                    role="menu"
                    aria-label="Seleccionar miembro"
                    className="absolute right-0 bottom-full left-0 z-20 mb-2 max-h-64 overflow-y-auto rounded-lg border border-line bg-surface p-1 shadow-lg sm:left-auto sm:min-w-64"
                  >
                    {DEMO_MEMBERS.map((m) => (
                      <button
                        key={m.email}
                        type="button"
                        role="menuitem"
                        onClick={() => fillCredentials(m.email)}
                        className="flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-2 text-left text-xs text-fg hover:bg-surface-muted"
                      >
                        <span className="truncate font-medium">{m.name}</span>
                        <span className="shrink-0 font-mono text-[11px] text-fg-muted">{m.number}</span>
                      </button>
                    ))}
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>
  )
}
