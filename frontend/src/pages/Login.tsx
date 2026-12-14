import { RotateCcw, ShieldCheck, UserRound } from 'lucide-react'
import { useState } from 'react'
import { ThemeToggle } from '../components/ThemeToggle'
import { Button } from '../components/ui/Button'
import { SelectField } from '../components/ui/Field'
import { useFinanceStore } from '../store/finance'
import { useSession } from '../store/session'
import { useToast } from '../store/toast'

export default function Login() {
  const { login } = useSession()
  const { data, resetDemo } = useFinanceStore()
  const toast = useToast()
  const [memberId, setMemberId] = useState('m04')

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
        <div className="w-full max-w-3xl">
          <h1 className="text-center text-2xl font-semibold tracking-tight sm:text-3xl">Entrar al sistema</h1>
          <p className="mx-auto mt-2 max-w-lg text-center text-sm text-fg-muted">
            Prototipo navegable. Elige un perfil para ver la interfaz con los permisos de ese rol.
          </p>

          <div className="mt-8 grid gap-4 md:grid-cols-2">
            <section className="flex flex-col rounded-xl border border-line bg-surface p-6">
              <span className="grid size-10 place-items-center rounded-lg bg-primary-subtle text-primary"><ShieldCheck className="size-5" /></span>
              <h2 className="mt-4 font-semibold">Administrador del sitio</h2>
              <p className="mt-1 flex-1 text-sm text-fg-muted">
                Privilegios totales: miembros, cargos, abonos, egresos, cortes de caja y balance global.
              </p>
              <Button className="mt-6 w-full" onClick={() => login({ role: 'admin', name: 'Mariana González' })}>Entrar como administrador</Button>
            </section>

            <section className="flex flex-col rounded-xl border border-line bg-surface p-6">
              <span className="grid size-10 place-items-center rounded-lg bg-neutral-bg text-neutral-fg"><UserRound className="size-5" /></span>
              <h2 className="mt-4 font-semibold">Miembro (socio)</h2>
              <p className="mt-1 text-sm text-fg-muted">Solo lectura de su propia información financiera.</p>
              <div className="mt-4 flex-1">
                <SelectField label="Entrar como" value={memberId} onChange={(e) => setMemberId(e.target.value)}>
                  {data.members.map((m) => <option key={m.id} value={m.id}>{m.number} · {m.name}</option>)}
                </SelectField>
              </div>
              <Button variant="secondary" className="mt-6 w-full" onClick={() => login({ role: 'member', memberId })}>Entrar como miembro</Button>
            </section>
          </div>

          <div className="mt-8 flex flex-col items-center gap-2 text-xs text-fg-muted">
            <p>Los datos de demostración se guardan solo en este navegador.</p>
            <button
              type="button"
              className="inline-flex items-center gap-1.5 font-medium text-primary hover:underline"
              onClick={() => {
                resetDemo()
                toast('Datos de demostración restablecidos.')
              }}
            >
              <RotateCcw className="size-3.5" /> Restablecer datos de demostración
            </button>
          </div>
        </div>
      </main>
    </div>
  )
}
