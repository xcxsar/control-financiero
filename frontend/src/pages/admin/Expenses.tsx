import { Receipt, Search, TrendingDown, Wallet } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Button } from '../../components/ui/Button'
import { Card, Note } from '../../components/ui/Card'
import { DataTable } from '../../components/ui/DataTable'
import { MoneyField, SelectField, TextField } from '../../components/ui/Field'
import { Kpi, KpiGrid } from '../../components/ui/Kpi'
import { sum } from '../../domain/ledger'
import { EXPENSE_CATEGORIES, PAYMENT_METHODS, type PaymentMethod } from '../../domain/types'
import { fmtDate, fmtMoney, localDateKey, monthKey, normalize, parseMoney, periodLabel, periodShort } from '../../lib/format'
import { useAdminFinance } from '../../store/access'
import { useToast } from '../../store/toast'

function ExpenseForm() {
  const { globalBalance, registerExpense } = useAdminFinance()
  const toast = useToast()
  const [concept, setConcept] = useState('')
  const [category, setCategory] = useState<string>(EXPENSE_CATEGORIES[1])
  const [date, setDate] = useState(localDateKey())
  const [amount, setAmount] = useState('')
  const [folio, setFolio] = useState('')
  const [method, setMethod] = useState<PaymentMethod>('Transferencia')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const { available } = globalBalance
  const cents = amount ? parseMoney(amount) : null
  const amountError = amount && cents === null ? 'Monto inválido.' : cents !== null && cents > available ? 'Excede el fondo disponible.' : null

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (cents === null) return setError('Captura un monto válido.')
    setSubmitting(true)
    setError(null)
    try {
      const r = await registerExpense({ concept, category, date, amount: cents, folio, method })
      if (!r.ok) return setError(r.error)
      setConcept('')
      setAmount('')
      setFolio('')
      toast(r.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Card title="Registrar egreso" description="Toda salida de dinero se descuenta de inmediato del fondo">
      <form onSubmit={submit} className="space-y-4" noValidate>
        <TextField label="Concepto" placeholder="p. ej. Pago de energía eléctrica (CFE)" value={concept} onChange={(e) => setConcept(e.target.value)} />
        <div className="grid grid-cols-2 gap-3">
          <SelectField label="Categoría" value={category} onChange={(e) => setCategory(e.target.value)}>
            {EXPENSE_CATEGORIES.map((c) => <option key={c}>{c}</option>)}
          </SelectField>
          <TextField label="Fecha" type="date" max={localDateKey()} value={date} onChange={(e) => setDate(e.target.value)} />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <MoneyField label="Monto" placeholder="0.00" value={amount} onChange={(e) => setAmount(e.target.value)} error={amountError} />
          <TextField label="Folio / comprobante" placeholder="FAC-A 0000" value={folio} onChange={(e) => setFolio(e.target.value)} />
        </div>
        <SelectField label="Forma de pago" value={method} onChange={(e) => setMethod(e.target.value as PaymentMethod)}>
          {PAYMENT_METHODS.map((m) => <option key={m}>{m}</option>)}
        </SelectField>
        <Note tone="danger" icon={TrendingDown} title="Efecto en el saldo acumulado">
          Fondo disponible: {fmtMoney(available)}
          {cents !== null && !amountError && <> → <b>{fmtMoney(available - cents)}</b> después de registrar este egreso.</>}
        </Note>
        {error && <p className="text-sm font-medium text-danger-fg" role="alert">{error}</p>}
        <Button type="submit" icon={Receipt} className="w-full" disabled={submitting}>
          {submitting ? 'Registrando…' : 'Registrar egreso'}
        </Button>
      </form>
    </Card>
  )
}

export default function Expenses() {
  const { data, globalBalance } = useAdminFinance()
  const [q, setQ] = useState('')
  const [category, setCategory] = useState('todas')
  const [month, setMonth] = useState(monthKey())
  const now = monthKey()
  const year = now.slice(0, 4)
  const months = [...new Set([now, ...data.expenses.map((e) => e.date.slice(0, 7))])].sort().reverse()

  const rows = data.expenses
    .filter((e) => {
      if (month !== 'todos' && !e.date.startsWith(month)) return false
      if (category !== 'todas' && e.category !== category) return false
      const s = normalize(q)
      return !s || normalize(`${e.concept} ${e.folio}`).includes(s)
    })
    .sort((a, b) => (b.date + b.createdAt).localeCompare(a.date + a.createdAt))
  const monthTotal = data.expenses.filter((e) => e.date.startsWith(now))
  const yearTotal = sum(data.expenses.filter((e) => e.date.startsWith(year)).map((e) => e.amount))

  return (
    <>
      <KpiGrid cols={3}>
        <Kpi tone="expense" icon={TrendingDown} label={`Egresos de ${periodLabel(now).split(' ')[0].toLowerCase()}`} value={fmtMoney(sum(monthTotal.map((e) => e.amount)))} note={`${monthTotal.length} movimientos`} />
        <Kpi tone="expense" icon={Receipt} label={`Egresos ${year}`} value={fmtMoney(yearTotal)} note="Enero a la fecha" />
        <Kpi icon={Wallet} label="Saldo neto disponible" value={fmtMoney(globalBalance.available)} note="Ya descontados todos los egresos" />
      </KpiGrid>
      <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[380px_1fr] xl:grid-cols-[400px_1fr]">
        <ExpenseForm />
        <Card title="Egresos registrados" description={`${rows.length} egresos · ${fmtMoney(sum(rows.map((r) => r.amount)))}`} className="min-w-0">
          <div className="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-[1fr_160px_160px]">
            <div className="relative col-span-2 sm:col-span-1">
              <TextField label="Buscar" placeholder="Concepto o folio" value={q} onChange={(e) => setQ(e.target.value)} className="pl-9" />
              <Search className="pointer-events-none absolute bottom-3 left-3 size-4 text-fg-muted" aria-hidden />
            </div>
            <SelectField label="Categoría" value={category} onChange={(e) => setCategory(e.target.value)}>
              <option value="todas">Todas</option>
              {EXPENSE_CATEGORIES.map((c) => <option key={c}>{c}</option>)}
            </SelectField>
            <SelectField label="Mes" value={month} onChange={(e) => setMonth(e.target.value)}>
              <option value="todos">Todos</option>
              {months.map((m) => <option key={m} value={m}>{periodShort(m)}</option>)}
            </SelectField>
          </div>
          <DataTable
            rows={rows}
            rowKey={(e) => e.id}
            empty="No hay egresos con estos filtros."
            columns={[
              { key: 'd', header: 'Fecha', render: (e) => <span className="whitespace-nowrap">{fmtDate(e.date)}</span> },
              { key: 'f', header: 'Folio', render: (e) => <span className="whitespace-nowrap">{e.folio}</span>, className: 'hidden xl:table-cell' },
              { key: 'c', header: 'Concepto · Categoría', render: (e) => <div><p className="font-medium">{e.concept}</p><p className="text-xs text-fg-muted">{e.category} · {e.method}</p></div> },
              { key: 'a', header: 'Monto', align: 'right', render: (e) => <span className="font-semibold whitespace-nowrap text-danger-fg">−{fmtMoney(e.amount)}</span> },
            ]}
            mobile={(e) => (
              <div className="flex items-start gap-3">
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium">{e.concept}</p>
                  <p className="text-xs text-fg-muted">{e.category} · {e.folio}</p>
                  <p className="mt-1 text-xs text-fg-muted">{fmtDate(e.date)} · {e.method}</p>
                </div>
                <span className="text-sm font-semibold text-danger-fg tabular-nums">−{fmtMoney(e.amount)}</span>
              </div>
            )}
          />
        </Card>
      </div>
    </>
  )
}
