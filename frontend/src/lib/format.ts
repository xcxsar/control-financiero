const money = new Intl.NumberFormat('es-MX', {
  style: 'currency',
  currency: 'MXN',
  minimumFractionDigits: 2,
})
const compact = new Intl.NumberFormat('es-MX', {
  notation: 'compact',
  maximumFractionDigits: 1,
})

const MONTHS = [
  'enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio',
  'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre',
]
const MONTHS_SHORT = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic']

export const fmtMoney = (cents: number) => money.format(cents / 100)
export const fmtCompact = (cents: number) => `$${compact.format(cents / 100)}`
export const fmtSigned = (cents: number) => `${cents < 0 ? '−' : '+'}${money.format(Math.abs(cents) / 100)}`

export const pad = (n: number) => String(n).padStart(2, '0')
export const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

export const monthName = (index0: number) => MONTHS[index0]
export const periodLabel = (period: string) => {
  const [y, m] = period.split('-')
  return `${cap(MONTHS[Number(m) - 1])} ${y}`
}
export const periodShort = (period: string) => {
  const [y, m] = period.split('-')
  return `${cap(MONTHS_SHORT[Number(m) - 1])} ${y}`
}
export const monthShort = (period: string) => cap(MONTHS_SHORT[Number(period.split('-')[1]) - 1])

/** "2026-12-05" o "2026-12-05T09:12:37" -> "05/12/2026" */
export const fmtDate = (iso: string) => {
  const [y, m, d] = iso.slice(0, 10).split('-')
  return `${d}/${m}/${y}`
}
export const fmtTime = (iso: string) => iso.slice(11, 19)
export const fmtDateTime = (iso: string) => `${fmtDate(iso)} ${iso.slice(11, 16)}`
export const fmtLongDate = (iso: string) => {
  const [y, m, d] = iso.slice(0, 10).split('-')
  return `${Number(d)} de ${MONTHS[Number(m) - 1]} de ${y}`
}

export const localDateKey = (d = new Date()) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
export const localDateTime = (d = new Date()) =>
  `${localDateKey(d)}T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
export const monthKey = (d = new Date()) => localDateKey(d).slice(0, 7)
export const addMonths = (period: string, delta: number) => {
  const [y, m] = period.split('-').map(Number)
  const d = new Date(y, m - 1 + delta, 1)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}`
}

/** Convierte "1,250.50" / "$300" a centavos. Devuelve null si no es un monto válido (máx. 2 decimales). */
export function parseMoney(input: string): number | null {
  const s = input.replace(/[\s,$]/g, '')
  if (!/^\d+(\.\d{1,2})?$/.test(s)) return null
  return Math.round(Number.parseFloat(s) * 100)
}
export const centsToInput = (cents: number) => (cents / 100).toFixed(2)

export const initials = (name: string) =>
  name
    .split(' ')
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => w[0])
    .join('')
    .toUpperCase()

export const cx = (...c: (string | false | null | undefined)[]) => c.filter(Boolean).join(' ')

export const normalize = (s: string) =>
  s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase()
