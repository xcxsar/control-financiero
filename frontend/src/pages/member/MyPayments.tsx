import { useState } from 'react'
import { PaymentsTable, ReceiptModal } from '../../components/StatementView'
import { Card, EmptyState, PageHeader } from '../../components/ui/Card'
import type { Statement } from '../../domain/ledger'
import { fmtMoney } from '../../lib/format'
import { useStatement } from '../../store/access'

export default function MyPayments() {
  const { statement: s, loading, error } = useStatement()
  const [receipt, setReceipt] = useState<Statement['payments'][number] | null>(null)

  if (loading) return <EmptyState>Cargando tu historial de abonos…</EmptyState>
  if (error || !s) return <EmptyState>{error ?? 'No se pudo cargar tu historial.'}</EmptyState>

  const byYear = new Map<string, number>()
  for (const p of s.payments) byYear.set(p.createdAt.slice(0, 4), (byYear.get(p.createdAt.slice(0, 4)) ?? 0) + p.amount)

  return (
    <>
      <PageHeader title="Historial de abonos" description={`${s.payments.length} abonos · ${[...byYear].map(([y, a]) => `${y}: ${fmtMoney(a)}`).join(' · ')}`} />
      <Card title="Tus recibos" description="Cada abono se registró con fecha y hora exactas">
        <PaymentsTable s={s} onOpen={setReceipt} />
      </Card>
      <ReceiptModal payment={receipt} memberName={`${s.member.number} · ${s.member.name}`} onClose={() => setReceipt(null)} />
    </>
  )
}
