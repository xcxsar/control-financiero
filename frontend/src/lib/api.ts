import type { CashCut, ChargeView, Statement } from '../domain/ledger'
import type { Charge, Expense, Member, Payment, PaymentMethod } from '../domain/types'

export interface ApiUserProfile {
  id_usuario: number
  numero_socio: string | null
  nombre_completo: string
  correo: string
  rol: 'ADMIN' | 'MIEMBRO'
  cuota_mensual_base: string
  activo: boolean
  fecha_registro: string
}

export interface TokenPair {
  access_token: string
  refresh_token: string
  expires_in: number
}

export interface AuthResponse extends TokenPair {
  user: ApiUserProfile
}

export type ApiPaymentMethod = 'EFECTIVO' | 'TRANSFERENCIA' | 'TARJETA'
export type ApiChargeType = 'CUOTA_MENSUAL' | 'EXTRAORDINARIO'
export type ApiChargeStatus = 'PENDIENTE' | 'PARCIAL' | 'LIQUIDADO'

export interface ApiMemberSummary {
  id_usuario: number
  numero_socio: string
  nombre_completo: string
  correo: string
  cuota_mensual_base: string
  activo: boolean
  fecha_registro: string
  adeudo_total: string
}

export interface ApiCharge {
  id_cargo: number
  folio: string
  id_usuario: number
  numero_socio: string
  nombre_completo: string
  tipo_cargo: ApiChargeType
  concepto: string
  categoria: string
  periodo_mes?: number | null
  periodo_anio?: number | null
  monto_total: string
  monto_pagado: string
  saldo_pendiente: string
  estatus: ApiChargeStatus
  fecha_emision: string
  fecha_vencimiento?: string | null
}

export interface ApiPaymentDetail {
  id_detalle: number
  id_pago: number
  id_cargo: number
  folio_cargo: string
  concepto: string
  tipo_cargo: ApiChargeType
  monto_abonado: string
}

export interface ApiPayment {
  id_pago: number
  recibo: string
  id_usuario: number
  numero_socio: string
  nombre_completo: string
  registrado_por: number
  registrado_por_nombre: string
  fecha_pago: string
  monto_total_recibido: string
  metodo_pago: ApiPaymentMethod
  referencia: string
  detalles: ApiPaymentDetail[]
}

export interface ApiExpense {
  id_egreso: number
  registrado_por: number
  registrado_por_nombre: string
  concepto: string
  categoria: string
  monto: string
  fecha_egreso: string
  comprobante_ref: string
  metodo_pago: ApiPaymentMethod
}

export interface ApiGlobalBalance {
  total_ingresos: string
  total_egresos: string
  saldo_acumulado_global: string
  pagos_count: number
  egresos_count: number
  adeudo_por_cobrar: string
  cargos_abiertos_count: number
}

export interface ApiDashboardSummary {
  global: ApiGlobalBalance
  monthly_flow: { period: string; income: string; expense: string }[]
  current_month: {
    period: string
    total_count: number
    liquidado_count: number
    parcial_count: number
    pendiente_count: number
    por_cobrar: string
  }
  recent_movements: {
    key: string
    kind: 'INGRESO' | 'EGRESO'
    fecha: string
    concepto: string
    detalle: string
    metodo_pago: ApiPaymentMethod
    monto: string
  }[]
}

export interface ApiMonthlyPreview {
  period: string
  targets_count: number
  skipped_count: number
  total_amount: string
}

export interface ApiCashCutGroup {
  key: string
  label: string
  count: number
  amount: string
}

export interface ApiCashCutCalculation {
  fecha_inicio: string
  fecha_fin: string
  saldo_inicial: string
  ingresos_periodo: string
  egresos_periodo: string
  flujo_neto: string
  saldo_final: string
  incomes: {
    id_detalle: number
    id_pago: number
    recibo: string
    fecha_pago: string
    id_usuario: number
    numero_socio: string
    nombre_completo: string
    id_cargo: number
    concepto: string
    tipo_cargo: ApiChargeType
    metodo_pago: ApiPaymentMethod
    referencia: string
    monto: string
  }[]
  expenses: ApiExpense[]
  by_method: ApiCashCutGroup[]
  by_type: ApiCashCutGroup[]
  by_category: ApiCashCutGroup[]
  by_member: ApiCashCutGroup[]
  by_concept: ApiCashCutGroup[]
}

export interface ApiCashCutRecord {
  id_corte: number
  registrado_por: number
  registrado_por_nombre: string
  fecha_inicio: string
  fecha_fin: string
  saldo_inicial: string
  ingresos_periodo: string
  egresos_periodo: string
  saldo_final: string
  fecha_cierre: string
  observaciones: string
}

export interface ApiMemberStatement {
  member: ApiMemberSummary
  charges: ApiCharge[]
  payments: ApiPayment[]
  total_cargado: string
  total_abonado: string
  saldo_pendiente: string
}

/* --------------------- Conversión exacta DECIMAL <-> centavos --------------------- */

export function decimalToCents(raw: string | number | null | undefined): number {
  if (raw === null || raw === undefined) return 0
  const s = String(raw).trim()
  if (!s) return 0
  const neg = s.startsWith('-')
  const clean = neg ? s.slice(1) : s
  const [whole, frac = ''] = clean.split('.')
  const cents = Number(whole || '0') * 100 + Number(frac.padEnd(2, '0').slice(0, 2))
  return neg ? -cents : cents
}

export function centsToDecimal(cents: number): string {
  return (cents / 100).toFixed(2)
}

export function toApiPaymentMethod(m: PaymentMethod): ApiPaymentMethod {
  if (m === 'Efectivo') return 'EFECTIVO'
  if (m === 'Tarjeta') return 'TARJETA'
  return 'TRANSFERENCIA'
}

export function fromApiPaymentMethod(m: ApiPaymentMethod): PaymentMethod {
  if (m === 'EFECTIVO') return 'Efectivo'
  if (m === 'TARJETA') return 'Tarjeta'
  return 'Transferencia'
}

export function mapApiMember(m: ApiMemberSummary): Member {
  return {
    id: String(m.id_usuario),
    number: m.numero_socio || '—',
    name: m.nombre_completo,
    email: m.correo,
    monthlyFee: decimalToCents(m.cuota_mensual_base),
    active: m.activo,
    joinedAt: m.fecha_registro.slice(0, 10),
  }
}

export function mapApiCharge(c: ApiCharge): Charge {
  const period =
    c.periodo_anio && c.periodo_mes ? `${c.periodo_anio}-${String(c.periodo_mes).padStart(2, '0')}` : undefined
  return {
    id: String(c.id_cargo),
    folio: c.folio,
    memberId: String(c.id_usuario),
    type: c.tipo_cargo === 'CUOTA_MENSUAL' ? 'ORDINARIA' : 'EXTRAORDINARIA',
    concept: c.concepto,
    category: c.categoria,
    period,
    amount: decimalToCents(c.monto_total),
    issuedAt: c.fecha_emision,
    dueDate: c.fecha_vencimiento ?? c.fecha_emision,
  }
}

export function mapApiChargeView(c: ApiCharge): ChargeView {
  return {
    ...mapApiCharge(c),
    paid: decimalToCents(c.monto_pagado),
    balance: decimalToCents(c.saldo_pendiente),
    status: c.estatus,
  }
}

export function mapApiPayments(items: ApiPayment[]): Payment[] {
  const out: Payment[] = []
  for (const p of items) {
    if (p.detalles.length === 0) {
      out.push({
        id: String(p.id_pago),
        receipt: p.recibo,
        chargeId: '',
        memberId: String(p.id_usuario),
        amount: decimalToCents(p.monto_total_recibido),
        method: fromApiPaymentMethod(p.metodo_pago),
        reference: p.referencia,
        createdAt: p.fecha_pago.slice(0, 19),
        registeredBy: p.registrado_por_nombre,
      })
      continue
    }
    for (const d of p.detalles) {
      out.push({
        id: `${p.id_pago}-${d.id_detalle}`,
        receipt: p.recibo,
        chargeId: String(d.id_cargo),
        memberId: String(p.id_usuario),
        amount: decimalToCents(d.monto_abonado),
        method: fromApiPaymentMethod(p.metodo_pago),
        reference: p.referencia,
        createdAt: p.fecha_pago.slice(0, 19),
        registeredBy: p.registrado_por_nombre,
      })
    }
  }
  return out
}

export function mapApiExpense(e: ApiExpense): Expense {
  return {
    id: String(e.id_egreso),
    folio: e.comprobante_ref,
    concept: e.concepto,
    category: e.categoria,
    date: e.fecha_egreso.slice(0, 10),
    amount: decimalToCents(e.monto),
    method: fromApiPaymentMethod(e.metodo_pago),
    createdAt: e.fecha_egreso.slice(0, 19),
    registeredBy: e.registrado_por_nombre,
  }
}

export function mapApiStatement(st: ApiMemberStatement): Statement {
  const member = mapApiMember(st.member)
  const chargeMap = new Map<string, Charge>()
  const views = st.charges.map((c) => {
    const view = mapApiChargeView(c)
    chargeMap.set(view.id, view)
    return view
  })
  const ordinary = views.filter((v) => v.type === 'ORDINARIA')
  const extraordinary = views.filter((v) => v.type === 'EXTRAORDINARIA')

  const payments = mapApiPayments(st.payments).map((p) => {
    const found = chargeMap.get(p.chargeId)
    const fallback: Charge = found ?? {
      id: p.chargeId,
      folio: '—',
      memberId: member.id,
      type: 'ORDINARIA',
      concept: 'Cargo aplicado',
      category: 'Cuota mensual',
      amount: p.amount,
      issuedAt: p.createdAt.slice(0, 10),
      dueDate: p.createdAt.slice(0, 10),
    }
    return { ...p, charge: fallback }
  })

  return {
    member,
    ordinary,
    extraordinary,
    payments,
    charged: decimalToCents(st.total_cargado),
    paid: decimalToCents(st.total_abonado),
    balance: decimalToCents(st.saldo_pendiente),
    openCount: views.filter((v) => v.balance > 0).length,
    lastPayment: payments[0],
  }
}

export function mapApiCashCut(c: ApiCashCutCalculation): CashCut {
  const mapGroups = (gs: ApiCashCutGroup[]) =>
    gs.map((g) => ({ key: g.key, label: g.label, count: g.count, amount: decimalToCents(g.amount) }))

  return {
    start: c.fecha_inicio,
    end: c.fecha_fin,
    opening: decimalToCents(c.saldo_inicial),
    totalIn: decimalToCents(c.ingresos_periodo),
    totalOut: decimalToCents(c.egresos_periodo),
    net: decimalToCents(c.flujo_neto),
    closing: decimalToCents(c.saldo_final),
    incomes: c.incomes.map((i) => ({
      id: `${i.id_pago}-${i.id_detalle}`,
      receipt: i.recibo,
      chargeId: String(i.id_cargo),
      memberId: String(i.id_usuario),
      amount: decimalToCents(i.monto),
      method: fromApiPaymentMethod(i.metodo_pago),
      reference: i.referencia,
      createdAt: i.fecha_pago.slice(0, 19),
      registeredBy: '',
      member: {
        id: String(i.id_usuario),
        number: i.numero_socio || '—',
        name: i.nombre_completo,
        email: '',
        monthlyFee: 0,
        active: true,
        joinedAt: '',
      },
      charge: {
        id: String(i.id_cargo),
        folio: '',
        memberId: String(i.id_usuario),
        type: i.tipo_cargo === 'CUOTA_MENSUAL' ? 'ORDINARIA' : 'EXTRAORDINARIA',
        concept: i.concepto,
        category: '',
        amount: decimalToCents(i.monto),
        issuedAt: '',
        dueDate: '',
      },
    })),
    expenses: c.expenses.map(mapApiExpense),
    byMethod: mapGroups(c.by_method),
    byType: mapGroups(c.by_type),
    byCategory: mapGroups(c.by_category),
    byMember: mapGroups(c.by_member),
    byConcept: mapGroups(c.by_concept),
  }
}

/* --------------------- Transporte HTTP y Refresh JWT --------------------- */

interface StoredTokens {
  accessToken: string
  refreshToken: string
}

const TOKENS_KEY = 'cf-auth-tokens'
const API_BASE = (import.meta.env.VITE_API_URL ?? '').replace(/\/$/, '')

export class ApiError extends Error {
  readonly status: number
  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

let unauthorizedHandler: (() => void) | null = null
let refreshInFlight: Promise<TokenPair> | null = null

export function setUnauthorizedHandler(fn: (() => void) | null) {
  unauthorizedHandler = fn
}

export function loadStoredTokens(): StoredTokens | null {
  try {
    const raw = sessionStorage.getItem(TOKENS_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<StoredTokens>
    if (typeof parsed.accessToken === 'string' && typeof parsed.refreshToken === 'string') {
      return { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken }
    }
    return null
  } catch {
    return null
  }
}

export function saveStoredTokens(tokens: TokenPair) {
  sessionStorage.setItem(
    TOKENS_KEY,
    JSON.stringify({ accessToken: tokens.access_token, refreshToken: tokens.refresh_token }),
  )
}

export function clearStoredTokens() {
  sessionStorage.removeItem(TOKENS_KEY)
}

async function parseErrorMessage(res: Response): Promise<string> {
  try {
    const data = (await res.json()) as { error?: string }
    if (data?.error) return data.error
  } catch {
    /* cuerpo no JSON */
  }
  return `Error ${res.status}`
}

async function rawRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  if (init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  const res = await fetch(`${API_BASE}${path}`, { ...init, headers })
  if (!res.ok) {
    throw new ApiError(res.status, await parseErrorMessage(res))
  }
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

async function refreshTokens(): Promise<TokenPair> {
  if (refreshInFlight) return refreshInFlight

  refreshInFlight = (async () => {
    const tokens = loadStoredTokens()
    if (!tokens) throw new ApiError(401, 'Sesión expirada')

    const pair = await rawRequest<TokenPair>('/api/v1/auth/refresh', {
      method: 'POST',
      headers: { Authorization: `Bearer ${tokens.accessToken}` },
      body: JSON.stringify({ refresh_token: tokens.refreshToken }),
    })
    saveStoredTokens(pair)
    return pair
  })()

  try {
    return await refreshInFlight
  } catch (err) {
    clearStoredTokens()
    unauthorizedHandler?.()
    throw err
  } finally {
    refreshInFlight = null
  }
}

export async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const tokens = loadStoredTokens()
  if (!tokens) {
    throw new ApiError(401, 'No hay sesión activa')
  }

  const doFetch = async (accessToken: string) => {
    const headers = new Headers(init.headers)
    headers.set('Authorization', `Bearer ${accessToken}`)
    if (init.body && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json')
    }
    return fetch(`${API_BASE}${path}`, { ...init, headers })
  }

  let res = await doFetch(tokens.accessToken)
  if (res.status === 401) {
    const fresh = await refreshTokens()
    res = await doFetch(fresh.access_token)
  }

  if (!res.ok) {
    if (res.status === 401) {
      clearStoredTokens()
      unauthorizedHandler?.()
    }
    throw new ApiError(res.status, await parseErrorMessage(res))
  }
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

export const authApi = {
  async login(identifier: string, password: string): Promise<AuthResponse> {
    const data = await rawRequest<AuthResponse>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ identifier, password }),
    })
    saveStoredTokens(data)
    return data
  },

  me(): Promise<ApiUserProfile> {
    return apiFetch<ApiUserProfile>('/api/v1/auth/me')
  },

  async logout(allSessions = false): Promise<void> {
    const tokens = loadStoredTokens()
    try {
      if (tokens) {
        await apiFetch('/api/v1/auth/logout', {
          method: 'POST',
          body: JSON.stringify({ refresh_token: tokens.refreshToken, all_sessions: allSessions }),
        })
      }
    } catch {
      /* limpia sesión local aunque el servidor no responda */
    } finally {
      clearStoredTokens()
    }
  },

  async changePassword(currentPassword: string, newPassword: string): Promise<TokenPair> {
    const pair = await apiFetch<TokenPair & { message: string }>('/api/v1/auth/password/change', {
      method: 'POST',
      body: JSON.stringify({ current_password: currentPassword, new_password: newPassword }),
    })
    saveStoredTokens(pair)
    return pair
  },
}

export const financeApi = {
  getDashboard(): Promise<ApiDashboardSummary> {
    return apiFetch<ApiDashboardSummary>('/api/v1/admin/dashboard')
  },

  listMembers(): Promise<ApiMemberSummary[]> {
    return apiFetch<ApiMemberSummary[]>('/api/v1/members')
  },

  createMember(body: {
    nombre_completo: string
    correo: string
    numero_socio?: string
    password?: string
    cuota_mensual_base: string
  }): Promise<ApiMemberSummary> {
    return apiFetch<ApiMemberSummary>('/api/v1/members', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  updateMember(id: number, body: { cuota_mensual_base: string; activo: boolean }): Promise<ApiMemberSummary> {
    return apiFetch<ApiMemberSummary>(`/api/v1/members/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(body),
    })
  },

  getMemberStatement(id: number): Promise<ApiMemberStatement> {
    return apiFetch<ApiMemberStatement>(`/api/v1/members/${id}/statement`)
  },

  getMyStatement(): Promise<ApiMemberStatement> {
    return apiFetch<ApiMemberStatement>('/api/v1/me/statement')
  },

  listMyPayments(): Promise<ApiPayment[]> {
    return apiFetch<ApiPayment[]>('/api/v1/me/payments')
  },

  listCharges(): Promise<ApiCharge[]> {
    return apiFetch<ApiCharge[]>('/api/v1/charges')
  },

  previewMonthlyCharges(period: string): Promise<ApiMonthlyPreview> {
    return apiFetch<ApiMonthlyPreview>(`/api/v1/charges/monthly/preview?period=${encodeURIComponent(period)}`)
  },

  generateMonthlyCharges(period: string, fechaVencimiento: string): Promise<ApiCharge[]> {
    return apiFetch<ApiCharge[]>('/api/v1/charges/monthly', {
      method: 'POST',
      body: JSON.stringify({ period, fecha_vencimiento: fechaVencimiento }),
    })
  },

  createExtraordinaryCharges(body: {
    concepto: string
    categoria: string
    monto_total: string
    fecha_emision: string
    fecha_vencimiento: string
    id_usuario: number | null
  }): Promise<ApiCharge[]> {
    return apiFetch<ApiCharge[]>('/api/v1/charges/extraordinary', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  listPayments(): Promise<ApiPayment[]> {
    return apiFetch<ApiPayment[]>('/api/v1/payments')
  },

  registerPayment(body: {
    id_usuario: number
    monto_total_recibido: string
    metodo_pago: ApiPaymentMethod
    referencia: string
    detalles: { id_cargo: number; monto_abonado: string }[]
  }): Promise<ApiPayment> {
    return apiFetch<ApiPayment>('/api/v1/payments', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  listExpenses(): Promise<{ global: ApiGlobalBalance; expenses: ApiExpense[] }> {
    return apiFetch<{ global: ApiGlobalBalance; expenses: ApiExpense[] }>('/api/v1/expenses')
  },

  registerExpense(body: {
    concepto: string
    categoria: string
    monto: string
    fecha_egreso: string
    comprobante_ref: string
    metodo_pago: ApiPaymentMethod
  }): Promise<ApiExpense> {
    return apiFetch<ApiExpense>('/api/v1/expenses', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  calculateCashCut(start: string, end: string): Promise<ApiCashCutCalculation> {
    const q = new URLSearchParams({ fecha_inicio: start, fecha_fin: end })
    return apiFetch<ApiCashCutCalculation>(`/api/v1/cash-cuts/calculate?${q.toString()}`)
  },

  saveCashCut(body: { fecha_inicio: string; fecha_fin: string; observaciones?: string }): Promise<ApiCashCutRecord> {
    return apiFetch<ApiCashCutRecord>('/api/v1/cash-cuts', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  listCashCuts(): Promise<ApiCashCutRecord[]> {
    return apiFetch<ApiCashCutRecord[]>('/api/v1/cash-cuts')
  },
}
