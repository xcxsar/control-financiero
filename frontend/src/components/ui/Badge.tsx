import { cx } from '../../lib/format'

export type BadgeKind = 'PENDIENTE' | 'PARCIAL' | 'LIQUIDADO' | 'Activo' | 'Inactivo' | 'Solo lectura' | 'Ingreso' | 'Egreso'

const tones: Record<BadgeKind, string> = {
  PENDIENTE: 'bg-pending-bg text-pending-fg',
  PARCIAL: 'bg-partial-bg text-partial-fg',
  LIQUIDADO: 'bg-paid-bg text-paid-fg',
  Activo: 'bg-paid-bg text-paid-fg',
  Inactivo: 'bg-neutral-bg text-neutral-fg',
  'Solo lectura': 'bg-neutral-bg text-neutral-fg',
  Ingreso: 'bg-paid-bg text-paid-fg',
  Egreso: 'bg-danger-bg text-danger-fg',
}

export function Badge({ kind, className }: { kind: BadgeKind; className?: string }) {
  return (
    <span
      className={cx(
        'inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap',
        tones[kind],
        className,
      )}
    >
      <span className="size-1.5 rounded-full bg-current" aria-hidden />
      {kind}
    </span>
  )
}
