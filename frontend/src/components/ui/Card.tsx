import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { cx } from '../../lib/format'

export function Card({
  title,
  description,
  actions,
  children,
  className,
}: {
  title?: ReactNode
  description?: ReactNode
  actions?: ReactNode
  children?: ReactNode
  className?: string
}) {
  return (
    <section className={cx('rounded-xl border border-line bg-surface p-4 sm:p-6', className)}>
      {(title || actions) && (
        <header className="mb-4 flex flex-wrap items-start gap-3">
          <div className="min-w-0 flex-1">
            {title && <h2 className="text-base font-semibold text-fg">{title}</h2>}
            {description && <p className="mt-0.5 text-xs text-fg-muted">{description}</p>}
          </div>
          {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
        </header>
      )}
      {children}
    </section>
  )
}

export function PageHeader({ title, description, actions }: { title: string; description?: ReactNode; actions?: ReactNode }) {
  return (
    <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1">
        <h1 className="text-xl font-semibold tracking-tight text-fg sm:text-2xl">{title}</h1>
        {description && <p className="mt-1 text-sm text-fg-muted">{description}</p>}
      </div>
      {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
    </div>
  )
}

type NoteTone = 'info' | 'warning' | 'danger' | 'neutral' | 'success'
const noteTones: Record<NoteTone, { box: string; icon: string }> = {
  info: { box: 'bg-partial-bg', icon: 'text-partial-fg' },
  warning: { box: 'bg-pending-bg', icon: 'text-pending-fg' },
  danger: { box: 'bg-danger-bg', icon: 'text-danger-fg' },
  neutral: { box: 'bg-neutral-bg', icon: 'text-neutral-fg' },
  success: { box: 'bg-paid-bg', icon: 'text-paid-fg' },
}

export function Note({ tone = 'info', icon: Icon, title, children }: { tone?: NoteTone; icon: LucideIcon; title?: string; children: ReactNode }) {
  const t = noteTones[tone]
  return (
    <div className={cx('flex gap-2.5 rounded-md px-3.5 py-3', t.box)}>
      <Icon className={cx('mt-0.5 size-4 shrink-0', t.icon)} aria-hidden />
      <div className="min-w-0 text-xs text-fg">
        {title && <p className={cx('mb-0.5 font-medium', t.icon)}>{title}</p>}
        {children}
      </div>
    </div>
  )
}

export function EmptyState({ children }: { children: ReactNode }) {
  return <p className="rounded-lg border border-dashed border-line px-4 py-8 text-center text-sm text-fg-muted">{children}</p>
}
