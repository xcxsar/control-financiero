import { Lock } from 'lucide-react'
import { StatementView } from '../../components/StatementView'
import { EmptyState, Note } from '../../components/ui/Card'
import { fmtDateTime, localDateTime } from '../../lib/format'
import { useStatement } from '../../store/access'

export default function MyStatement() {
  const { statement: s, loading, error } = useStatement()
  if (loading) return <EmptyState>Cargando tu estado de cuenta…</EmptyState>
  if (error || !s) return <EmptyState>{error ?? 'No se pudo cargar tu estado de cuenta.'}</EmptyState>

  return (
    <>
      <div className="hidden lg:block">
        <Note tone="neutral" icon={Lock} title="Información privada">
          Esta es una vista de solo lectura y solo muestra los movimientos de tu cuenta. Para cualquier aclaración, comunícate con la tesorería de la asociación.
        </Note>
      </div>
      <StatementView
        s={s}
        heading={`Hola, ${s.member.name.split(' ')[0]}`}
        description={`Socio No. ${s.member.number} · Actualizado al ${fmtDateTime(localDateTime())}`}
      />
    </>
  )
}
