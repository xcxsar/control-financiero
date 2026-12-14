import { FilePlus2, FileText, Receipt, TrendingDown, TrendingUp, Wallet } from 'lucide-react'
import { useMemo } from 'react'
import { Badge } from '../../components/ui/Badge'
import { buttonClass } from '../../components/ui/Button'
import { Card, PageHeader } from '../../components/ui/Card'
import { DataTable } from '../../components/ui/DataTable'
import { Kpi, KpiGrid } from '../../components/ui/Kpi'
import { buildChargeViews, monthlyFlow, sum, totals } from '../../domain/ledger'
import { addMonths, cx, fmtCompact, fmtDateTime, fmtLongDate, fmtMoney, localDateKey, monthKey, monthShort, periodLabel } from '../../lib/format'
import { Link } from '../../lib/router'
import { useAdminFinance } from '../../store/access'

interface Movement {
  id: string
  kind: 'Ingreso' | 'Egreso'
  at: string
  concept: string
  who: string
  method: string
  amount: number
}

export default function Dashboard() {
  const { data } = useAdminFinance()
  const views = useMemo(() => buildChargeViews(data), [data])
  const t = totals(data)
  const open = views.filter((v) => v.balance > 0)
  const receivable = sum(open.map((v) => v.balance))

  // Mes de referencia: el actual, o el último con movimientos si la demo es de otro año.
  const lastActivity = [...data.payments.map((p) => p.createdAt), ...data.expenses.map((e) => e.date)].sort().at(-1)
  const nowKey = monthKey()
  const refMonth = lastActivity && lastActivity.slice(0, 7) < nowKey ? lastActivity.slice(0, 7) : nowKey
  const periods = Array.from({ length: 6 }, (_, i) => addMonths(refMonth, i - 5))
  const flow = monthlyFlow(data, periods)
  const max = Math.max(1, ...flow.flatMap((f) => [f.income, f.expense]))

  const monthCharges = views.filter((v) => v.issuedAt.startsWith(refMonth))
  const counts = (['LIQUIDADO', 'PARCIAL', 'PENDIENTE'] as const).map((s) => ({ s, n: monthCharges.filter((v) => v.status === s).length }))
  const monthDue = sum(monthCharges.map((v) => v.balance))

  const members = new Map(data.members.map((m) => [m.id, m]))
  const charges = new Map(data.charges.map((c) => [c.id, c]))
  const recent: Movement[] = [
    ...data.payments.map((p) => ({
      id: p.id, kind: 'Ingreso' as const, at: p.createdAt,
      concept: `${charges.get(p.chargeId)!.amount - p.amount <= 0 ? 'Pago' : 'Abono'} · ${charges.get(p.chargeId)?.concept}`,
      who: `${members.get(p.memberId)?.number} · ${members.get(p.memberId)?.name}`, method: p.method, amount: p.amount,
    })),
    ...data.expenses.map((e) => ({ id: e.id, kind: 'Egreso' as const, at: `${e.date}T${e.createdAt.slice(11)}`, concept: e.concept, who: e.category, method: e.method, amount: e.amount })),
  ]
    .sort((a, b) => b.at.localeCompare(a.at))
    .slice(0, 8)

  return (
    <>
      <PageHeader
        title="Balance general"
        description={`Ingresos, egresos y fondo disponible · corte al ${fmtLongDate(localDateKey())}`}
        actions={
          <>
            <Link to="/admin/cargos" className={buttonClass('secondary', 'flex-1 sm:flex-none')}>
              <FilePlus2 className="size-4" /> Generar cargos
            </Link>
            <Link to="/admin/egresos" className={buttonClass('secondary', 'flex-1 sm:flex-none')}>
              <Receipt className="size-4" /> Registrar egreso
            </Link>
            <Link to="/admin/pagos" className={buttonClass('primary', 'w-full sm:w-auto')}>
              <Wallet className="size-4" /> Registrar pago
            </Link>
          </>
        }
      />

      <KpiGrid>
        <Kpi tone="income" icon={TrendingUp} label="Total histórico recaudado" value={fmtMoney(t.collected)} note={`${data.payments.length} abonos registrados`} />
        <Kpi tone="expense" icon={TrendingDown} label="Total histórico gastado" value={fmtMoney(t.spent)} note={`${data.expenses.length} egresos registrados`} />
        <Kpi tone="neutral" icon={Wallet} label="Saldo neto disponible" value={fmtMoney(t.available)} note={`Incluye saldo de apertura de ${fmtMoney(data.opening.amount)}`} />
        <Kpi tone="alert" icon={FileText} label="Adeudo por cobrar" value={fmtMoney(receivable)} note={`${open.length} cargos pendientes o parciales`} />
      </KpiGrid>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-[1fr_360px]">
        <Card
          title="Flujo mensual"
          description="Ingresos vs. egresos · últimos 6 meses"
          actions={
            <div className="flex gap-4 text-xs text-fg-muted">
              <span className="flex items-center gap-1.5"><span className="size-2.5 rounded-sm bg-primary" /> Ingresos</span>
              <span className="flex items-center gap-1.5"><span className="size-2.5 rounded-sm bg-danger-fg" /> Egresos</span>
            </div>
          }
        >
          <div className="flex h-56 items-end justify-between gap-2 px-1 sm:px-4" role="img" aria-label="Gráfica de barras de ingresos y egresos por mes">
            {flow.map((f) => (
              <div key={f.period} className="flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-2">
                <span className="text-[11px] font-medium text-fg tabular-nums">{fmtCompact(f.income)}</span>
                <div className="flex h-full w-full items-end justify-center gap-1">
                  <div className="w-full max-w-7 rounded-t bg-primary" style={{ height: `${(f.income / max) * 100}%` }} title={`Ingresos ${periodLabel(f.period)}: ${fmtMoney(f.income)}`} />
                  <div className="w-full max-w-7 rounded-t bg-danger-fg/85" style={{ height: `${(f.expense / max) * 100}%` }} title={`Egresos ${periodLabel(f.period)}: ${fmtMoney(f.expense)}`} />
                </div>
                <span className="text-xs text-fg-muted">{monthShort(f.period)}</span>
              </div>
            ))}
          </div>
        </Card>

        <Card title={`Cargos de ${periodLabel(refMonth).toLowerCase()}`} description={`${monthCharges.length} cargos emitidos (cuotas y extraordinarios)`}>
          <div className="space-y-4">
            {counts.map(({ s, n }) => {
              const pct = monthCharges.length ? n / monthCharges.length : 0
              return (
                <div key={s} className="space-y-2">
                  <div className="flex items-center justify-between">
                    <Badge kind={s} />
                    <span className="text-sm font-medium tabular-nums">{n} · {Math.round(pct * 100)}%</span>
                  </div>
                  <div className="h-2 overflow-hidden rounded bg-surface-muted">
                    <div
                      className={cx('h-full rounded', s === 'LIQUIDADO' ? 'bg-paid-fg' : s === 'PARCIAL' ? 'bg-partial-fg' : 'bg-pending-fg')}
                      style={{ width: `${pct * 100}%` }}
                    />
                  </div>
                </div>
              )
            })}
            <div className="flex justify-between border-t border-line pt-4 text-sm">
              <span className="text-fg-muted">Por cobrar este mes</span>
              <span className="font-semibold tabular-nums">{fmtMoney(monthDue)}</span>
            </div>
          </div>
        </Card>
      </div>

      <Card
        title="Movimientos recientes"
        description="Últimos abonos y egresos registrados"
        actions={<Link to="/admin/corte" className={buttonClass('ghost')}>Ver corte de caja</Link>}
      >
        <DataTable
          rows={recent}
          rowKey={(r) => r.id}
          columns={[
            { key: 'at', header: 'Fecha y hora', render: (r) => <span className="whitespace-nowrap">{fmtDateTime(r.at)}</span> },
            { key: 'kind', header: 'Tipo', render: (r) => <Badge kind={r.kind} /> },
            { key: 'concept', header: 'Concepto', render: (r) => <span className="line-clamp-1">{r.concept}</span> },
            { key: 'who', header: 'Miembro / Categoría', render: (r) => r.who, className: 'hidden lg:table-cell' },
            { key: 'method', header: 'Método', render: (r) => r.method, className: 'hidden xl:table-cell' },
            {
              key: 'amount', header: 'Monto', align: 'right',
              render: (r) => <span className={cx('font-semibold', r.kind === 'Ingreso' ? 'text-paid-fg' : 'text-danger-fg')}>{r.kind === 'Ingreso' ? '+' : '−'}{fmtMoney(r.amount)}</span>,
            },
          ]}
          mobile={(r) => (
            <div className="flex items-start gap-3">
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{r.concept}</p>
                <p className="truncate text-xs text-fg-muted">{r.who} · {r.method}</p>
                <p className="mt-1 text-xs text-fg-muted">{fmtDateTime(r.at)}</p>
              </div>
              <span className={cx('text-sm font-semibold tabular-nums', r.kind === 'Ingreso' ? 'text-paid-fg' : 'text-danger-fg')}>
                {r.kind === 'Ingreso' ? '+' : '−'}{fmtMoney(r.amount)}
              </span>
            </div>
          )}
        />
      </Card>
    </>
  )
}
