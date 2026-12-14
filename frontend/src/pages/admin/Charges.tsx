import { FilePlus2, FileText, Plus, Search } from 'lucide-react'
import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { Card, Note } from '../../components/ui/Card'
import { DataTable, MobileRow } from '../../components/ui/DataTable'
import { MoneyField, Segmented, SelectField, TextField } from '../../components/ui/Field'
import type { ChargeView } from '../../domain/ledger'
import { EXTRA_CATEGORIES } from '../../domain/types'
import { ApiError, decimalToCents, financeApi, type ApiMonthlyPreview } from '../../lib/api'
import { addMonths, cx, fmtDate, fmtMoney, localDateKey, monthKey, normalize, parseMoney, periodLabel, periodShort } from '../../lib/format'
import { useAdminFinance } from '../../store/access'
import { useToast } from '../../store/toast'

function MonthlyForm() {
  const { data, generateMonthly } = useAdminFinance()
  const toast = useToast()
  const now = monthKey()
  const [period, setPeriod] = useState(now)
  const [due, setDue] = useState(`${now}-10`)
  const [submitting, setSubmitting] = useState(false)
  const [preview, setPreview] = useState<ApiMonthlyPreview | null>(null)
  const [previewLoading, setPreviewLoading] = useState(true)
  const [previewError, setPreviewError] = useState<string | null>(null)

  useEffect(() => {
    let active = true
    setPreviewLoading(true)
    setPreviewError(null)
    financeApi
      .previewMonthlyCharges(period)
      .then((p) => {
        if (active) setPreview(p)
      })
      .catch((err) => {
        if (!active) return
        setPreview(null)
        setPreviewError(err instanceof ApiError ? err.message : 'No se pudo calcular la vista previa.')
      })
      .finally(() => {
        if (active) setPreviewLoading(false)
      })
    return () => {
      active = false
    }
  }, [period, data.charges])

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setSubmitting(true)
    try {
      const r = await generateMonthly(period, due)
      toast(r.ok ? r.message : r.error, r.ok ? 'success' : 'error')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Card title="Generar cuotas mensuales" description="Crea un cargo ordinario por miembro activo para el periodo">
      <form onSubmit={submit} className="space-y-4">
        <SelectField
          label="Periodo (mes/año)"
          value={period}
          onChange={(e) => {
            setPeriod(e.target.value)
            setDue(`${e.target.value}-10`)
          }}
        >
          {[-2, -1, 0, 1, 2].map((d) => {
            const p = addMonths(now, d)
            return <option key={p} value={p}>{periodLabel(p)}</option>
          })}
        </SelectField>
        <TextField label="Fecha de vencimiento" type="date" value={due} onChange={(e) => setDue(e.target.value)} />
        <Note icon={FileText} title="Vista previa">
          {previewLoading ? (
            <>Calculando la vista previa con el servidor…</>
          ) : previewError ? (
            <span className="text-danger-fg">{previewError}</span>
          ) : preview && preview.targets_count > 0 ? (
            <>
              Se generarán <b>{preview.targets_count}</b> cargos por <b>{fmtMoney(decimalToCents(preview.total_amount))}</b> usando la cuota asignada a cada miembro.
              {preview.skipped_count > 0 && ` Se omiten ${preview.skipped_count} miembros que ya tienen cuota de este periodo.`}
            </>
          ) : (
            <>Todos los miembros activos ya tienen cuota de {periodLabel(period).toLowerCase()}.</>
          )}
        </Note>
        <Button type="submit" icon={FilePlus2} className="w-full" disabled={submitting || previewLoading || !preview || preview.targets_count === 0}>
          {submitting ? 'Generando…' : `Generar cuotas de ${periodLabel(period).split(' ')[0].toLowerCase()}`}
        </Button>
      </form>
    </Card>
  )
}

function ExtraForm() {
  const { data, createExtraordinary } = useAdminFinance()
  const toast = useToast()
  const today = localDateKey()
  const [concept, setConcept] = useState('')
  const [category, setCategory] = useState<string>(EXTRA_CATEGORIES[0])
  const [amount, setAmount] = useState('')
  const [issuedAt, setIssuedAt] = useState(today)
  const [dueDate, setDueDate] = useState(today)
  const [scope, setScope] = useState<'all' | 'one'>('all')
  const [memberId, setMemberId] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const active = data.members.filter((m) => m.active)
  const cents = parseMoney(amount)
  const count = scope === 'all' ? active.length : memberId ? 1 : 0

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (cents === null) return setError('Escribe un monto válido (máx. 2 decimales).')
    setSubmitting(true)
    setError(null)
    try {
      const r = await createExtraordinary({ concept, category, amount: cents, issuedAt, dueDate, target: scope === 'all' ? 'all' : memberId })
      if (!r.ok) return setError(r.error)
      setConcept('')
      setAmount('')
      toast(r.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Card title="Cargo extraordinario" description="Eventos, multas, certificaciones, reparaciones, etc.">
      <form onSubmit={submit} className="space-y-4" noValidate>
        <TextField label="Concepto" placeholder="p. ej. Cena anual de fin de año" value={concept} onChange={(e) => setConcept(e.target.value)} />
        <div className="grid grid-cols-2 gap-3">
          <SelectField label="Categoría" value={category} onChange={(e) => setCategory(e.target.value)}>
            {EXTRA_CATEGORIES.map((c) => <option key={c}>{c}</option>)}
          </SelectField>
          <MoneyField label="Monto" placeholder="0.00" value={amount} onChange={(e) => setAmount(e.target.value)} />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <TextField label="Emisión" type="date" value={issuedAt} onChange={(e) => setIssuedAt(e.target.value)} />
          <TextField label="Vencimiento" type="date" value={dueDate} onChange={(e) => setDueDate(e.target.value)} />
        </div>
        <Segmented label="Asignar a" value={scope} onChange={setScope} options={[{ value: 'all', label: 'Todo el padrón' }, { value: 'one', label: 'Un miembro' }]} />
        {scope === 'one' && (
          <SelectField label="Miembro" value={memberId} onChange={(e) => setMemberId(e.target.value)}>
            <option value="">Seleccionar miembro…</option>
            {data.members.map((m) => <option key={m.id} value={m.id}>{m.number} · {m.name}{m.active ? '' : ' (inactivo)'}</option>)}
          </SelectField>
        )}
        {cents !== null && count > 0 && (
          <Note tone="warning" icon={FileText}>
            Se emitirá a {count === 1 ? '1 miembro' : `${count} miembros activos`} · total {fmtMoney(cents * count)}
          </Note>
        )}
        {error && <p className="text-sm font-medium text-danger-fg" role="alert">{error}</p>}
        <Button type="submit" icon={Plus} className="w-full" disabled={submitting}>
          {submitting ? 'Emitiendo…' : 'Emitir cargo extraordinario'}
        </Button>
      </form>
    </Card>
  )
}

export default function Charges() {
  const { data, chargeViews } = useAdminFinance()
  const [q, setQ] = useState('')
  const [type, setType] = useState('todos')
  const [status, setStatus] = useState('todos')
  const [period, setPeriod] = useState('todos')

  const members = useMemo(() => new Map(data.members.map((m) => [m.id, m])), [data.members])
  const months = [...new Set(data.charges.map((c) => c.issuedAt.slice(0, 7)))].sort().reverse()

  const rows = chargeViews
    .filter((v) => {
      if (period !== 'todos' && !v.issuedAt.startsWith(period)) return false
      if (type !== 'todos' && v.type !== type) return false
      if (status !== 'todos' && v.status !== status) return false
      const m = members.get(v.memberId)
      const s = normalize(q)
      return !s || normalize(`${v.folio} ${v.concept} ${m?.number} ${m?.name}`).includes(s)
    })
    .sort((a, b) => b.issuedAt.localeCompare(a.issuedAt) || b.folio.localeCompare(a.folio))

  const who = (v: ChargeView) => {
    const m = members.get(v.memberId)
    return `${m?.number} · ${m?.name}`
  }
  const typeLabel = (v: ChargeView) => (
    <span className={cx('text-xs font-medium', v.type === 'ORDINARIA' ? 'text-fg-muted' : 'text-primary')}>
      {v.type === 'ORDINARIA' ? 'Ordinaria' : 'Extraordinaria'}
    </span>
  )

  return (
    <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[380px_1fr] xl:grid-cols-[400px_1fr]">
      <div className="grid min-w-0 grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-1">
        <MonthlyForm />
        <ExtraForm />
      </div>
      <Card title="Cargos emitidos" description="Saldos y estatus recalculados automáticamente con cada abono" className="min-w-0">
        <div className="mb-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
          <div className="relative col-span-2 sm:col-span-4 xl:col-span-4">
            <TextField label="Buscar" placeholder="Miembro, folio o concepto" value={q} onChange={(e) => setQ(e.target.value)} className="pl-9" />
            <Search className="pointer-events-none absolute bottom-3 left-3 size-4 text-fg-muted" aria-hidden />
          </div>
          <SelectField label="Tipo" value={type} onChange={(e) => setType(e.target.value)}>
            <option value="todos">Todos</option>
            <option value="ORDINARIA">Ordinarias</option>
            <option value="EXTRAORDINARIA">Extraordinarias</option>
          </SelectField>
          <SelectField label="Estatus" value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="todos">Todos</option>
            <option value="PENDIENTE">Pendiente</option>
            <option value="PARCIAL">Parcial</option>
            <option value="LIQUIDADO">Liquidado</option>
          </SelectField>
          <SelectField label="Emitidos en" value={period} onChange={(e) => setPeriod(e.target.value)} fieldClassName="col-span-2">
            <option value="todos">Todos los meses</option>
            {months.map((p) => <option key={p} value={p}>{periodShort(p)}</option>)}
          </SelectField>
        </div>
        <DataTable
          rows={rows}
          rowKey={(v) => v.id}
          empty="No hay cargos con estos filtros."
          columns={[
            { key: 'folio', header: 'Folio', render: (v) => <span className="tabular-nums">{v.folio}</span> },
            {
              key: 'c', header: 'Concepto · Miembro',
              render: (v) => (
                <div className="min-w-0">
                  <p className="font-medium">{v.concept}</p>
                  <p className="text-xs text-fg-muted">{typeLabel(v)} · {who(v)}</p>
                </div>
              ),
            },
            { key: 'due', header: 'Vence', render: (v) => fmtDate(v.dueDate), className: 'hidden 2xl:table-cell' },
            { key: 'amt', header: 'Monto', align: 'right', render: (v) => fmtMoney(v.amount), className: 'hidden xl:table-cell' },
            { key: 'bal', header: 'Saldo', align: 'right', render: (v) => <span className={v.balance ? 'font-semibold' : 'text-fg-muted'}>{fmtMoney(v.balance)}</span> },
            { key: 'st', header: 'Estatus', render: (v) => <Badge kind={v.status} /> },
          ]}
          mobile={(v) => (
            <div className="space-y-2">
              <div className="flex items-start gap-3">
                <div className="min-w-0 flex-1">
                  <p className="font-medium">{v.concept}</p>
                  <p className="text-xs text-fg-muted">{v.folio} · {who(v)}</p>
                </div>
                <Badge kind={v.status} />
              </div>
              <MobileRow label="Monto">{fmtMoney(v.amount)}</MobileRow>
              <MobileRow label="Saldo"><b>{fmtMoney(v.balance)}</b></MobileRow>
            </div>
          )}
        />
        <p className="mt-4 text-xs text-fg-muted">{rows.length} cargos</p>
      </Card>
    </div>
  )
}
