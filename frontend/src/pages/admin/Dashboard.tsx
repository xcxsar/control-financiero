import { FilePlus2, FileText, Receipt, TrendingDown, TrendingUp, Wallet } from 'lucide-react'
import { Badge } from '../../components/ui/Badge'
import { buttonClass } from '../../components/ui/Button'
import { Card, EmptyState, PageHeader } from '../../components/ui/Card'
import { DataTable } from '../../components/ui/DataTable'
import { Kpi, KpiGrid } from '../../components/ui/Kpi'
import { decimalToCents, fromApiPaymentMethod } from '../../lib/api'
import { cx, fmtCompact, fmtDateTime, fmtLongDate, fmtMoney, localDateKey, monthKey, monthShort, periodLabel } from '../../lib/format'
import { Link } from '../../lib/router'
import { useAdminFinance } from '../../store/access'

export default function Dashboard() {
  const { dashboard, globalBalance, loading, error } = useAdminFinance()

  if (loading && !dashboard) return <EmptyState>Cargando balance general…</EmptyState>
  if (error && !dashboard) return <EmptyState>{error}</EmptyState>

  const refMonth = dashboard?.current_month.period || monthKey()
  const flow = (dashboard?.monthly_flow ?? []).map((pt) => ({
    period: pt.period,
    income: decimalToCents(pt.income),
    expense: decimalToCents(pt.expense),
  }))
  const max = Math.max(1, ...flow.flatMap((f) => [f.income, f.expense]))

  const monthTotal = dashboard?.current_month.total_count ?? 0
  const counts = [
    { s: 'LIQUIDADO' as const, n: dashboard?.current_month.liquidado_count ?? 0 },
    { s: 'PARCIAL' as const, n: dashboard?.current_month.parcial_count ?? 0 },
    { s: 'PENDIENTE' as const, n: dashboard?.current_month.pendiente_count ?? 0 },
  ]
  const monthDue = decimalToCents(dashboard?.current_month.por_cobrar)

  const recent = (dashboard?.recent_movements ?? []).map((m) => ({
    id: m.key,
    kind: m.kind === 'INGRESO' ? ('Ingreso' as const) : ('Egreso' as const),
    at: m.fecha.slice(0, 19),
    concept: m.concepto,
    who: m.detalle,
    method: fromApiPaymentMethod(m.metodo_pago),
    amount: decimalToCents(m.monto),
  }))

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
        <Kpi tone="income" icon={TrendingUp} label="Total histórico recaudado" value={fmtMoney(globalBalance.collected)} note={`${globalBalance.paymentsCount} abonos registrados`} />
        <Kpi tone="expense" icon={TrendingDown} label="Total histórico gastado" value={fmtMoney(globalBalance.spent)} note={`${globalBalance.expensesCount} egresos registrados`} />
        <Kpi tone="neutral" icon={Wallet} label="Saldo neto disponible" value={fmtMoney(globalBalance.available)} note="Ingresos recibidos menos egresos" />
        <Kpi tone="alert" icon={FileText} label="Adeudo por cobrar" value={fmtMoney(globalBalance.receivable)} note={`${globalBalance.openCount} cargos pendientes o parciales`} />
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

        <Card title={`Cargos de ${periodLabel(refMonth).toLowerCase()}`} description={`${monthTotal} cargos emitidos (cuotas y extraordinarios)`}>
          <div className="space-y-4">
            {counts.map(({ s, n }) => {
              const pct = monthTotal ? n / monthTotal : 0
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
          empty="Aún no hay movimientos registrados."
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
