import { ChevronDown } from 'lucide-react'
import { useId, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes } from 'react'
import { cx } from '../../lib/format'

export const controlClass =
  'h-10 w-full rounded-md border border-line bg-surface px-3 text-sm text-fg placeholder:text-fg-muted ' +
  'focus:border-primary focus:ring-2 focus:ring-primary/30 focus:outline-none disabled:opacity-60 aria-invalid:border-danger-fg'

interface FieldProps {
  label: string
  hint?: ReactNode
  error?: string | null
  className?: string
  children: (id: string, describedBy?: string) => ReactNode
}

export function Field({ label, hint, error, className, children }: FieldProps) {
  const id = useId()
  const msgId = `${id}-msg`
  return (
    <div className={cx('min-w-0 space-y-1.5', className)}>
      <label htmlFor={id} className="block text-xs font-medium text-fg">
        {label}
      </label>
      {children(id, hint || error ? msgId : undefined)}
      {error ? (
        <p id={msgId} className="text-xs font-medium text-danger-fg">
          {error}
        </p>
      ) : hint ? (
        <p id={msgId} className="text-xs text-fg-muted">
          {hint}
        </p>
      ) : null}
    </div>
  )
}

type InputProps = InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: ReactNode; error?: string | null; fieldClassName?: string }

export function TextField({ label, hint, error, fieldClassName, className, ...props }: InputProps) {
  return (
    <Field label={label} hint={hint} error={error} className={fieldClassName}>
      {(id, d) => <input id={id} aria-describedby={d} aria-invalid={!!error || undefined} className={cx(controlClass, className)} {...props} />}
    </Field>
  )
}

export function MoneyField({ label, hint, error, fieldClassName, ...props }: InputProps) {
  return (
    <Field label={label} hint={hint} error={error} className={fieldClassName}>
      {(id, d) => (
        <div className="relative">
          <span className="pointer-events-none absolute inset-y-0 left-3 flex items-center text-sm font-medium text-fg-muted">$</span>
          <input
            id={id}
            inputMode="decimal"
            autoComplete="off"
            aria-describedby={d}
            aria-invalid={!!error || undefined}
            className={cx(controlClass, 'pl-7 tabular-nums')}
            {...props}
          />
        </div>
      )}
    </Field>
  )
}

type SelectProps = SelectHTMLAttributes<HTMLSelectElement> & { label: string; hint?: ReactNode; error?: string | null; fieldClassName?: string }

export function SelectField({ label, hint, error, fieldClassName, children, ...props }: SelectProps) {
  return (
    <Field label={label} hint={hint} error={error} className={fieldClassName}>
      {(id, d) => (
        <div className="relative">
          <select id={id} aria-describedby={d} aria-invalid={!!error || undefined} className={cx(controlClass, 'appearance-none pr-9')} {...props}>
            {children}
          </select>
          <ChevronDown className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-fg-muted" aria-hidden />
        </div>
      )}
    </Field>
  )
}

export function Segmented<T extends string>({
  label,
  value,
  options,
  onChange,
}: {
  label: string
  value: T
  options: { value: T; label: string }[]
  onChange: (v: T) => void
}) {
  return (
    <div className="space-y-1.5">
      <span className="block text-xs font-medium text-fg">{label}</span>
      <div role="radiogroup" aria-label={label} className="flex gap-1 rounded-md border border-line bg-surface-muted p-1">
        {options.map((o) => (
          <button
            key={o.value}
            type="button"
            role="radio"
            aria-checked={value === o.value}
            onClick={() => onChange(o.value)}
            className={cx(
              'h-8 flex-1 rounded-[5px] px-3 text-sm transition-colors',
              value === o.value ? 'border border-line bg-surface font-semibold text-fg shadow-xs' : 'font-medium text-fg-muted hover:text-fg',
            )}
          >
            {o.label}
          </button>
        ))}
      </div>
    </div>
  )
}
