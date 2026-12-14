import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import type { ChargeView } from '../domain/ledger'
import type { FinanceData, PaymentMethod, Result } from '../domain/types'
import {
  ApiError,
  centsToDecimal,
  decimalToCents,
  financeApi,
  mapApiCharge,
  mapApiChargeView,
  mapApiExpense,
  mapApiMember,
  mapApiPayments,
  toApiPaymentMethod,
  type ApiDashboardSummary,
} from '../lib/api'
import { fmtMoney, periodLabel } from '../lib/format'
import { useSession } from './session'

const EMPTY_DATA: FinanceData = {
  version: 2,
  members: [],
  charges: [],
  payments: [],
  expenses: [],
  opening: { amount: 0, date: '' },
  seq: { ordinary: 0, extra: 0, receipt: 0, expense: 0, member: 0 },
}

export interface NewMemberInput {
  name: string
  email: string
  monthlyFee: number
  password?: string
}

export interface NewPayment {
  memberId: number
  chargeId: number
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
  target: 'all' | string
}

function fail(error: string): Result {
  return { ok: false, error }
}

function errorOf(err: unknown, fallback: string): Result {
  if (err instanceof ApiError) return fail(err.message)
  return fail(fallback)
}

function useFinanceState() {
  const { session } = useSession()
  const isAdmin = session?.role === 'admin'

  const [data, setData] = useState<FinanceData>(EMPTY_DATA)
  const [chargeViews, setChargeViews] = useState<ChargeView[]>([])
  const [dashboard, setDashboard] = useState<ApiDashboardSummary | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const reload = useCallback(async () => {
    if (!isAdmin) return
    setLoading(true)
    setError(null)
    try {
      const [dash, membersRaw, chargesRaw, paymentsRaw, expensesRes] = await Promise.all([
        financeApi.getDashboard(),
        financeApi.listMembers(),
        financeApi.listCharges(),
        financeApi.listPayments(),
        financeApi.listExpenses(),
      ])
      setDashboard(dash)
      setChargeViews(chargesRaw.map(mapApiChargeView))
      setData({
        version: 2,
        members: membersRaw.map(mapApiMember),
        charges: chargesRaw.map(mapApiCharge),
        payments: mapApiPayments(paymentsRaw),
        expenses: expensesRes.expenses.map(mapApiExpense),
        opening: { amount: 0, date: '' },
        seq: { ordinary: 0, extra: 0, receipt: 0, expense: 0, member: 0 },
      })
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'No se pudieron cargar los datos financieros.')
    } finally {
      setLoading(false)
    }
  }, [isAdmin])

  useEffect(() => {
    if (!isAdmin) {
      setData(EMPTY_DATA)
      setChargeViews([])
      setDashboard(null)
      setError(null)
      return
    }
    void reload()
  }, [isAdmin, reload])

  const addMember = useCallback(
    async (input: NewMemberInput): Promise<Result> => {
      try {
        const created = await financeApi.createMember({
          nombre_completo: input.name.trim(),
          correo: input.email.trim().toLowerCase(),
          password: input.password || undefined,
          cuota_mensual_base: centsToDecimal(input.monthlyFee),
        })
        await reload()
        return { ok: true, message: `Miembro ${created.numero_socio} · ${created.nombre_completo} registrado.` }
      } catch (err) {
        return errorOf(err, 'No se pudo registrar el miembro.')
      }
    },
    [reload],
  )

  const updateMember = useCallback(
    async (id: string, patch: { monthlyFee: number; active: boolean }): Promise<Result> => {
      try {
        await financeApi.updateMember(Number(id), {
          cuota_mensual_base: centsToDecimal(patch.monthlyFee),
          activo: patch.active,
        })
        await reload()
        return { ok: true, message: 'Miembro actualizado.' }
      } catch (err) {
        return errorOf(err, 'No se pudo actualizar el miembro.')
      }
    },
    [reload],
  )

  const generateMonthly = useCallback(
    async (period: string, dueDate: string): Promise<Result> => {
      try {
        const created = await financeApi.generateMonthlyCharges(period, dueDate)
        const total = created.reduce((acc, c) => acc + decimalToCents(c.monto_total), 0)
        await reload()
        return { ok: true, message: `Se generaron ${created.length} cuotas de ${periodLabel(period)} por ${fmtMoney(total)}.` }
      } catch (err) {
        return errorOf(err, 'No se pudieron generar las cuotas mensuales.')
      }
    },
    [reload],
  )

  const createExtraordinary = useCallback(
    async (input: NewExtraCharge): Promise<Result> => {
      try {
        const created = await financeApi.createExtraordinaryCharges({
          concepto: input.concept.trim(),
          categoria: input.category,
          monto_total: centsToDecimal(input.amount),
          fecha_emision: input.issuedAt,
          fecha_vencimiento: input.dueDate,
          id_usuario: input.target === 'all' ? null : Number(input.target),
        })
        await reload()
        return {
          ok: true,
          message:
            created.length === 1
              ? `Cargo ${created[0].folio} emitido a ${created[0].nombre_completo}.`
              : `Cargo emitido a ${created.length} miembros por ${fmtMoney(input.amount * created.length)}.`,
        }
      } catch (err) {
        return errorOf(err, 'No se pudo emitir el cargo extraordinario.')
      }
    },
    [reload],
  )

  const registerPayment = useCallback(
    async (input: NewPayment): Promise<Result> => {
      try {
        const montoStr = centsToDecimal(input.amount)
        const created = await financeApi.registerPayment({
          id_usuario: input.memberId,
          monto_total_recibido: montoStr,
          metodo_pago: toApiPaymentMethod(input.method),
          referencia: input.reference.trim(),
          detalles: [{ id_cargo: input.chargeId, monto_abonado: montoStr }],
        })
        await reload()
        return { ok: true, message: `Recibo ${created.recibo} registrado por ${fmtMoney(input.amount)}.` }
      } catch (err) {
        return errorOf(err, 'No se pudo registrar el abono.')
      }
    },
    [reload],
  )

  const registerExpense = useCallback(
    async (input: NewExpense): Promise<Result> => {
      try {
        await financeApi.registerExpense({
          concepto: input.concept.trim(),
          categoria: input.category,
          monto: centsToDecimal(input.amount),
          fecha_egreso: input.date,
          comprobante_ref: input.folio.trim(),
          metodo_pago: toApiPaymentMethod(input.method),
        })
        await reload()
        return { ok: true, message: `Egreso ${input.folio.trim()} registrado por ${fmtMoney(input.amount)}.` }
      } catch (err) {
        return errorOf(err, 'No se pudo registrar el egreso.')
      }
    },
    [reload],
  )

  const globalBalance = useMemo(
    () => ({
      collected: decimalToCents(dashboard?.global.total_ingresos),
      spent: decimalToCents(dashboard?.global.total_egresos),
      available: decimalToCents(dashboard?.global.saldo_acumulado_global),
      paymentsCount: dashboard?.global.pagos_count ?? 0,
      expensesCount: dashboard?.global.egresos_count ?? 0,
      receivable: decimalToCents(dashboard?.global.adeudo_por_cobrar),
      openCount: dashboard?.global.cargos_abiertos_count ?? 0,
    }),
    [dashboard],
  )

  return useMemo(
    () => ({
      data,
      chargeViews,
      dashboard,
      globalBalance,
      loading,
      error,
      reload,
      addMember,
      updateMember,
      generateMonthly,
      createExtraordinary,
      registerPayment,
      registerExpense,
    }),
    [
      data,
      chargeViews,
      dashboard,
      globalBalance,
      loading,
      error,
      reload,
      addMember,
      updateMember,
      generateMonthly,
      createExtraordinary,
      registerPayment,
      registerExpense,
    ],
  )
}

export type FinanceStore = ReturnType<typeof useFinanceState>
const Ctx = createContext<FinanceStore | null>(null)

export function FinanceProvider({ children }: { children: ReactNode }) {
  const store = useFinanceState()
  return <Ctx.Provider value={store}>{children}</Ctx.Provider>
}

export function useFinanceStore() {
  const ctx = useContext(Ctx)
  if (!ctx) throw new Error('useFinanceStore fuera de FinanceProvider')
  return ctx
}
