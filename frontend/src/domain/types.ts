/** Montos siempre en centavos (enteros) para evitar errores de punto flotante. */
export type Cents = number

export type ChargeType = 'ORDINARIA' | 'EXTRAORDINARIA'
export type ChargeStatus = 'PENDIENTE' | 'PARCIAL' | 'LIQUIDADO'
export type PaymentMethod = 'Efectivo' | 'Transferencia' | 'Tarjeta'

export const PAYMENT_METHODS: PaymentMethod[] = ['Efectivo', 'Transferencia', 'Tarjeta']
export const EXPENSE_CATEGORIES = [
  'Mantenimiento',
  'Servicios',
  'Honorarios y nómina',
  'Papelería',
  'Eventos',
  'Otros',
] as const
export const EXTRA_CATEGORIES = ['Evento', 'Multa', 'Certificación', 'Reparación', 'Otro'] as const

export interface Member {
  id: string
  number: string
  name: string
  email: string
  monthlyFee: Cents
  active: boolean
  joinedAt: string // YYYY-MM-DD
}

export interface Charge {
  id: string
  folio: string
  memberId: string
  type: ChargeType
  concept: string
  category: string
  /** Solo cuotas ordinarias: periodo YYYY-MM */
  period?: string
  amount: Cents
  issuedAt: string // YYYY-MM-DD
  dueDate: string // YYYY-MM-DD
}

/** Registro inmutable: no existe ninguna acción para editarlo o eliminarlo. */
export interface Payment {
  readonly id: string
  readonly receipt: string
  readonly chargeId: string
  readonly memberId: string
  readonly amount: Cents
  readonly method: PaymentMethod
  readonly reference: string
  /** Fecha y hora local exacta: YYYY-MM-DDTHH:mm:ss */
  readonly createdAt: string
  readonly registeredBy: string
}

export interface Expense {
  readonly id: string
  readonly folio: string
  readonly concept: string
  readonly category: string
  readonly date: string // YYYY-MM-DD
  readonly amount: Cents
  readonly method: PaymentMethod
  readonly createdAt: string
  readonly registeredBy: string
}

export interface FinanceData {
  version: number
  members: Member[]
  charges: Charge[]
  payments: Payment[]
  expenses: Expense[]
  /** Fondo con el que arrancó el sistema (antes del primer movimiento registrado). */
  opening: { amount: Cents; date: string }
  seq: { ordinary: number; extra: number; receipt: number; expense: number; member: number }
}

export type Result = { ok: true; message: string } | { ok: false; error: string }
