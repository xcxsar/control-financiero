import { Lock, LogOut, MoreHorizontal } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { PasswordModal } from '../components/PasswordModal'
import { ThemeToggle } from '../components/ThemeToggle'
import { Modal } from '../components/ui/Modal'
import { cx, initials } from '../lib/format'
import { Link, navigate } from '../lib/router'
import { useSession } from '../store/session'
import { ADMIN_NAV, isActive, MEMBER_NAV, type NavItem } from './nav'

function Brand({ compact = false }: { compact?: boolean }) {
  return (
    <div className={cx('flex items-center gap-3', !compact && 'px-2')}>
      <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary text-sm font-semibold text-on-primary">AC</span>
      {!compact && (
        <span className="min-w-0">
          <span className="block truncate text-sm font-semibold text-white">Asociación Civil</span>
          <span className="block truncate text-xs text-sidebar-fg">Control financiero</span>
        </span>
      )}
    </div>
  )
}

function ReadOnlyNotice() {
  return (
    <div className="rounded-lg bg-sidebar-active p-4">
      <p className="flex items-center gap-2 text-xs font-medium text-white">
        <Lock className="size-4 text-sidebar-accent" aria-hidden /> Acceso de solo lectura
      </p>
      <p className="mt-2 text-xs leading-relaxed text-sidebar-fg">
        Solo puedes consultar tu propia información. Los registros financieros los administra la mesa directiva.
      </p>
    </div>
  )
}

/** ≥ 1024 px: barra lateral completa */
function Sidebar({ items, path, role, onLogout }: { items: NavItem[]; path: string; role: 'admin' | 'member'; onLogout: () => void }) {
  return (
    <aside className="sticky top-0 hidden h-dvh w-64 shrink-0 flex-col gap-7 bg-sidebar px-4 py-6 lg:flex">
      <Brand />
      <nav aria-label="Navegación principal" className="flex flex-col gap-1">
        <p className="px-3 pb-2 text-xs font-medium tracking-wide text-sidebar-fg/70">{role === 'admin' ? 'ADMINISTRACIÓN' : 'MI CUENTA'}</p>
        {items.map((item) => {
          const active = isActive(item, path, items)
          return (
            <Link
              key={item.to}
              to={item.to}
              aria-current={active ? 'page' : undefined}
              className={cx(
                'flex h-10 items-center gap-3 rounded-md px-3 text-sm transition-colors',
                active ? 'bg-sidebar-active font-semibold text-white' : 'font-medium text-sidebar-fg hover:bg-sidebar-active/60 hover:text-white',
              )}
            >
              <item.icon className={cx('size-5', active && 'text-sidebar-accent')} aria-hidden />
              {item.label}
            </Link>
          )
        })}
      </nav>
      <div className="flex-1" />
      {role === 'member' && <ReadOnlyNotice />}
      <button
        type="button"
        onClick={onLogout}
        className="flex h-10 items-center gap-3 rounded-md px-3 text-sm font-medium text-sidebar-fg hover:bg-sidebar-active/60 hover:text-white"
      >
        <LogOut className="size-5" aria-hidden /> Cerrar sesión
      </button>
    </aside>
  )
}

/** 768–1023 px (tableta): riel de iconos */
function Rail({ items, path, onLogout }: { items: NavItem[]; path: string; onLogout: () => void }) {
  return (
    <aside className="sticky top-0 hidden h-dvh w-[72px] shrink-0 flex-col items-center gap-6 bg-sidebar py-5 md:flex lg:hidden">
      <Brand compact />
      <nav aria-label="Navegación principal" className="flex flex-col items-center gap-1.5">
        {items.map((item) => {
          const active = isActive(item, path, items)
          return (
            <Link
              key={item.to}
              to={item.to}
              title={item.label}
              aria-label={item.label}
              aria-current={active ? 'page' : undefined}
              className={cx(
                'grid size-11 place-items-center rounded-lg transition-colors',
                active ? 'bg-sidebar-active text-sidebar-accent' : 'text-sidebar-fg hover:bg-sidebar-active/60 hover:text-white',
              )}
            >
              <item.icon className="size-5" aria-hidden />
            </Link>
          )
        })}
      </nav>
      <div className="flex-1" />
      <button type="button" onClick={onLogout} title="Cerrar sesión" aria-label="Cerrar sesión" className="grid size-11 place-items-center rounded-lg text-sidebar-fg hover:bg-sidebar-active/60 hover:text-white">
        <LogOut className="size-5" aria-hidden />
      </button>
    </aside>
  )
}

/** < 768 px: pestañas inferiores */
function BottomTabs({ items, path, overflow, onMore }: { items: NavItem[]; path: string; overflow: NavItem[]; onMore: () => void }) {
  const all = [...items, ...overflow]
  const moreActive = overflow.some((i) => isActive(i, path, all))
  const tab = 'flex flex-1 flex-col items-center gap-1 py-2 text-[11px] font-medium'
  return (
    <nav
      aria-label="Navegación principal"
      className="fixed inset-x-0 bottom-0 z-30 flex border-t border-line bg-surface/95 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden"
    >
      {items.map((item) => {
        const active = isActive(item, path, all)
        return (
          <Link key={item.to} to={item.to} aria-current={active ? 'page' : undefined} className={cx(tab, active ? 'text-primary' : 'text-fg-muted')}>
            <span className={cx('grid h-7 w-12 place-items-center rounded-full', active && 'bg-primary-subtle')}>
              <item.icon className="size-5" aria-hidden />
            </span>
            {item.short}
          </Link>
        )
      })}
      {overflow.length > 0 && (
        <button type="button" onClick={onMore} className={cx(tab, moreActive ? 'text-primary' : 'text-fg-muted')} aria-haspopup="dialog">
          <span className={cx('grid h-7 w-12 place-items-center rounded-full', moreActive && 'bg-primary-subtle')}>
            <MoreHorizontal className="size-5" aria-hidden />
          </span>
          Más
        </button>
      )}
    </nav>
  )
}

function Topbar({ title, subtitle, user, onLogout, onPassword }: { title: string; subtitle: string; user: { name: string; role: string }; onLogout: () => void; onPassword: () => void }) {
  const [menu, setMenu] = useState(false)
  return (
    <header className="sticky top-0 z-20 border-b border-line bg-surface/95 backdrop-blur print:hidden">
      <div className="flex h-16 items-center gap-3 px-4 sm:px-6 lg:h-[72px] lg:px-8">
        <span className="md:hidden">
          <span className="grid size-8 place-items-center rounded-md bg-primary text-xs font-semibold text-on-primary">AC</span>
        </span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-base font-semibold text-fg lg:text-lg">{title}</p>
          <p className="hidden truncate text-xs text-fg-muted sm:block">{subtitle}</p>
        </div>
        {/* El interruptor de tema está siempre visible en todos los tamaños. */}
        <div className="sm:hidden">
          <ThemeToggle compact />
        </div>
        <div className="hidden sm:block">
          <ThemeToggle />
        </div>
        <div className="relative">
          <button
            type="button"
            onClick={() => setMenu((m) => !m)}
            aria-expanded={menu}
            aria-haspopup="menu"
            className="flex items-center gap-3 rounded-full p-0.5 hover:bg-surface-muted md:rounded-lg md:p-1 md:pr-2"
          >
            <span className="grid size-9 place-items-center rounded-full bg-primary-subtle text-xs font-semibold text-primary">{initials(user.name)}</span>
            <span className="hidden text-left md:block">
              <span className="block text-sm font-medium text-fg">{user.name}</span>
              <span className="block text-xs text-fg-muted">{user.role}</span>
            </span>
          </button>
          {menu && (
            <>
              <div className="fixed inset-0 z-10" onClick={() => setMenu(false)} aria-hidden />
              <div role="menu" className="absolute right-0 z-20 mt-2 w-56 rounded-lg border border-line bg-surface p-1.5 shadow-lg">
                <div className="px-3 py-2 md:hidden">
                  <p className="text-sm font-medium text-fg">{user.name}</p>
                  <p className="text-xs text-fg-muted">{user.role}</p>
                </div>
                <button
                  type="button"
                  role="menuitem"
                  onClick={() => {
                    setMenu(false)
                    onPassword()
                  }}
                  className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm text-fg hover:bg-surface-muted"
                >
                  <Lock className="size-4 text-fg-muted" aria-hidden /> Cambiar contraseña
                </button>
                <button type="button" role="menuitem" onClick={onLogout} className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm text-fg hover:bg-surface-muted">
                  <LogOut className="size-4 text-fg-muted" aria-hidden /> Cerrar sesión
                </button>
              </div>
            </>
          )}
        </div>
      </div>
    </header>
  )
}

export function Shell({ path, title, subtitle, children }: { path: string; title?: string; subtitle?: string; children: ReactNode }) {
  const { session, logout } = useSession()
  const [more, setMore] = useState(false)
  const [passwordOpen, setPasswordOpen] = useState(false)
  if (!session) return null

  const role = session.role
  const items = role === 'admin' ? ADMIN_NAV : MEMBER_NAV
  const current = items.find((i) => isActive(i, path, items))
  const user =
    role === 'admin'
      ? { name: session.name, role: 'Administrador del sitio' }
      : { name: session.name, role: `Miembro · Socio ${session.memberNumber ?? '—'}` }

  const tabs = role === 'admin' ? items.slice(0, 4) : items
  const overflow = role === 'admin' ? items.slice(4) : []

  return (
    <div className="min-h-dvh md:flex">
      <Sidebar items={items} path={path} role={role} onLogout={logout} />
      <Rail items={items} path={path} onLogout={logout} />
      <div className="flex min-w-0 flex-1 flex-col">
        <Topbar title={title ?? current?.label ?? ''} subtitle={subtitle ?? current?.subtitle ?? ''} user={user} onLogout={logout} onPassword={() => setPasswordOpen(true)} />
        <main className="mx-auto w-full max-w-[1400px] flex-1 space-y-6 px-4 pt-5 pb-28 sm:px-6 sm:pt-6 md:pb-10 lg:px-8 lg:pt-8">
          {role === 'member' && (
            <div className="md:block lg:hidden">
              <p className="flex items-center gap-2 rounded-md bg-neutral-bg px-3 py-2 text-xs text-neutral-fg">
                <Lock className="size-3.5 shrink-0" aria-hidden /> Acceso de solo lectura · solo ves tu propia información.
              </p>
            </div>
          )}
          {children}
        </main>
      </div>
      <BottomTabs items={tabs} path={path} overflow={overflow} onMore={() => setMore(true)} />
      <Modal open={more} onClose={() => setMore(false)} title="Más opciones">
        <div className="space-y-1">
          {overflow.map((item) => (
            <button
              key={item.to}
              type="button"
              onClick={() => {
                setMore(false)
                navigate(item.to)
              }}
              className="flex w-full items-center gap-3 rounded-lg px-3 py-3 text-left text-sm font-medium text-fg hover:bg-surface-muted"
            >
              <span className="grid size-9 place-items-center rounded-md bg-primary-subtle text-primary">
                <item.icon className="size-5" aria-hidden />
              </span>
              <span>
                {item.label}
                <span className="block text-xs font-normal text-fg-muted">{item.subtitle}</span>
              </span>
            </button>
          ))}
          <button type="button" onClick={logout} className="flex w-full items-center gap-3 rounded-lg px-3 py-3 text-left text-sm font-medium text-danger-fg hover:bg-danger-bg">
            <span className="grid size-9 place-items-center rounded-md bg-danger-bg">
              <LogOut className="size-5" aria-hidden />
            </span>
            Cerrar sesión
          </button>
        </div>
      </Modal>
      <PasswordModal open={passwordOpen} onClose={() => setPasswordOpen(false)} />
    </div>
  )
}
