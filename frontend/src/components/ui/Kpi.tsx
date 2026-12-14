import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { cx } from '../../lib/format'

export type KpiTone = 'neutral' | 'income' | 'expense' | 'alert'
const tones: Record<KpiTone, string> = {
  neutral: 'bg-primary-subtle text-primary',
  income: 'bg-paid-bg text-paid-fg',
  expense: 'bg-danger-bg text-danger-fg',
  alert: 'bg-pending-bg text-pending-fg',
}

export function Kpi({ tone = 'neutral', icon: Icon, label, value, note }: { tone?: KpiTone; icon: LucideIcon; label: string; value: string; note?: string }) {
  return (
    <div className="min-w-0 rounded-xl border border-line bg-surface p-4 sm:p-5">
      <div className="flex items-center gap-3">
        <span className={cx('grid size-9 shrink-0 place-items-center rounded-md', tones[tone])}>
          <Icon className="size-5" aria-hidden />
        </span>
        <span className="text-sm font-medium text-fg-muted">{label}</span>
      </div>
      <p className="mt-3 truncate text-2xl font-bold tracking-tight text-fg tabular-nums lg:text-[28px]">{value}</p>
      {note && <p className="mt-1 text-xs text-fg-muted">{note}</p>}
    </div>
  )
}

export function KpiGrid({ children, cols = 4 }: { children: ReactNode; cols?: 3 | 4 }) {
  return (
    <div className={cx('grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4', cols === 4 ? 'xl:grid-cols-4' : 'lg:grid-cols-3')}>
      {children}
    </div>
  )
}
