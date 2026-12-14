import { FilePlus2, FileText, LayoutDashboard, Receipt, Scale, Users, Wallet, type LucideIcon } from 'lucide-react'

export interface NavItem {
  to: string
  label: string
  short: string
  icon: LucideIcon
  subtitle: string
}

export const ADMIN_NAV: NavItem[] = [
  { to: '/admin', label: 'Tablero', short: 'Inicio', icon: LayoutDashboard, subtitle: 'Resumen financiero de la asociación' },
  { to: '/admin/miembros', label: 'Miembros', short: 'Miembros', icon: Users, subtitle: 'Catálogo del padrón de socios' },
  { to: '/admin/cargos', label: 'Cargos', short: 'Cargos', icon: FilePlus2, subtitle: 'Cuotas mensuales ordinarias y cargos extraordinarios' },
  { to: '/admin/pagos', label: 'Pagos y abonos', short: 'Pagos', icon: Wallet, subtitle: 'Registro de pagos completos o parcialidades' },
  { to: '/admin/egresos', label: 'Egresos', short: 'Egresos', icon: Receipt, subtitle: 'Registro de gastos operativos de la asociación' },
  { to: '/admin/corte', label: 'Corte de caja', short: 'Corte', icon: Scale, subtitle: 'Reporte de caja por rango de fechas' },
]

export const MEMBER_NAV: NavItem[] = [
  { to: '/mi-cuenta', label: 'Estado de cuenta', short: 'Mi cuenta', icon: FileText, subtitle: 'Información confidencial · solo lectura' },
  { to: '/mi-cuenta/abonos', label: 'Historial de abonos', short: 'Abonos', icon: Wallet, subtitle: 'Tus pagos y recibos' },
]

export function isActive(item: NavItem, path: string, all: NavItem[]) {
  const exact = all.find((i) => i.to === path)
  if (exact) return exact.to === item.to
  // Coincidencia por prefijo, eligiendo el ítem más específico.
  const matches = all.filter((i) => path.startsWith(i.to + '/'))
  const best = matches.sort((a, b) => b.to.length - a.to.length)[0]
  return best?.to === item.to
}
