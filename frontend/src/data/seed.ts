import type { Charge, Expense, FinanceData, Member, Payment, PaymentMethod } from '../domain/types'
import { monthName, pad } from '../lib/format'

/** Datos de demostración deterministas (año 2026, histórico julio–noviembre). */
export const DATA_VERSION = 2
const ADMIN = 'Mariana González'

function mulberry32(seed: number) {
  let a = seed
  return () => {
    a |= 0
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

const M = (id: string, number: string, name: string, email: string, fee: number, joinedAt: string, active = true): Member => ({
  id, number, name, email, monthlyFee: fee * 100, joinedAt, active,
})

export const SEED_MEMBERS: Member[] = [
  M('m01', '0031', 'Patricia Herrera Lugo', 'patricia.herrera@correo.mx', 650, '2015-03-02'),
  M('m02', '0087', 'Jorge Salinas Ruiz', 'jsalinas@correo.mx', 650, '2018-11-05'),
  M('m03', '0119', 'Ricardo Ávila Torres', 'ricardo.avila@correo.mx', 650, '2020-06-12'),
  M('m04', '0142', 'Laura Méndez Ortiz', 'laura.mendez@correo.mx', 650, '2022-01-10'),
  M('m05', '0150', 'Fernando Ibarra Cano', 'f.ibarra@correo.mx', 500, '2022-08-01'),
  M('m06', '0163', 'Sofía Castañeda Ruiz', 'sofia.castaneda@correo.mx', 650, '2023-02-14'),
  M('m07', '0171', 'Héctor Villalobos Paz', 'hvillalobos@correo.mx', 650, '2023-09-04', false),
  M('m08', '0188', 'Gabriela Ochoa Treviño', 'gaby.ochoa@correo.mx', 650, '2024-04-08'),
  M('m09', '0194', 'Andrés Quintero Lara', 'andres.quintero@correo.mx', 650, '2024-07-01'),
  M('m10', '0201', 'Mónica Estrada Bueno', 'monica.estrada@correo.mx', 650, '2025-01-20'),
  M('m11', '0207', 'Raúl Guzmán Pineda', 'raul.guzman@correo.mx', 500, '2025-03-03'),
  M('m12', '0215', 'Elena Robles Ferrer', 'elena.robles@correo.mx', 650, '2025-06-16'),
]

export function buildSeed(): FinanceData {
  const rng = mulberry32(2026)
  const int = (min: number, max: number) => min + Math.floor(rng() * (max - min + 1))
  const seq = { ordinary: 8000, extra: 370, receipt: 9000, expense: 500, member: 215 }
  const charges: Charge[] = []
  const payments: Payment[] = []
  const expenses: Expense[] = []
  const Y = 2026
  // Histórico: julio a noviembre (sin datos de diciembre)
  const MONTHS = [7, 8, 9, 10, 11] as const

  const ts = (mo: number, d: number, fixed?: string) =>
    `${Y}-${pad(mo)}-${pad(d)}T${fixed ?? `${pad(int(8, 19))}:${pad(int(0, 59))}:${pad(int(0, 59))}`}`
  const pickMethod = (): PaymentMethod => {
    const r = rng()
    return r < 0.25 ? 'Efectivo' : r < 0.85 ? 'Transferencia' : 'Tarjeta'
  }
  const refFor = (m: PaymentMethod) =>
    m === 'Efectivo' ? 'Caja 01' : m === 'Transferencia' ? `SPEI ${int(7000000, 7999999)}` : `Aut. ${int(100000, 999999)}`

  const pay = (c: Charge, amount: number, createdAt: string, method = pickMethod(), reference = refFor(method)) => {
    payments.push({
      id: `p-${payments.length + 1}`,
      receipt: `R-${++seq.receipt}`,
      chargeId: c.id,
      memberId: c.memberId,
      amount: amount * 100,
      method,
      reference,
      createdAt,
      registeredBy: ADMIN,
    })
  }

  const addCharge = (c: Omit<Charge, 'id' | 'folio'>, kind: 'ordinary' | 'extra') => {
    const n = ++seq[kind]
    const charge: Charge = {
      ...c,
      id: `c-${kind}-${n}`,
      folio: kind === 'ordinary' ? `C-${String(n).padStart(5, '0')}` : `X-${String(n).padStart(5, '0')}`,
    }
    charges.push(charge)
    return charge
  }

  // --------- Cuotas ordinarias jul–nov ----------
  for (const mo of MONTHS) {
    for (const m of SEED_MEMBERS) {
      if (m.id === 'm07' && mo > 9) continue // dado de baja en octubre (sin cargos posteriores)
      const fee = m.monthlyFee / 100
      const c = addCharge(
        {
          memberId: m.id,
          type: 'ORDINARIA',
          concept: `Cuota ordinaria ${monthName(mo - 1).slice(0, 3)} ${Y}`,
          category: 'Cuota mensual',
          period: `${Y}-${pad(mo)}`,
          amount: m.monthlyFee,
          issuedAt: `${Y}-${pad(mo)}-01`,
          dueDate: `${Y}-${pad(mo)}-10`,
        },
        'ordinary',
      )

      if (m.id === 'm04') {
        // Laura Méndez — historial con parcialidad en octubre
        if (mo <= 9) pay(c, fee, ts(mo, int(2, 10)))
        else if (mo === 10) {
          pay(c, 300, ts(10, 2, '08:47:15'), 'Transferencia', 'SPEI 7520114')
          pay(c, 350, ts(10, 14, '12:05:41'), 'Tarjeta', 'Aut. 330981')
        } else if (mo === 11) pay(c, 650, ts(11, 8, '19:30:02'), 'Efectivo', 'Caja 01')
        continue
      }
      if (m.id === 'm07') {
        // baja operativa: pagó jul-ago, parcial en sep, nada en oct-nov
        if (mo <= 8) pay(c, fee, ts(mo, int(2, 12)))
        else if (mo === 9) pay(c, 300, ts(9, 15, '16:10:00'), 'Efectivo', 'Caja 01')
        continue
      }
      if (m.id === 'm05' && mo === 11) {
        // noviembre pendiente para este miembro
        continue
      }
      if (m.id === 'm08' && mo === 11) {
        pay(c, 250, ts(11, 12, '10:00:00'), 'Transferencia', 'SPEI 780011')
        continue
      }
      const r = rng()
      if (r < 0.85) pay(c, fee, ts(mo, int(1, 12)))
      else {
        const first = 300
        const d1 = int(1, 12)
        pay(c, first, ts(mo, d1))
        pay(c, fee - first, ts(mo, int(d1 + 1, 27)))
      }
    }
  }

  // --------- Cargos extraordinarios ----------
  for (const m of SEED_MEMBERS) {
    const c = addCharge(
      { memberId: m.id, type: 'EXTRAORDINARIA', concept: 'Certificación anual 2026', category: 'Certificación', amount: 120000, issuedAt: '2026-07-15', dueDate: '2026-08-15' },
      'extra',
    )
    if (m.id === 'm04') pay(c, 1200, ts(8, 10, '11:15:09'), 'Transferencia', 'SPEI 7120334')
    else if (m.id === 'm05') pay(c, 600, ts(8, 20, '09:30:00'), 'Efectivo', 'Caja 01')
    else if (m.id !== 'm07') pay(c, 1200, ts(8, int(8, 20)))
  }
  for (const m of SEED_MEMBERS.filter((x) => x.active)) {
    const c = addCharge(
      { memberId: m.id, type: 'EXTRAORDINARIA', concept: 'Cuota extraordinaria de mantenimiento', category: 'Mantenimiento', amount: 80000, issuedAt: '2026-09-05', dueDate: '2026-09-30' },
      'extra',
    )
    if (m.id === 'm08') pay(c, 400, ts(9, 25, '14:30:00'), 'Tarjeta', 'Aut. 880008')
    else if (['m01', 'm02', 'm03', 'm04', 'm06'].includes(m.id)) pay(c, 800, ts(9, int(12, 22)))
  }

  // --------- Egresos (jul–nov) ----------
  const exp = (mo: number, day: number, concept: string, category: string, amount: number, folio: string, method: PaymentMethod = 'Transferencia') => {
    const date = `${Y}-${pad(mo)}-${pad(day)}`
    expenses.push({
      id: `e-${++seq.expense}`, folio, concept, category, date, amount: Math.round(amount * 100), method,
      createdAt: `${date}T${pad(int(9, 18))}:${pad(int(0, 59))}:${pad(int(0, 59))}`, registeredBy: ADMIN,
    })
  }
  for (const mo of MONTHS) {
    const mes = monthName(mo - 1)
    exp(mo, 3, 'Apoyo a personal de limpieza', 'Honorarios y nómina', 2000, `NOM-${pad(mo)}A`, 'Efectivo')
    exp(mo, 9, 'Servicio de internet y telefonía', 'Servicios', 690, `FAC-A ${10000 + mo * 17}`)
    exp(mo, 10, `Honorarios contables ${mes}`, 'Honorarios y nómina', 3500, `FAC-B ${2200 + mo}`)
    exp(mo, 13, 'Pago de energía eléctrica (CFE)', 'Servicios', int(1500, 2100), `CFE-${Y}${pad(mo)}`)
    if (rng() < 0.6) exp(mo, int(4, 12), 'Papelería y consumibles de oficina', 'Papelería', int(250, 900), `FAC-C ${7600 + mo * 11}`, 'Tarjeta')
  }
  exp(8, 18, 'Mantenimiento de jardinería', 'Mantenimiento', 2400, 'REC-0412', 'Efectivo')
  exp(9, 22, 'Reparación de luminarias', 'Mantenimiento', 980, 'REC-0498', 'Efectivo')
  exp(11, 20, 'Impermeabilización de azotea (anticipo)', 'Mantenimiento', 4500, 'REC-0551')

  return {
    version: DATA_VERSION,
    members: SEED_MEMBERS.map((m) => ({ ...m })),
    charges,
    payments,
    expenses,
    opening: { amount: 12000000, date: '2026-06-30' },
    seq,
  }
}
