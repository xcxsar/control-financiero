import { useEffect, type ReactNode } from 'react'
import { AccessBoundary } from './components/AccessBoundary'
import { Shell } from './layout/Shell'
import { navigate, useRoute } from './lib/router'
import CashCut from './pages/admin/CashCut'
import Charges from './pages/admin/Charges'
import Dashboard from './pages/admin/Dashboard'
import Expenses from './pages/admin/Expenses'
import MemberStatement from './pages/admin/MemberStatement'
import Members from './pages/admin/Members'
import Payments from './pages/admin/Payments'
import Login from './pages/Login'
import MyPayments from './pages/member/MyPayments'
import MyStatement from './pages/member/MyStatement'
import { useSession } from './store/session'

function resolve(path: string): { page: ReactNode; title?: string; subtitle?: string } | null {
  const memberDetail = path.match(/^\/admin\/miembros\/([^/]+)$/)
  if (memberDetail) return { page: <MemberStatement memberId={decodeURIComponent(memberDetail[1])} />, title: 'Estado de cuenta del miembro', subtitle: 'Consulta del administrador' }
  switch (path) {
    case '/admin': return { page: <Dashboard /> }
    case '/admin/miembros': return { page: <Members /> }
    case '/admin/cargos': return { page: <Charges /> }
    case '/admin/pagos': return { page: <Payments /> }
    case '/admin/egresos': return { page: <Expenses /> }
    case '/admin/corte': return { page: <CashCut /> }
    case '/mi-cuenta': return { page: <MyStatement /> }
    case '/mi-cuenta/abonos': return { page: <MyPayments /> }
    default: return null
  }
}

export default function App() {
  const { session } = useSession()
  const path = useRoute()
  const home = session?.role === 'admin' ? '/admin' : '/mi-cuenta'
  const route = session ? resolve(path) : null
  // Un administrador que abre /mi-cuenta no tiene "cuenta propia" de socio.
  const adminInMemberArea = session?.role === 'admin' && path.startsWith('/mi-cuenta')

  // Rutas desconocidas -> inicio del rol. Las rutas de administración abiertas por un
  // miembro NO se redirigen: se muestran como "Acceso denegado" (la página lanza AccessError).
  useEffect(() => {
    if (session && (!route || adminInMemberArea)) navigate(home)
  }, [session, route, adminInMemberArea, home])

  if (!session) return <Login />
  if (!route || adminInMemberArea) return null

  const memberInAdminArea = session.role === 'member' && path.startsWith('/admin')
  return (
    <Shell
      path={path}
      title={memberInAdminArea ? 'Acceso denegado' : route.title}
      subtitle={memberInAdminArea ? 'Sección restringida' : route.subtitle}
    >
      <AccessBoundary home={home} resetKey={path}>
        {route.page}
      </AccessBoundary>
    </Shell>
  )
}
