import type { ReactNode } from 'react'
import { cx } from '../../lib/format'
import { EmptyState } from './Card'

export interface Column<T> {
  key: string
  header: ReactNode
  render: (row: T) => ReactNode
  align?: 'left' | 'right'
  /** Clases extra para th/td, p. ej. 'hidden lg:table-cell' para ocultar en pantallas medianas. */
  className?: string
}

interface Props<T> {
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string
  /** Render alterno en móvil (< 768 px): las tablas se convierten en tarjetas. */
  mobile?: (row: T) => ReactNode
  footer?: { cells: ReactNode[]; mobile?: ReactNode }
  empty?: string
  caption?: string
}

export function DataTable<T>({ columns, rows, rowKey, mobile, footer, empty = 'Sin registros.', caption }: Props<T>) {
  if (rows.length === 0) return <EmptyState>{empty}</EmptyState>
  return (
    <>
      <div className={cx('overflow-x-auto rounded-lg border border-line', mobile && 'hidden md:block')}>
        <table className="w-full border-collapse text-sm">
          {caption && <caption className="sr-only">{caption}</caption>}
          <thead className="bg-surface-muted">
            <tr>
              {columns.map((c) => (
                <th
                  key={c.key}
                  scope="col"
                  className={cx(
                    'px-4 py-2.5 text-xs font-medium whitespace-nowrap text-fg-muted',
                    c.align === 'right' ? 'text-right' : 'text-left',
                    c.className,
                  )}
                >
                  {c.header}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={rowKey(r)} className="border-t border-line bg-surface hover:bg-surface-muted/60">
                {columns.map((c) => (
                  <td key={c.key} className={cx('px-4 py-3 align-middle text-fg', c.align === 'right' && 'text-right tabular-nums', c.className)}>
                    {c.render(r)}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
          {footer && (
            <tfoot>
              <tr className="border-t border-line bg-surface-muted font-semibold">
                {footer.cells.map((cell, i) => (
                  <td
                    key={i}
                    className={cx('px-4 py-3 text-fg', columns[i]?.align === 'right' && 'text-right tabular-nums', columns[i]?.className)}
                  >
                    {cell}
                  </td>
                ))}
              </tr>
            </tfoot>
          )}
        </table>
      </div>
      {mobile && (
        <ul className="space-y-2.5 md:hidden">
          {rows.map((r) => (
            <li key={rowKey(r)} className="rounded-lg border border-line bg-surface p-4">
              {mobile(r)}
            </li>
          ))}
          {footer?.mobile && <li className="rounded-lg border border-line bg-surface-muted p-4 font-semibold">{footer.mobile}</li>}
        </ul>
      )}
    </>
  )
}

/** Fila "etiqueta — valor" para las tarjetas móviles. */
export function MobileRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-3 text-sm">
      <span className="text-fg-muted">{label}</span>
      <span className="text-right text-fg tabular-nums">{children}</span>
    </div>
  )
}
