import { BookmarkCheck, Download, FileSpreadsheet, Scale, TrendingDown, TrendingUp } from 'lucide-react'
import { useCallback, useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { Button } from '../../components/ui/Button'
import { Card, EmptyState } from '../../components/ui/Card'
import { DataTable, MobileRow } from '../../components/ui/DataTable'
import { TextField } from '../../components/ui/Field'
import type { CashCut, Group } from '../../domain/ledger'
import { ApiError, decimalToCents, financeApi, mapApiCashCut, type ApiCashCutRecord } from '../../lib/api'
import { exportCashCutCSV, exportCashCutPDF } from '../../lib/export'
import { cx, fmtDate, fmtDateTime, fmtLongDate, fmtMoney, fmtSigned, localDateKey, localDateTime } from '../../lib/format'
import { useAdminFinance } from '../../store/access'
import { useToast } from '../../store/toast'

function Block({ letter, label, value, note, tone, highlight }: { letter: string; label: string; value: string; note: string; tone?: string; highlight?: boolean }) {
  return (
    <div className={cx('min-w-0 flex-1 rounded-xl p-4 sm:p-5', highlight ? 'bg-primary text-on-primary' : 'border border-line bg-surface')}>
      <p className={cx('flex items-center gap-2 text-xs font-medium', highlight ? 'text-on-primary/90' : 'text-fg-muted')}>
        <span className={cx('grid size-5 place-items-center rounded-full text-[11px]', highlight ? 'bg-primary-hover' : 'bg-surface-muted')}>{letter}</span>
        {label}
      </p>
      <p className={cx('mt-2 truncate text-xl font-semibold tabular-nums sm:text-2xl', !highlight && tone)}>{value}</p>
      <p className={cx('mt-1 text-xs', highlight ? 'text-on-primary/80' : 'text-fg-muted')}>{note}</p>
    </div>
  )
}

const Op = ({ children }: { children: ReactNode }) => (
  <span className="grid size-8 shrink-0 place-items-center self-center rounded-full border border-line bg-surface text-base font-semibold text-fg-muted" aria-hidden>
    {children}
  </span>
)

function GroupTable({ title, section, groups, total, tone }: { title: string; section: string; groups: Group[]; total: number; tone: string }) {
  return (
    <Card title={title} description={section} className="min-w-0">
      <DataTable
        rows={groups}
        rowKey={(g) => g.key}
        empty="Sin movimientos."
        columns={[
          { key: 'l', header: 'Concepto', render: (g) => g.label },
          { key: 'n', header: 'Mov.', align: 'right', render: (g) => g.count },
          { key: 'a', header: 'Monto', align: 'right', render: (g) => <span className="whitespace-nowrap">{fmtMoney(g.amount)}</span> },
        ]}
        footer={{ cells: ['Total', groups.reduce((a, g) => a + g.count, 0), <span key="t" className={tone}>{fmtMoney(total)}</span>] }}
      />
    </Card>
  )
}

export default function CashCut() {
  const { actor } = useAdminFinance()
  const toast = useToast()
  const today = localDateKey()
  const [start, setStart] = useState(`${today.slice(0, 7)}-01`)
  const [end, setEnd] = useState(today)
  const [range, setRange] = useState({ start, end, at: localDateTime() })
  const [cut, setCut] = useState<CashCut | null>(null)
  const [history, setHistory] = useState<ApiCashCutRecord[]>([])
  const [historyError, setHistoryError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [exporting, setExporting] = useState(false)

  const fetchCut = useCallback(async (s: string, e: string) => {
    setLoading(true)
    setError(null)
    try {
      const res = await financeApi.calculateCashCut(s, e)
      setCut(mapApiCashCut(res))
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'No se pudo calcular el corte de caja.')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void fetchCut(range.start, range.end)
  }, [range.start, range.end, fetchCut])

  const loadHistory = useCallback(async () => {
    try {
      setHistory(await financeApi.listCashCuts())
      setHistoryError(null)
    } catch (err) {
      setHistoryError(err instanceof ApiError ? err.message : 'No se pudo cargar el historial de cierres.')
    }
  }, [])

  useEffect(() => {
    void loadHistory()
  }, [loadHistory])

  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (!start || !end) return setError('Selecciona ambas fechas.')
    if (start > end) return setError('La fecha inicial no puede ser posterior a la final.')
    if (end > today) return setError('La fecha final no puede ser posterior a hoy.')
    setError(null)
    setRange({ start, end, at: localDateTime() })
  }

  const saveCut = async () => {
    setSaving(true)
    try {
      const saved = await financeApi.saveCashCut({ fecha_inicio: range.start, fecha_fin: range.end })
      setHistory((prev) => [saved, ...prev.filter((c) => c.id_corte !== saved.id_corte)])
      toast(`Cierre #${saved.id_corte} guardado en auditoría.`)
    } catch (err) {
      toast(err instanceof ApiError ? err.message : 'No se pudo guardar el corte.', 'error')
    } finally {
      setSaving(false)
    }
  }

  const pdf = async () => {
    if (!cut) return
    setExporting(true)
    try {
      await exportCashCutPDF(cut, actor)
    } catch {
      toast('No se pudo generar el PDF.', 'error')
    } finally {
      setExporting(false)
    }
  }

  const days = Math.round((Date.parse(range.end) - Date.parse(range.start)) / 86400000) + 1

  return (
    <>
      <form onSubmit={submit} className="rounded-xl border border-line bg-surface p-4 sm:p-6" noValidate>
        <div className="flex flex-col gap-3 md:flex-row md:flex-wrap md:items-end">
          <div className="grid grid-cols-2 gap-3 md:w-96 md:flex-none">
            <TextField label="Fecha inicial (X)" type="date" value={start} max={today} onChange={(e) => setStart(e.target.value)} />
            <TextField label="Fecha final (Y)" type="date" value={end} max={today} onChange={(e) => setEnd(e.target.value)} />
          </div>
          <Button type="submit" icon={Scale} disabled={loading}>Generar corte</Button>
          <div className="hidden flex-1 md:block" />
          <div className="grid grid-cols-3 gap-2 md:flex">
            <Button variant="secondary" icon={BookmarkCheck} onClick={saveCut} disabled={saving || !cut}>
              {saving ? 'Guardando…' : 'Registrar cierre'}
            </Button>
            <Button variant="secondary" icon={Download} onClick={pdf} disabled={exporting || !cut}>
              {exporting ? 'Generando…' : 'Exportar PDF'}
            </Button>
            <Button variant="secondary" icon={FileSpreadsheet} onClick={() => cut && exportCashCutCSV(cut)} disabled={!cut}>
              CSV / Excel
            </Button>
          </div>
        </div>
        {error && <p className="mt-3 text-sm font-medium text-danger-fg" role="alert">{error}</p>}
      </form>

      {loading && !cut ? (
        <EmptyState>Calculando corte de caja…</EmptyState>
      ) : cut ? (
        <>
          <p className="text-xs text-fg-muted">
            Corte generado el {fmtDateTime(range.at)} por {actor} · Periodo del {fmtLongDate(range.start)} al {fmtLongDate(range.end)} ({days} {days === 1 ? 'día' : 'días'})
          </p>

          <div className="flex flex-col gap-3 xl:flex-row xl:items-stretch">
            <Block letter="a" label="Saldo inicial acumulado" value={fmtMoney(cut.opening)} note={`Fondo justo antes del ${fmtDate(cut.start)}`} />
            <Op>+</Op>
            <Block letter="b" label="Ingresos del periodo" value={fmtMoney(cut.totalIn)} note={`${cut.incomes.length} abonos recibidos`} tone="text-paid-fg" />
            <Op>−</Op>
            <Block letter="c" label="Egresos del periodo" value={fmtMoney(cut.totalOut)} note={`${cut.expenses.length} egresos registrados`} tone="text-danger-fg" />
            <Op>=</Op>
            <Block letter="$" label="Saldo final en caja" value={fmtMoney(cut.closing)} note={`Al cierre del ${fmtDate(cut.end)}`} highlight />
          </div>

          <div className={cx('flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md px-4 py-3', cut.net >= 0 ? 'bg-paid-bg' : 'bg-danger-bg')}>
            {cut.net >= 0 ? <TrendingUp className="size-4 text-paid-fg" /> : <TrendingDown className="size-4 text-danger-fg" />}
            <span className="flex-1 text-sm font-medium">
              d) Balance neto del periodo (flujo neto) = {fmtMoney(cut.totalIn)} − {fmtMoney(cut.totalOut)}
            </span>
            <span className={cx('text-base font-semibold tabular-nums', cut.net >= 0 ? 'text-paid-fg' : 'text-danger-fg')}>{fmtSigned(cut.net)}</span>
          </div>

          <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
            <GroupTable title="Ingresos por método de pago" section="Sección b" groups={cut.byMethod} total={cut.totalIn} tone="text-paid-fg" />
            <GroupTable title="Ingresos por tipo de cargo" section="Sección b" groups={cut.byType} total={cut.totalIn} tone="text-paid-fg" />
            <GroupTable title="Egresos por categoría" section="Sección c" groups={cut.byCategory} total={cut.totalOut} tone="text-danger-fg" />
          </div>

          <div className="grid grid-cols-1 gap-4 xl:grid-cols-2">
            <GroupTable title="Ingresos por miembro" section="Sección b" groups={cut.byMember} total={cut.totalIn} tone="text-paid-fg" />
            <GroupTable title="Ingresos por concepto" section="Sección b" groups={cut.byConcept} total={cut.totalIn} tone="text-paid-fg" />
          </div>

          <Card title="b) Detalle de ingresos del periodo" description="Por miembro, concepto y método de pago">
            <DataTable
              rows={cut.incomes}
              rowKey={(i) => i.id}
              empty="No hubo ingresos en el periodo."
              columns={[
                { key: 'at', header: 'Fecha y hora', render: (i) => <span className="whitespace-nowrap">{fmtDateTime(i.createdAt)}</span> },
                { key: 'm', header: 'Miembro', render: (i) => `${i.member.number} · ${i.member.name}` },
                { key: 'c', header: 'Concepto', render: (i) => i.charge.concept, className: 'hidden lg:table-cell' },
                { key: 'me', header: 'Método', render: (i) => i.method, className: 'hidden xl:table-cell' },
                { key: 'r', header: 'Recibo', render: (i) => i.receipt, className: 'hidden xl:table-cell' },
                { key: 'a', header: 'Monto', align: 'right', render: (i) => <span className="font-semibold text-paid-fg">{fmtMoney(i.amount)}</span> },
              ]}
              footer={{
                cells: ['Total del periodo', `${cut.incomes.length} abonos`, '', '', '', <span key="t" className="text-paid-fg">{fmtMoney(cut.totalIn)}</span>],
                mobile: <MobileRow label="Total del periodo"><span className="text-paid-fg">{fmtMoney(cut.totalIn)}</span></MobileRow>,
              }}
              mobile={(i) => (
                <div className="flex items-start gap-3">
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">{i.member.name}</p>
                    <p className="truncate text-xs text-fg-muted">{i.charge.concept}</p>
                    <p className="mt-1 text-xs text-fg-muted">{fmtDateTime(i.createdAt)} · {i.method} · {i.receipt}</p>
                  </div>
                  <span className="text-sm font-semibold text-paid-fg tabular-nums">{fmtMoney(i.amount)}</span>
                </div>
              )}
            />
          </Card>

          <Card title="c) Detalle de egresos del periodo" description="Gastos registrados entre la fecha X y la fecha Y">
            <DataTable
              rows={cut.expenses}
              rowKey={(e) => e.id}
              empty="No hubo egresos en el periodo."
              columns={[
                { key: 'd', header: 'Fecha', render: (e) => fmtDate(e.date) },
                { key: 'f', header: 'Folio', render: (e) => e.folio, className: 'hidden lg:table-cell' },
                { key: 'c', header: 'Concepto', render: (e) => e.concept },
                { key: 'k', header: 'Categoría', render: (e) => e.category, className: 'hidden lg:table-cell' },
                { key: 'a', header: 'Monto', align: 'right', render: (e) => <span className="font-semibold text-danger-fg">{fmtMoney(e.amount)}</span> },
              ]}
              footer={{
                cells: ['Total del periodo', '', `${cut.expenses.length} egresos`, '', <span key="t" className="text-danger-fg">{fmtMoney(cut.totalOut)}</span>],
                mobile: <MobileRow label="Total del periodo"><span className="text-danger-fg">{fmtMoney(cut.totalOut)}</span></MobileRow>,
              }}
              mobile={(e) => (
                <div className="flex items-start gap-3">
                  <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium">{e.concept}</p>
                    <p className="text-xs text-fg-muted">{fmtDate(e.date)} · {e.category} · {e.folio}</p>
                  </div>
                  <span className="text-sm font-semibold text-danger-fg tabular-nums">{fmtMoney(e.amount)}</span>
                </div>
              )}
            />
          </Card>
        </>
      ) : null}

      <Card
        title="Cierres guardados"
        description={historyError ?? `${history.length} ${history.length === 1 ? 'cierre registrado' : 'cierres registrados'} en auditoría`}
        className="min-w-0"
      >
        <DataTable
          rows={history}
          rowKey={(h) => String(h.id_corte)}
          empty={historyError ?? 'Aún no hay cierres registrados.'}
          columns={[
            { key: 'c', header: 'Cierre', render: (h) => <span className="whitespace-nowrap">#{h.id_corte} · {fmtDateTime(h.fecha_cierre)}</span> },
            { key: 'p', header: 'Periodo', render: (h) => <span className="whitespace-nowrap">{fmtDate(h.fecha_inicio)} – {fmtDate(h.fecha_fin)}</span> },
            { key: 'i', header: 'Ingresos', align: 'right', render: (h) => <span className="whitespace-nowrap text-paid-fg">{fmtMoney(decimalToCents(h.ingresos_periodo))}</span> },
            { key: 'e', header: 'Egresos', align: 'right', render: (h) => <span className="whitespace-nowrap text-danger-fg">{fmtMoney(decimalToCents(h.egresos_periodo))}</span> },
            { key: 's', header: 'Saldo final', align: 'right', render: (h) => <span className="whitespace-nowrap font-semibold">{fmtMoney(decimalToCents(h.saldo_final))}</span> },
            { key: 'u', header: 'Registró', render: (h) => h.registrado_por_nombre, className: 'hidden lg:table-cell' },
            { key: 'o', header: 'Observaciones', render: (h) => h.observaciones || '—', className: 'hidden xl:table-cell' },
          ]}
          mobile={(h) => (
            <div className="flex items-start gap-3">
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium">Cierre #{h.id_corte}</p>
                <p className="text-xs text-fg-muted">{fmtDate(h.fecha_inicio)} – {fmtDate(h.fecha_fin)} · {fmtDateTime(h.fecha_cierre)}</p>
                <p className="mt-1 text-xs text-fg-muted">{h.registrado_por_nombre}{h.observaciones ? ` · ${h.observaciones}` : ''}</p>
              </div>
              <div className="text-right">
                <p className="text-sm font-semibold tabular-nums">{fmtMoney(decimalToCents(h.saldo_final))}</p>
                <p className="text-xs text-fg-muted tabular-nums">+{fmtMoney(decimalToCents(h.ingresos_periodo))} / −{fmtMoney(decimalToCents(h.egresos_periodo))}</p>
              </div>
            </div>
          )}
        />
      </Card>
    </>
  )
}
