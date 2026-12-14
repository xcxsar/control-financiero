import { Lock } from 'lucide-react'
import { StatementView } from '../../components/StatementView'
import { Note } from '../../components/ui/Card'
import { fmtDateTime, localDateTime } from '../../lib/format'
import { useStatement } from '../../store/access'

export default function MyStatement() {
  // Sin parámetro: la capa de acceso usa SIEMPRE el id de la sesión.
  const s = useStatement()
  return (
    <>
      {/* En tableta/móvil el layout ya muestra un aviso de solo lectura; aquí solo en escritorio. */}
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
