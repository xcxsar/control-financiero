import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { buildSeed, DATA_VERSION } from '../data/seed'
import { buildChargeViews, previewMonthly, totals } from '../domain/ledger'
import type { Charge, FinanceData, PaymentMethod, Result } from '../domain/types'
import { fmtMoney, localDateKey, localDateTime, periodLabel } from '../lib/format'

const KEY = 'cf-data'

function load(): FinanceData {
  try {
    const raw = localStorage.getItem(KEY)
    if (raw) {
      const d = JSON.parse(raw) as FinanceData
      if (d.version === DATA_VERSION) return d
    }
  } catch {
    /* datos corruptos: se regenera la demo */
  }
  return buildSeed()
}

const uid = () => crypto.randomUUID()
const fail = (error: string): Result => ({ ok: false, error })

export interface NewPayment {
  chargeId: string
  amount: number
  method: PaymentMethod
  reference: string
}
export interface NewExpense {
  concept: string
  category: string
  date: string
  amount: number
  folio: string
  method: PaymentMethod
}
export interface NewExtraCharge {
  concept: string
  category: string
  amount: number
  issuedAt: string
  dueDate: string
  /** 'all' = todo el padrón activo */
  target: 'all' | string
}

function useFinanceState() {
  const [data, setData] = useState<FinanceData>(load)
  useEffect(() => {
    localStorage.setItem(KEY, JSON.stringify(data))
  }, [data])

  const addMember = useCallback(
    (input: { name: string; email: string; monthlyFee: number }): Result => {
      const name = input.name.trim()
      const email = input.email.trim().toLowerCase()
      if (name.length < 3) return fail('Escribe el nombre completo.')
      if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(email)) return fail('El correo no es válido.')
      if (data.members.some((m) => m.email === email)) return fail('Ya existe un miembro con ese correo.')
      if (input.monthlyFee <= 0) return fail('La cuota mensual debe ser mayor a cero.')
      const n = data.seq.member + 1
      setData((d) => ({
        ...d,
        seq: { ...d.seq, member: n },
        members: [
          ...d.members,
          { id: uid(), number: String(n).padStart(4, '0'), name, email, monthlyFee: input.monthlyFee, active: true, joinedAt: localDateKey() },
        ],
      }))
      return { ok: true, message: `Miembro ${String(n).padStart(4, '0')} · ${name} registrado.` }
    },
    [data],
  )

  const updateMember = useCallback((id: string, patch: { monthlyFee: number; active: boolean }): Result => {
    if (patch.monthlyFee <= 0) return fail('La cuota mensual debe ser mayor a cero.')
    setData((d) => ({ ...d, members: d.members.map((m) => (m.id === id ? { ...m, ...patch } : m)) }))
    return { ok: true, message: 'Miembro actualizado.' }
  }, [])

  const generateMonthly = useCallback(
    (period: string, dueDate: string): Result => {
      if (!/^\d{4}-\d{2}$/.test(period)) return fail('Selecciona un periodo válido.')
      if (!dueDate) return fail('Indica la fecha de vencimiento.')
      const { targets, total } = previewMonthly(data, period)
      if (targets.length === 0) return fail(`Todos los miembros activos ya tienen cuota de ${periodLabel(period)}.`)
      let n = data.seq.ordinary
      const [y, mo] = period.split('-')
      const created: Charge[] = targets.map((m) => ({
        id: uid(),
        folio: `C-${String(++n).padStart(5, '0')}`,
        memberId: m.id,
        type: 'ORDINARIA',
        concept: `Cuota ordinaria ${periodLabel(period).slice(0, 3).toLowerCase()} ${y}`,
        category: 'Cuota mensual',
        period,
        amount: m.monthlyFee,
        issuedAt: `${y}-${mo}-01`,
        dueDate,
      }))
      setData((d) => ({ ...d, charges: [...d.charges, ...created], seq: { ...d.seq, ordinary: n } }))
      return { ok: true, message: `Se generaron ${created.length} cuotas de ${periodLabel(period)} por ${fmtMoney(total)}.` }
    },
    [data],
  )

  const createExtraordinary = useCallback(
    (input: NewExtraCharge): Result => {
      const concept = input.concept.trim()
      if (concept.length < 3) return fail('Describe el concepto del cargo.')
      if (input.amount <= 0) return fail('El monto debe ser mayor a cero.')
      if (!input.issuedAt || !input.dueDate) return fail('Indica las fechas de emisión y vencimiento.')
      if (input.dueDate < input.issuedAt) return fail('El vencimiento no puede ser anterior a la emisión.')
      const targets =
        input.target === 'all' ? data.members.filter((m) => m.active) : data.members.filter((m) => m.id === input.target)
      if (targets.length === 0) return fail('Selecciona a qué miembro se asigna el cargo.')
      let n = data.seq.extra
      const created: Charge[] = targets.map((m) => ({
        id: uid(),
        folio: `X-${String(++n).padStart(5, '0')}`,
        memberId: m.id,
        type: 'EXTRAORDINARIA',
        concept,
        category: input.category,
        amount: input.amount,
        issuedAt: input.issuedAt,
        dueDate: input.dueDate,
      }))
      setData((d) => ({ ...d, charges: [...d.charges, ...created], seq: { ...d.seq, extra: n } }))
      return {
        ok: true,
        message:
          created.length === 1
            ? `Cargo ${created[0].folio} emitido a ${targets[0].name}.`
            : `Cargo emitido a ${created.length} miembros por ${fmtMoney(input.amount * created.length)}.`,
      }
    },
    [data],
  )

  /** Registra un abono. Valida contra el saldo insoluto del cargo; el registro resultante es inmutable. */
  const registerPayment = useCallback(
    (input: NewPayment, registeredBy: string): Result => {
      const view = buildChargeViews(data).find((c) => c.id === input.chargeId)
      if (!view) return fail('El cargo seleccionado no existe.')
      if (!Number.isInteger(input.amount) || input.amount <= 0) return fail('El monto del abono debe ser mayor a cero.')
      if (input.amount > view.balance)
        return fail(`El monto excede el saldo insoluto del cargo (${fmtMoney(view.balance)}).`)
      if (input.method !== 'Efectivo' && input.reference.trim().length < 3)
        return fail('Captura la referencia del pago (SPEI, autorización, etc.).')
      const n = data.seq.receipt + 1
      const receipt = `R-${n}`
      const payment = Object.freeze({
        id: uid(),
        receipt,
        chargeId: view.id,
        memberId: view.memberId,
        amount: input.amount,
        method: input.method,
        reference: input.reference.trim() || (input.method === 'Efectivo' ? 'Caja 01' : ''),
        createdAt: localDateTime(),
        registeredBy,
      })
      setData((d) => ({ ...d, payments: [...d.payments, payment], seq: { ...d.seq, receipt: n } }))
      const newBalance = view.balance - input.amount
      return {
        ok: true,
        message:
          newBalance === 0
            ? `Recibo ${receipt}: cargo ${view.folio} LIQUIDADO.`
            : `Recibo ${receipt}: saldo restante ${fmtMoney(newBalance)} (PARCIAL).`,
      }
    },
    [data],
  )

  const registerExpense = useCallback(
    (input: NewExpense, registeredBy: string): Result => {
      const concept = input.concept.trim()
      if (concept.length < 3) return fail('Describe el concepto del egreso.')
      if (!input.date) return fail('Indica la fecha del egreso.')
      if (input.date > localDateKey()) return fail('La fecha no puede ser futura.')
      if (!Number.isInteger(input.amount) || input.amount <= 0) return fail('El monto debe ser mayor a cero.')
      if (input.folio.trim().length < 2) return fail('Captura el folio o número de comprobante.')
      const { available } = totals(data)
      if (input.amount > available) return fail(`Fondos insuficientes: el saldo disponible es ${fmtMoney(available)}.`)
      const n = data.seq.expense + 1
      const expense = Object.freeze({
        id: uid(),
        folio: input.folio.trim(),
        concept,
        category: input.category,
        date: input.date,
        amount: input.amount,
        method: input.method,
        createdAt: localDateTime(),
        registeredBy,
      })
      setData((d) => ({ ...d, expenses: [...d.expenses, expense], seq: { ...d.seq, expense: n } }))
      return { ok: true, message: `Egreso registrado. Nuevo saldo disponible: ${fmtMoney(available - input.amount)}.` }
    },
    [data],
  )

  const resetDemo = useCallback(() => setData(buildSeed()), [])

  return useMemo(
    () => ({ data, addMember, updateMember, generateMonthly, createExtraordinary, registerPayment, registerExpense, resetDemo }),
    [data, addMember, updateMember, generateMonthly, createExtraordinary, registerPayment, registerExpense, resetDemo],
  )
}

export type FinanceStore = ReturnType<typeof useFinanceState>
const Ctx = createContext<FinanceStore | null>(null)

export function FinanceProvider({ children }: { children: ReactNode }) {
  const store = useFinanceState()
  return <Ctx.Provider value={store}>{children}</Ctx.Provider>
}

/** Uso interno: las páginas deben pasar por los hooks de store/access.ts. */
export function useFinanceStore() {
  const ctx = useContext(Ctx)
  if (!ctx) throw new Error('useFinanceStore fuera de FinanceProvider')
  return ctx
}
