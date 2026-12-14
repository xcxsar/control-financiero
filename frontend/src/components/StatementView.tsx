import { Download, Eye, FilePlus2, FileText, TrendingUp, Wallet } from 'lucide-react'
import { useState } from 'react'
import type { ChargeView, Statement } from '../domain/ledger'
import type { Payment } from '../domain/types'
import { exportStatementPDF } from '../lib/export'
import { fmtDate, fmtDateTime, fmtMoney, fmtTime } from '../lib/format'
import { useToast } from '../store/toast'
import { Badge } from './ui/Badge'
import { Button } from './ui/Button'
import { Card } from './ui/Card'
import { DataTable, MobileRow } from './ui/DataTable'
import { Kpi, KpiGrid } from './ui/Kpi'
import { Modal } from './ui/Modal'

type StatementPayment = Statement['payments'][number]

export function ReceiptModal({ payment, memberName, onClose }: { payment: StatementPayment | null; memberName: string; onClose: () => void }) {
  return (
    <Modal open={!!payment} onClose={onClose} title={payment ? `Recibo ${payment.receipt}` : ''} footer={<Button variant="secondary" onClick={onClose}>Cerrar</Button>}>
      {payment && (
        <div className="space-y-4">
          <div className="rounded-lg bg-paid-bg p-4 text-center">
            <p className="text-xs font-medium text-paid-fg">Monto abonado</p>
            <p className="mt-1 text-3xl font-bold text-paid-fg tabular-nums">{fmtMoney(payment.amount)}</p>
          </div>
          <dl className="space-y-2.5 text-sm">
            {[
              ['Miembro', memberName],
              ['Aplicado a', `${payment.charge.concept} (${payment.charge.folio})`],
              ['Fecha', fmtDate(payment.createdAt)],
              ['Hora exacta', fmtTime(payment.createdAt)],
              ['Método de pago', payment.method],
              ['Referencia', payment.reference],
              ['Registró', payment.registeredBy],
            ].map(([k, v]) => (
              <div key={k} className="flex justify-between gap-4 border-b border-line pb-2.5 last:border-0">
                <dt className="text-fg-muted">{k}</dt>
                <dd className="text-right font-medium">{v}</dd>
              </div>
            ))}
          </dl>
          <p className="text-xs text-fg-muted">Este recibo es definitivo: no puede modificarse ni cancelarse.</p>
        </div>
      )}
    </Modal>
  )
}

export function PaymentsTable({ s, onOpen }: { s: Statement; onOpen: (p: StatementPayment) => void }) {
  const view = (p: StatementPayment) => (
    <button type="button" onClick={() => onOpen(p)} className="inline-flex items-center gap-1.5 text-sm font-medium whitespace-nowrap text-primary hover:underline">
      <Eye className="size-4" /> Ver recibo
    </button>
  )
  return (
    <DataTable
      rows={s.payments}
      rowKey={(p) => p.id}
      empty="Aún no hay abonos registrados."
      columns={[
        { key: 'at', header: 'Fecha y hora', render: (p) => <span className="whitespace-nowrap tabular-nums">{fmtDate(p.createdAt)} {fmtTime(p.createdAt)}</span> },
        { key: 'r', header: 'Recibo', render: (p) => p.receipt, className: 'hidden lg:table-cell' },
        { key: 'c', header: 'Aplicado a', render: (p) => p.charge.concept },
        { key: 'm', header: 'Método · Ref.', render: (p) => <div><p>{p.method}</p><p className="text-xs text-fg-muted">{p.reference}</p></div>, className: 'hidden xl:table-cell' },
        { key: 'a', header: 'Monto', align: 'right', render: (p: Payment) => <span className="font-semibold text-paid-fg">{fmtMoney(p.amount)}</span> },
        { key: 'v', header: <span className="sr-only">Acciones</span>, render: view },
      ]}
      mobile={(p) => (
        <div className="space-y-2">
          <div className="flex items-start gap-3">
            <div className="min-w-0 flex-1">
              <p className="text-sm font-medium">{p.charge.concept}</p>
              <p className="text-xs text-fg-muted">{fmtDateTime(p.createdAt)} · {p.method}</p>
            </div>
            <span className="text-sm font-semibold text-paid-fg tabular-nums">{fmtMoney(p.amount)}</span>
          </div>
          {view(p)}
        </div>
      )}
    />
  )
}

function ChargesTable({ rows, kind }: { rows: ChargeView[]; kind: 'ordinary' | 'extra' }) {
  return (
    <DataTable
      rows={rows}
      rowKey={(c) => c.id}
      empty="Sin cargos."
      columns={[
        {
          key: 'c', header: kind === 'ordinary' ? 'Periodo' : 'Concepto',
          render: (c) => (
            <div>
              <p className="font-medium">{c.concept}</p>
              <p className="text-xs text-fg-muted">{c.folio}{kind === 'extra' ? ` · ${c.category}` : ''}</p>
            </div>
          ),
        },
        { key: 'd', header: kind === 'ordinary' ? 'Vencimiento' : 'Emisión', render: (c) => fmtDate(kind === 'ordinary' ? c.dueDate : c.issuedAt), className: 'hidden lg:table-cell' },
        { key: 'a', header: 'Monto', align: 'right', render: (c) => fmtMoney(c.amount), className: 'hidden lg:table-cell' },
        { key: 'p', header: 'Abonado', align: 'right', render: (c) => fmtMoney(c.paid) },
        { key: 'b', header: 'Saldo', align: 'right', render: (c) => <span className={c.balance ? 'font-semibold' : 'text-fg-muted'}>{fmtMoney(c.balance)}</span> },
        { key: 's', header: 'Estatus', render: (c) => <Badge kind={c.status} /> },
      ]}
      mobile={(c) => (
        <div className="space-y-2">
          <div className="flex items-start gap-3">
            <div className="min-w-0 flex-1">
              <p className="text-sm font-medium">{c.concept}</p>
              <p className="text-xs text-fg-muted">{c.folio} · vence {fmtDate(c.dueDate)}</p>
            </div>
            <Badge kind={c.status} />
          </div>
          <MobileRow label="Monto">{fmtMoney(c.amount)}</MobileRow>
          <MobileRow label="Abonado">{fmtMoney(c.paid)}</MobileRow>
          <MobileRow label="Saldo"><b>{fmtMoney(c.balance)}</b></MobileRow>
        </div>
      )}
    />
  )
}

/** Estado de cuenta de solo lectura. No contiene ninguna acción de escritura. */
export function StatementView({ s, heading, description }: { s: Statement; heading: string; description: string }) {
  const toast = useToast()
  const [receipt, setReceipt] = useState<StatementPayment | null>(null)
  const [showAll, setShowAll] = useState(false)
  const ordinary = showAll ? s.ordinary : s.ordinary.slice(0, 4)

  const download = () => exportStatementPDF(s).catch(() => toast('No se pudo generar el PDF.', 'error'))

  return (
    <>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
        <div className="min-w-0 flex-1">
          <h1 className="text-xl font-semibold tracking-tight sm:text-2xl">{heading}</h1>
          <p className="mt-1 text-sm text-fg-muted">{description}</p>
        </div>
        <Button variant="secondary" icon={Download} onClick={download} className="w-full sm:w-auto">
          Descargar estado de cuenta (PDF)
        </Button>
      </div>

      <KpiGrid>
        <Kpi tone="alert" icon={FileText} label="Saldo pendiente por liquidar" value={fmtMoney(s.balance)} note={`${s.openCount} cargos con saldo`} />
        <Kpi icon={FilePlus2} label="Total cargado" value={fmtMoney(s.charged)} note={`${s.ordinary.length} cuotas + ${s.extraordinary.length} cargos extraordinarios`} />
        <Kpi tone="income" icon={TrendingUp} label="Total abonado" value={fmtMoney(s.paid)} note={`${s.payments.length} abonos registrados`} />
        <Kpi icon={Wallet} label="Último abono" value={s.lastPayment ? fmtMoney(s.lastPayment.amount) : '—'} note={s.lastPayment ? `${fmtDate(s.lastPayment.createdAt)} · ${s.lastPayment.method}` : 'Sin abonos'} />
      </KpiGrid>

      <Card
        title="Cuotas mensuales ordinarias"
        description={`Cuota asignada: ${fmtMoney(s.member.monthlyFee)} por mes`}
        actions={s.ordinary.length > 4 && <Button variant="ghost" onClick={() => setShowAll((v) => !v)}>{showAll ? 'Ver menos' : `Ver las ${s.ordinary.length} cuotas`}</Button>}
      >
        <ChargesTable rows={ordinary} kind="ordinary" />
      </Card>
      <Card title="Cargos extraordinarios" description="Asignados a tu cuenta o a todo el padrón">
        <ChargesTable rows={s.extraordinary} kind="extra" />
      </Card>
      <Card title="Parcialidades abonadas" description="Historial de pagos · cada recibo es definitivo">
        <PaymentsTable s={s} onOpen={setReceipt} />
      </Card>
      <ReceiptModal payment={receipt} memberName={`${s.member.number} · ${s.member.name}`} onClose={() => setReceipt(null)} />
    </>
  )
}
