import type { Charge, ChargeStatus, Expense, FinanceData, Member, Payment } from './types'

export const sum = (xs: number[]) => xs.reduce((a, b) => a + b, 0)
export const dateKeyOf = (iso: string) => iso.slice(0, 10)

export function statusOf(amount: number, paid: number): ChargeStatus {
  if (paid <= 0) return 'PENDIENTE'
  if (paid >= amount) return 'LIQUIDADO'
  return 'PARCIAL'
}

export interface ChargeView extends Charge {
  paid: number
  balance: number
  status: ChargeStatus
}

export function paidByCharge(payments: Payment[]) {
  const map = new Map<string, number>()
  for (const p of payments) map.set(p.chargeId, (map.get(p.chargeId) ?? 0) + p.amount)
  return map
}

export function buildChargeViews(data: FinanceData): ChargeView[] {
  const paid = paidByCharge(data.payments)
  return data.charges.map((c) => {
    const p = paid.get(c.id) ?? 0
    return { ...c, paid: p, balance: c.amount - p, status: statusOf(c.amount, p) }
  })
}

export function totals(data: FinanceData) {
  const collected = sum(data.payments.map((p) => p.amount))
  const spent = sum(data.expenses.map((e) => e.amount))
  return { collected, spent, available: data.opening.amount + collected - spent }
}

export function balancesByMember(views: ChargeView[]) {
  const map = new Map<string, number>()
  for (const v of views) map.set(v.memberId, (map.get(v.memberId) ?? 0) + v.balance)
  return map
}

export function monthlyFlow(data: FinanceData, periods: string[]) {
  return periods.map((period) => ({
    period,
    income: sum(data.payments.filter((p) => p.createdAt.startsWith(period)).map((p) => p.amount)),
    expense: sum(data.expenses.filter((e) => e.date.startsWith(period)).map((e) => e.amount)),
  }))
}

/* ---------------------------- Generación de cuotas --------------------------- */

export function previewMonthly(data: FinanceData, period: string) {
  const existing = new Set(
    data.charges.filter((c) => c.type === 'ORDINARIA' && c.period === period).map((c) => c.memberId),
  )
  const active = data.members.filter((m) => m.active)
  const targets = active.filter((m) => !existing.has(m.id))
  const skipped = active.filter((m) => existing.has(m.id))
  return { targets, skipped, total: sum(targets.map((m) => m.monthlyFee)) }
}

/* -------------------------------- Corte de caja ------------------------------ */

export interface Group {
  key: string
  label: string
  count: number
  amount: number
}

function group<T>(items: T[], keyOf: (t: T) => string, labelOf: (t: T) => string, amountOf: (t: T) => number) {
  const map = new Map<string, Group>()
  for (const it of items) {
    const key = keyOf(it)
    const g = map.get(key) ?? { key, label: labelOf(it), count: 0, amount: 0 }
    g.count += 1
    g.amount += amountOf(it)
    map.set(key, g)
  }
  return [...map.values()].sort((a, b) => b.amount - a.amount)
}

export interface IncomeLine extends Payment {
  member: Member
  charge: Charge
}

export interface CashCut {
  start: string
  end: string
  /** a) Fondo disponible justo antes de la fecha inicial */
  opening: number
  /** b) */
  totalIn: number
  /** c) */
  totalOut: number
  /** d) Flujo neto del periodo */
  net: number
  /** Saldo final en caja = a + d */
  closing: number
  incomes: IncomeLine[]
  expenses: Expense[]
  byMethod: Group[]
  byConcept: Group[]
  byType: Group[]
  byMember: Group[]
  byCategory: Group[]
}

export function computeCashCut(data: FinanceData, start: string, end: string): CashCut {
  const members = new Map(data.members.map((m) => [m.id, m]))
  const charges = new Map(data.charges.map((c) => [c.id, c]))

  const prevIn = sum(data.payments.filter((p) => dateKeyOf(p.createdAt) < start).map((p) => p.amount))
  const prevOut = sum(data.expenses.filter((e) => e.date < start).map((e) => e.amount))
  const opening = data.opening.amount + prevIn - prevOut

  const incomes: IncomeLine[] = data.payments
    .filter((p) => {
      const k = dateKeyOf(p.createdAt)
      return k >= start && k <= end
    })
    .sort((a, b) => a.createdAt.localeCompare(b.createdAt))
    .map((p) => ({ ...p, member: members.get(p.memberId)!, charge: charges.get(p.chargeId)! }))

  const expenses = data.expenses
    .filter((e) => e.date >= start && e.date <= end)
    .sort((a, b) => (a.date + a.createdAt).localeCompare(b.date + b.createdAt))

  const totalIn = sum(incomes.map((i) => i.amount))
  const totalOut = sum(expenses.map((e) => e.amount))
  const net = totalIn - totalOut

  return {
    start,
    end,
    opening,
    totalIn,
    totalOut,
    net,
    closing: opening + net,
    incomes,
    expenses,
    byMethod: group(incomes, (i) => i.method, (i) => i.method, (i) => i.amount),
    byType: group(
      incomes,
      (i) => i.charge.type,
      (i) => (i.charge.type === 'ORDINARIA' ? 'Cuotas ordinarias' : 'Cargos extraordinarios'),
      (i) => i.amount,
    ),
    byConcept: group(incomes, (i) => i.charge.concept, (i) => i.charge.concept, (i) => i.amount),
    byMember: group(incomes, (i) => i.memberId, (i) => `${i.member.number} · ${i.member.name}`, (i) => i.amount),
    byCategory: group(expenses, (e) => e.category, (e) => e.category, (e) => e.amount),
  }
}

/* ------------------------------ Estado de cuenta ----------------------------- */

export interface Statement {
  member: Member
  ordinary: ChargeView[]
  extraordinary: ChargeView[]
  payments: (Payment & { charge: Charge })[]
  charged: number
  paid: number
  balance: number
  openCount: number
  lastPayment?: Payment
}

/**
 * Construye el estado de cuenta de UN miembro. Solo filtra por memberId;
 * quién puede pedir qué miembro lo decide la capa de acceso (store/access.ts).
 */
export function buildStatement(data: FinanceData, memberId: string): Statement | null {
  const member = data.members.find((m) => m.id === memberId)
  if (!member) return null
  const charges = new Map(data.charges.map((c) => [c.id, c]))
  const views = buildChargeViews(data).filter((v) => v.memberId === memberId)
  const ordinary = views
    .filter((v) => v.type === 'ORDINARIA')
    .sort((a, b) => (b.period ?? '').localeCompare(a.period ?? ''))
  const extraordinary = views.filter((v) => v.type === 'EXTRAORDINARIA').sort((a, b) => b.issuedAt.localeCompare(a.issuedAt))
  const payments = data.payments
    .filter((p) => p.memberId === memberId)
    .sort((a, b) => b.createdAt.localeCompare(a.createdAt))
    .map((p) => ({ ...p, charge: charges.get(p.chargeId)! }))
  return {
    member,
    ordinary,
    extraordinary,
    payments,
    charged: sum(views.map((v) => v.amount)),
    paid: sum(views.map((v) => v.paid)),
    balance: sum(views.map((v) => v.balance)),
    openCount: views.filter((v) => v.balance > 0).length,
    lastPayment: payments[0],
  }
}
