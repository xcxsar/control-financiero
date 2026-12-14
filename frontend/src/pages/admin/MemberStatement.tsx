import { ArrowLeft } from 'lucide-react'
import { StatementView } from '../../components/StatementView'
import { buttonClass } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/Card'
import { Link } from '../../lib/router'
import { useAdminFinance, useStatement } from '../../store/access'

export default function MemberStatement({ memberId }: { memberId: string }) {
  useAdminFinance()
  const { statement: s, loading, error } = useStatement(memberId)
  return (
    <>
      <Link to="/admin/miembros" className={buttonClass('ghost', '-ml-3 self-start')}>
        <ArrowLeft className="size-4" /> Volver al padrón
      </Link>
      {loading ? (
        <EmptyState>Cargando estado de cuenta…</EmptyState>
      ) : error || !s ? (
        <EmptyState>{error ?? 'El miembro solicitado no existe.'}</EmptyState>
      ) : (
        <StatementView s={s} heading={s.member.name} description={`Socio No. ${s.member.number} · ${s.member.email} · vista del administrador`} />
      )}
    </>
  )
}
