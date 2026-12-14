import { Moon, Sun } from 'lucide-react'
import { cx } from '../lib/format'
import { useTheme, type Theme } from '../store/theme'

const OPTIONS: { value: Theme; label: string; Icon: typeof Sun }[] = [
  { value: 'light', label: 'Claro', Icon: Sun },
  { value: 'dark', label: 'Oscuro', Icon: Moon },
]

/** Interruptor de tema. `compact` muestra solo iconos (móvil). */
export function ThemeToggle({ compact = false }: { compact?: boolean }) {
  const { theme, setTheme } = useTheme()
  return (
    <div role="radiogroup" aria-label="Tema de la interfaz" className="flex shrink-0 rounded-full border border-line bg-surface-muted p-0.5">
      {OPTIONS.map(({ value, label, Icon }) => {
        const active = theme === value
        return (
          <button
            key={value}
            type="button"
            role="radio"
            aria-checked={active}
            aria-label={`Tema ${label.toLowerCase()}`}
            title={`Tema ${label.toLowerCase()}`}
            onClick={() => setTheme(value)}
            className={cx(
              'flex h-8 items-center gap-1.5 rounded-full text-xs font-medium transition-colors',
              compact ? 'w-8 justify-center' : 'px-3',
              active ? 'bg-surface text-fg shadow-sm ring-1 ring-line' : 'text-fg-muted hover:text-fg',
            )}
          >
            <Icon className={cx('size-4', active && (value === 'dark' ? 'text-sidebar-accent' : 'text-pending-fg'))} aria-hidden />
            {!compact && label}
          </button>
        )
      })}
    </div>
  )
}
