import { CheckCircle2, Lock, Search, Wallet, XCircle } from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { Card, EmptyState, Note } from '../../components/ui/Card'
import { DataTable } from '../../components/ui/DataTable'
import { MoneyField, SelectField, TextField } from '../../components/ui/Field'
import { statusOf } from '../../domain/ledger'
import { PAYMENT_METHODS, type PaymentMethod } from '../../domain/types'
import { centsToInput, cx, fmtDate, fmtDateTime, fmtMoney, fmtTime, normalize, parseMoney } from '../../lib/format'
import { useAdminFinance } from '../../store/access'
import { useToast } from '../../store/toast'

function PaymentForm() {
  const { data, chargeViews, registerPayment } = useAdminFinance()
  const toast = useToast()
  const [memberId, setMemberId] = useState('')
  const [chargeId, setChargeId] = useState<string | null>(null)
  const [amount, setAmount] = useState('')
  const [method, setMethod] = useState<PaymentMethod>('Transferencia')
  const [reference, setReference] = useState('')
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (!memberId && data.members.length > 0) {
      setMemberId(data.members[0].id)
    }
  }, [memberId, data.members])

  const open = chargeViews.filter((v) => v.memberId === memberId && v.balance > 0).sort((a, b) => a.dueDate.localeCompare(b.dueDate))
  const selected = open.find((v) => v.id === chargeId) ?? open[0]
  const previous = selected ? data.payments.filter((p) => p.chargeId === selected.id) : []

  const cents = amount ? parseMoney(amount) : null
  const amountError =
    !amount ? null
    : cents === null ? 'Monto inválido (usa hasta 2 decimales).'
    : cents <= 0 ? 'El monto debe ser mayor a cero.'
    : selected && cents > selected.balance ? `Excede el saldo insoluto del cargo (${fmtMoney(selected.balance)}).`
    : null
  const valid = !!selected && cents !== null && cents > 0 && !amountError
  const after = valid ? selected.balance - cents : null

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (!selected || cents === null) return setSubmitError('Selecciona un cargo y captura el monto.')
    setSubmitting(true)
    setSubmitError(null)
    try {
      const r = await registerPayment({
        memberId: Number(memberId),
        chargeId: Number(selected.id),
        amount: cents,
        method,
        reference,
      })
      if (!r.ok) return setSubmitError(r.error)
      setAmount('')
      setReference('')
      toast(r.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Card title="Registrar abono" description="Liquida un cargo en una sola exhibición o en parcialidades">
      <form onSubmit={submit} className="space-y-4" noValidate>
        <SelectField
          label="Miembro"
          value={memberId}
          onChange={(e) => {
            setMemberId(e.target.value)
            setChargeId(null)
            setAmount('')
          }}
        >
          {data.members.length === 0 && <option value="">Sin miembros registrados</option>}
          {data.members.map((m) => <option key={m.id} value={m.id}>{m.number} · {m.name}</option>)}
        </SelectField>

        <fieldset className="min-w-0 space-y-2">
          <legend className="mb-1.5 text-xs font-medium">Cargo a abonar</legend>
          {open.length === 0 ? (
            <EmptyState>Este miembro no tiene cargos con saldo pendiente.</EmptyState>
          ) : (
            open.map((v) => {
              const on = v.id === selected?.id
              return (
                <label
                  key={v.id}
                  className={cx(
                    'flex cursor-pointer items-center gap-3 rounded-md border p-3 transition-colors',
                    on ? 'border-primary bg-primary-subtle ring-1 ring-primary' : 'border-line bg-surface hover:bg-surface-muted',
                  )}
                >
                  <input type="radio" name="charge" className="size-4 accent-[var(--primary)]" checked={on} onChange={() => { setChargeId(v.id); setAmount('') }} />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-medium">{v.concept}</span>
                    <span className="block text-xs text-fg-muted">{v.folio} · vence {fmtDate(v.dueDate)}</span>
                  </span>
                  <span className="flex flex-col items-end gap-1">
                    <span className="text-sm font-semibold tabular-nums">{fmtMoney(v.balance)}</span>
                    <Badge kind={v.status} />
                  </span>
                </label>
              )
            })
          )}
        </fieldset>

        {selected && (
          <>
            <div className="space-y-2.5 rounded-md bg-surface-muted p-3.5">
              <dl className="grid grid-cols-3 gap-2">
                <div><dt className="text-xs text-fg-muted">Monto original</dt><dd className="font-semibold tabular-nums">{fmtMoney(selected.amount)}</dd></div>
                <div><dt className="text-xs text-fg-muted">Abonado</dt><dd className="font-semibold text-paid-fg tabular-nums">{fmtMoney(selected.paid)}</dd></div>
                <div><dt className="text-xs text-fg-muted">Saldo insoluto</dt><dd className="font-semibold text-pending-fg tabular-nums">{fmtMoney(selected.balance)}</dd></div>
              </dl>
              {previous.map((p) => (
                <p key={p.id} className="text-xs text-fg-muted">
                  Abono previo: {fmtDate(p.createdAt)} {fmtTime(p.createdAt)} · {fmtMoney(p.amount)} · {p.method} · {p.reference}
                </p>
              ))}
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <MoneyField
                label="Monto del abono"
                placeholder="0.00"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                error={amountError}
                hint={
                  <button type="button" className="font-medium text-primary hover:underline" onClick={() => setAmount(centsToInput(selected.balance))}>
                    Liquidar total ({fmtMoney(selected.balance)})
                  </button>
                }
              />
              <SelectField label="Método de pago" value={method} onChange={(e) => setMethod(e.target.value as PaymentMethod)}>
                {PAYMENT_METHODS.map((m) => <option key={m}>{m}</option>)}
              </SelectField>
            </div>
            {valid && (
              <p className="flex items-center gap-1.5 text-xs font-medium text-paid-fg">
                <CheckCircle2 className="size-3.5" /> Monto válido · no excede el saldo insoluto ({fmtMoney(selected.balance)})
              </p>
            )}
            <TextField
              label={method === 'Efectivo' ? 'Referencia (opcional)' : 'Referencia'}
              placeholder={method === 'Transferencia' ? 'SPEI 0000000' : method === 'Tarjeta' ? 'Aut. 000000' : 'Caja 01'}
              value={reference}
              onChange={(e) => setReference(e.target.value)}
            />
            <p className="text-xs text-fg-muted">La fecha y hora exactas se registran automáticamente al guardar.</p>

            {after !== null && (
              <div className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md bg-partial-bg px-3.5 py-3">
                <span className="flex-1 text-sm font-medium">Después del abono: saldo {fmtMoney(after)}</span>
                <span className="text-xs text-fg-muted">Estatus</span>
                <Badge kind={statusOf(selected.amount, selected.paid + (cents ?? 0))} />
              </div>
            )}
          </>
        )}
        {submitError && (
          <p className="flex items-center gap-1.5 text-sm font-medium text-danger-fg" role="alert">
            <XCircle className="size-4" /> {submitError}
          </p>
        )}
        <Button type="submit" icon={Wallet} className="w-full" disabled={!valid || submitting}>
          {submitting ? 'Registrando…' : 'Registrar abono'}
        </Button>
      </form>
    </Card>
  )
}

function History() {
  const { data } = useAdminFinance()
  const [q, setQ] = useState('')
  const [method, setMethod] = useState('todos')
  const members = new Map(data.members.map((m) => [m.id, m]))
  const charges = new Map(data.charges.map((c) => [c.id, c]))
  const rows = [...data.payments]
    .filter((p) => {
      if (method !== 'todos' && p.method !== method) return false
      const m = members.get(p.memberId)
      const s = normalize(q)
      return !s || normalize(`${p.receipt} ${p.reference} ${m?.number} ${m?.name} ${charges.get(p.chargeId)?.concept}`).includes(s)
    })
    .sort((a, b) => b.createdAt.localeCompare(a.createdAt))
  const shown = rows.slice(0, 25)

  return (
    <Card title="Historial de abonos" description="Cada parcialidad queda registrada con fecha y hora exactas" actions={<Badge kind="Solo lectura" />} className="min-w-0">
      <div className="space-y-4">
        <Note tone="neutral" icon={Lock} title="Registro inmutable">
          Los abonos registrados no se pueden editar ni eliminar. Si hay un error, se registra un movimiento de ajuste con su propia referencia.
        </Note>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_180px]">
          <div className="relative">
            <TextField label="Buscar" placeholder="Miembro, recibo o referencia" value={q} onChange={(e) => setQ(e.target.value)} className="pl-9" />
            <Search className="pointer-events-none absolute bottom-3 left-3 size-4 text-fg-muted" aria-hidden />
          </div>
          <SelectField label="Método" value={method} onChange={(e) => setMethod(e.target.value)}>
            <option value="todos">Todos</option>
            {PAYMENT_METHODS.map((m) => <option key={m}>{m}</option>)}
          </SelectField>
        </div>
        <DataTable
          rows={shown}
          rowKey={(p) => p.id}
          empty="Sin abonos con estos filtros."
          columns={[
            { key: 'at', header: 'Fecha y hora', render: (p) => <div><p>{fmtDate(p.createdAt)}</p><p className="text-xs text-fg-muted tabular-nums">{fmtTime(p.createdAt)}</p></div> },
            {
              key: 'c', header: 'Cargo · Miembro',
              render: (p) => (
                <div className="min-w-0">
                  <p className="font-medium">{charges.get(p.chargeId)?.concept} · {p.receipt}</p>
                  <p className="text-xs text-fg-muted">{members.get(p.memberId)?.number} {members.get(p.memberId)?.name}</p>
                </div>
              ),
            },
            { key: 'm', header: 'Método · Ref.', render: (p) => <div><p>{p.method}</p><p className="text-xs text-fg-muted">{p.reference}</p></div>, className: 'hidden xl:table-cell' },
            { key: 'a', header: 'Monto', align: 'right', render: (p) => <span className="font-semibold text-paid-fg">{fmtMoney(p.amount)}</span> },
          ]}
          mobile={(p) => (
            <div className="flex items-start gap-3">
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{members.get(p.memberId)?.name}</p>
                <p className="truncate text-xs text-fg-muted">{charges.get(p.chargeId)?.concept} · {p.receipt}</p>
                <p className="mt-1 text-xs text-fg-muted">{fmtDateTime(p.createdAt)} · {p.method} · {p.reference}</p>
              </div>
              <span className="text-sm font-semibold text-paid-fg tabular-nums">{fmtMoney(p.amount)}</span>
            </div>
          )}
        />
        <p className="text-xs text-fg-muted">Mostrando {shown.length} de {rows.length} abonos</p>
      </div>
    </Card>
  )
}

export default function Payments() {
  return (
    <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[400px_1fr] xl:grid-cols-[440px_1fr]">
      <PaymentForm />
      <History />
    </div>
  )
}
