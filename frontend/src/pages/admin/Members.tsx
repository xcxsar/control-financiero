import { FileText, Plus, Search, TrendingUp, Users } from 'lucide-react'
import { useMemo, useState, type FormEvent } from 'react'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { Card, PageHeader } from '../../components/ui/Card'
import { DataTable, MobileRow } from '../../components/ui/DataTable'
import { MoneyField, Segmented, SelectField, TextField } from '../../components/ui/Field'
import { Kpi, KpiGrid } from '../../components/ui/Kpi'
import { Modal } from '../../components/ui/Modal'
import { balancesByMember } from '../../domain/ledger'
import type { Member } from '../../domain/types'
import { centsToInput, cx, fmtDate, fmtMoney, normalize, parseMoney } from '../../lib/format'
import { Link } from '../../lib/router'
import { useAdminFinance } from '../../store/access'
import { useToast } from '../../store/toast'

function MemberForm({ member, onDone }: { member?: Member; onDone: () => void }) {
  const { addMember, updateMember } = useAdminFinance()
  const toast = useToast()
  const [name, setName] = useState(member?.name ?? '')
  const [email, setEmail] = useState(member?.email ?? '')
  const [password, setPassword] = useState('')
  const [fee, setFee] = useState(member ? centsToInput(member.monthlyFee) : '650.00')
  const [active, setActive] = useState<'si' | 'no'>(member?.active === false ? 'no' : 'si')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const cents = parseMoney(fee)
    if (cents === null) return setError('La cuota no es un monto válido.')
    setSubmitting(true)
    setError(null)
    try {
      const r = member
        ? await updateMember(member.id, { monthlyFee: cents, active: active === 'si' })
        : await addMember({ name, email, monthlyFee: cents, password: password || undefined })
      if (!r.ok) return setError(r.error)
      toast(r.message)
      onDone()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={submit} className="space-y-4" noValidate>
      {member ? (
        <div className="rounded-md bg-surface-muted p-3 text-sm">
          <p className="font-medium">{member.number} · {member.name}</p>
          <p className="text-xs text-fg-muted">{member.email}</p>
        </div>
      ) : (
        <>
          <TextField label="Nombre completo" value={name} onChange={(e) => setName(e.target.value)} autoComplete="off" required />
          <TextField label="Correo electrónico" type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="off" required />
          <TextField
            label="Contraseña inicial (opcional)"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="Mínimo 8 caracteres (letras, números y símbolo)"
            autoComplete="new-password"
          />
        </>
      )}
      <MoneyField label="Cuota mensual ordinaria" value={fee} onChange={(e) => setFee(e.target.value)} hint="Se usará al generar las cuotas de cada periodo." />
      {member && (
        <Segmented label="Estatus" value={active} onChange={setActive} options={[{ value: 'si', label: 'Activo' }, { value: 'no', label: 'Inactivo' }]} />
      )}
      {error && <p className="text-sm font-medium text-danger-fg" role="alert">{error}</p>}
      <div className="flex flex-col-reverse gap-2 pt-2 sm:flex-row sm:justify-end">
        <Button variant="secondary" onClick={onDone} disabled={submitting}>Cancelar</Button>
        <Button type="submit" disabled={submitting}>
          {submitting ? 'Guardando…' : member ? 'Guardar cambios' : 'Registrar miembro'}
        </Button>
      </div>
    </form>
  )
}

export default function Members() {
  const { data, chargeViews } = useAdminFinance()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('todos')
  const [debt, setDebt] = useState('todas')
  const [editing, setEditing] = useState<Member | 'new' | null>(null)

  const balances = useMemo(() => balancesByMember(chargeViews), [chargeViews])
  const rows = data.members
    .filter((m) => {
      const s = normalize(q)
      if (s && !normalize(`${m.number} ${m.name} ${m.email}`).includes(s)) return false
      if (status !== 'todos' && (status === 'activo') !== m.active) return false
      const b = balances.get(m.id) ?? 0
      if (debt === 'adeudo' && b <= 0) return false
      if (debt === 'corriente' && b > 0) return false
      return true
    })
    .sort((a, b) => a.number.localeCompare(b.number))

  const active = data.members.filter((m) => m.active)
  const withDebt = data.members.filter((m) => (balances.get(m.id) ?? 0) > 0).length
  const upToDate = active.filter((m) => (balances.get(m.id) ?? 0) <= 0).length

  const actions = (m: Member) => (
    <div className="flex gap-4 whitespace-nowrap">
      <Link to={`/admin/miembros/${m.id}`} className="text-sm font-medium text-primary hover:underline">Estado de cuenta</Link>
      <button type="button" onClick={() => setEditing(m)} className="text-sm font-medium text-primary hover:underline">Editar</button>
    </div>
  )
  const debtCell = (m: Member) => {
    const b = balances.get(m.id) ?? 0
    return <span className={cx(b > 0 ? 'font-semibold text-pending-fg' : 'text-fg-muted')}>{fmtMoney(b)}</span>
  }

  return (
    <>
      <PageHeader
        title="Padrón de miembros"
        description={`${data.members.length} socios registrados · ${active.length} activos`}
        actions={<Button icon={Plus} onClick={() => setEditing('new')} className="w-full sm:w-auto">Nuevo miembro</Button>}
      />
      <KpiGrid>
        <Kpi icon={Users} label="Miembros activos" value={String(active.length)} note={`${data.members.length - active.length} inactivos`} />
        <Kpi icon={FileText} label="Cuota mensual estándar" value={fmtMoney(65000)} note="Se puede ajustar por miembro" />
        <Kpi tone="alert" icon={FileText} label="Miembros con adeudo" value={String(withDebt)} note="Saldo pendiente o parcial" />
        <Kpi tone="income" icon={TrendingUp} label="Al corriente" value={String(upToDate)} note={`${active.length ? Math.round((upToDate / active.length) * 100) : 0}% del padrón activo`} />
      </KpiGrid>

      <Card>
        <div className="mb-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-[1fr_200px_200px]">
          <div className="relative sm:col-span-2 lg:col-span-1">
            <TextField label="Buscar" placeholder="Nombre, número de socio o correo" value={q} onChange={(e) => setQ(e.target.value)} className="pl-9" />
            <Search className="pointer-events-none absolute bottom-3 left-3 size-4 text-fg-muted" aria-hidden />
          </div>
          <SelectField label="Estatus" value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="todos">Todos</option>
            <option value="activo">Activos</option>
            <option value="inactivo">Inactivos</option>
          </SelectField>
          <SelectField label="Situación de pago" value={debt} onChange={(e) => setDebt(e.target.value)}>
            <option value="todas">Todas</option>
            <option value="adeudo">Con adeudo</option>
            <option value="corriente">Al corriente</option>
          </SelectField>
        </div>
        <DataTable
          rows={rows}
          rowKey={(m) => m.id}
          empty="Ningún miembro coincide con los filtros."
          columns={[
            { key: 'n', header: 'No. socio', render: (m) => <span className="tabular-nums">{m.number}</span> },
            {
              key: 'name', header: 'Nombre',
              render: (m) => (
                <div className="min-w-0">
                  <p className="font-medium">{m.name}</p>
                  <p className="text-xs text-fg-muted xl:hidden">{m.email}</p>
                </div>
              ),
            },
            { key: 'email', header: 'Correo electrónico', render: (m) => <span className="text-fg-muted">{m.email}</span>, className: 'hidden xl:table-cell' },
            { key: 'join', header: 'Alta', render: (m) => fmtDate(m.joinedAt), className: 'hidden xl:table-cell' },
            { key: 'fee', header: 'Cuota', align: 'right', render: (m) => fmtMoney(m.monthlyFee), className: 'hidden lg:table-cell' },
            { key: 'debt', header: 'Adeudo', align: 'right', render: debtCell },
            { key: 'st', header: 'Estatus', render: (m) => <Badge kind={m.active ? 'Activo' : 'Inactivo'} /> },
            { key: 'act', header: 'Acciones', render: actions },
          ]}
          mobile={(m) => (
            <div className="space-y-3">
              <div className="flex items-start gap-3">
                <div className="min-w-0 flex-1">
                  <p className="font-medium">{m.name}</p>
                  <p className="truncate text-xs text-fg-muted">{m.number} · {m.email}</p>
                </div>
                <Badge kind={m.active ? 'Activo' : 'Inactivo'} />
              </div>
              <MobileRow label="Cuota mensual">{fmtMoney(m.monthlyFee)}</MobileRow>
              <MobileRow label="Adeudo">{debtCell(m)}</MobileRow>
              <div className="border-t border-line pt-3">{actions(m)}</div>
            </div>
          )}
        />
        <p className="mt-4 text-xs text-fg-muted">Mostrando {rows.length} de {data.members.length} miembros</p>
      </Card>

      <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing === 'new' ? 'Nuevo miembro' : 'Editar miembro'}>
        {editing !== null && <MemberForm key={editing === 'new' ? 'new' : editing.id} member={editing === 'new' ? undefined : editing} onDone={() => setEditing(null)} />}
      </Modal>
    </>
  )
}
