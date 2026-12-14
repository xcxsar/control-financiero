import { ArrowLeft } from 'lucide-react'
import { StatementView } from '../../components/StatementView'
import { buttonClass } from '../../components/ui/Button'
import { Link } from '../../lib/router'
import { useAdminFinance, useStatement } from '../../store/access'

export default function MemberStatement({ memberId }: { memberId: string }) {
  useAdminFinance() // solo el administrador puede consultar el estado de cuenta de otro miembro
  const s = useStatement(memberId)
  return (
    <>
      <Link to="/admin/miembros" className={buttonClass('ghost', '-ml-3 self-start')}>
        <ArrowLeft className="size-4" /> Volver al padrón
      </Link>
      <StatementView s={s} heading={s.member.name} description={`Socio No. ${s.member.number} · ${s.member.email} · vista del administrador`} />
    </>
  )
}
