import type { LucideIcon } from 'lucide-react'
import type { ButtonHTMLAttributes } from 'react'
import { cx } from '../../lib/format'

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger'

const variants: Record<ButtonVariant, string> = {
  primary: 'bg-primary text-on-primary hover:bg-primary-hover',
  secondary: 'border border-line bg-surface text-fg hover:bg-surface-muted',
  ghost: 'text-primary hover:bg-primary-subtle',
  danger: 'bg-danger-bg text-danger-fg hover:brightness-95',
}

export const buttonClass = (variant: ButtonVariant = 'primary', className?: string) =>
  cx(
    'inline-flex h-10 shrink-0 items-center justify-center gap-2 rounded-md px-4 text-sm font-semibold whitespace-nowrap transition-colors',
    'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-50',
    variants[variant],
    className,
  )

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
  icon?: LucideIcon
}

export function Button({ variant = 'primary', icon: Icon, className, children, type = 'button', ...props }: Props) {
  return (
    <button type={type} className={buttonClass(variant, className)} {...props}>
      {Icon && <Icon className="size-4" aria-hidden />}
      {children}
    </button>
  )
}
