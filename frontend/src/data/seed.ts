import type { Charge, Expense, FinanceData, Member, Payment, PaymentMethod } from '../domain/types'
import { monthName, pad } from '../lib/format'

/** Datos de demostración deterministas (año 2026, corte al 13 de diciembre). */
export const DATA_VERSION = 1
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
  const LAST_DAY = 13 // los datos de diciembre llegan al día 13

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

  // --------- Cuotas ordinarias ene–dic ----------
  for (let mo = 1; mo <= 12; mo++) {
    for (const m of SEED_MEMBERS) {
      if (m.id === 'm07' && mo > 9) continue // dado de baja en octubre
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
        // Laura Méndez — coincide con el diseño de Figma
        if (mo <= 9) pay(c, fee, ts(mo, int(2, 10)))
        else if (mo === 10) {
          pay(c, 300, ts(10, 2, '08:47:15'), 'Transferencia', 'SPEI 7520114')
          pay(c, 350, ts(10, 14, '12:05:41'), 'Tarjeta', 'Aut. 330981')
        } else if (mo === 11) pay(c, 650, ts(11, 8, '19:30:02'), 'Efectivo', 'Caja 01')
        else pay(c, 300, ts(12, 5, '09:12:37'), 'Transferencia', 'SPEI 7712450')
        continue
      }
      if (m.id === 'm07') {
        if (mo <= 7) pay(c, fee, ts(mo, int(2, 12)))
        continue
      }
      if (m.id === 'm08' && mo === 12) {
        pay(c, fee, ts(12, 13, '10:42:18'), 'Transferencia', 'SPEI 7781203')
        continue
      }
      const r = rng()
      if (mo < 12) {
        if (r < 0.8) pay(c, fee, ts(mo, int(1, 12)))
        else if (mo === 11 && r > 0.94) pay(c, 300, ts(mo, int(3, 20)))
        else {
          const first = 300
          const d1 = int(1, 12)
          pay(c, first, ts(mo, d1))
          pay(c, fee - first, ts(mo, int(d1 + 1, 27)))
        }
      } else {
        if (r < 0.55) pay(c, fee, ts(12, int(1, LAST_DAY)))
        else if (r < 0.75) pay(c, 300, ts(12, int(2, LAST_DAY)))
        // resto: pendiente
      }
    }
  }

  // --------- Cargos extraordinarios ----------
  for (const m of SEED_MEMBERS) {
    const c = addCharge(
      { memberId: m.id, type: 'EXTRAORDINARIA', concept: 'Certificación anual 2026', category: 'Certificación', amount: 120000, issuedAt: '2026-03-15', dueDate: '2026-04-15' },
      'extra',
    )
    if (m.id === 'm04') pay(c, 1200, ts(3, 20, '11:15:09'), 'Transferencia', 'SPEI 7120334')
    else if (m.id === 'm05') pay(c, 600, ts(4, 2))
    else if (m.id !== 'm07') pay(c, 1200, ts(int(3, 4), int(16, 28)))
  }
  for (const id of ['m04', 'm05', 'm09']) {
    const c = addCharge(
      { memberId: id, type: 'EXTRAORDINARIA', concept: 'Multa por inasistencia a asamblea', category: 'Multa', amount: 15000, issuedAt: '2026-11-20', dueDate: '2026-12-20' },
      'extra',
    )
    if (id === 'm09') pay(c, 150, ts(11, 27))
  }
  for (const m of SEED_MEMBERS.filter((x) => x.active)) {
    const c = addCharge(
      { memberId: m.id, type: 'EXTRAORDINARIA', concept: 'Cena anual de fin de año', category: 'Evento', amount: 45000, issuedAt: '2026-12-01', dueDate: '2026-12-18' },
      'extra',
    )
    if (m.id === 'm01') pay(c, 225, ts(12, 12, '12:40:09'), 'Tarjeta', 'Aut. 482915')
    if (m.id === 'm02' || m.id === 'm06') pay(c, 450, ts(12, int(3, 11)))
  }

  // --------- Egresos ----------
  const exp = (mo: number, day: number, concept: string, category: string, amount: number, folio: string, method: PaymentMethod = 'Transferencia') => {
    if (mo === 12 && day > LAST_DAY) return
    const date = `${Y}-${pad(mo)}-${pad(day)}`
    expenses.push({
      id: `e-${++seq.expense}`, folio, concept, category, date, amount: Math.round(amount * 100), method,
      createdAt: `${date}T${pad(int(9, 18))}:${pad(int(0, 59))}:${pad(int(0, 59))}`, registeredBy: ADMIN,
    })
  }
  for (let mo = 1; mo <= 12; mo++) {
    const mes = monthName(mo - 1)
    exp(mo, 3, 'Apoyo a personal de limpieza', 'Honorarios y nómina', 2000, `NOM-${pad(mo)}A`, 'Efectivo')
    exp(mo, 9, 'Servicio de internet y telefonía', 'Servicios', 690, `FAC-A ${10000 + mo * 17}`)
    exp(mo, 10, `Honorarios contables ${mes}`, 'Honorarios y nómina', 3500, `FAC-B ${2200 + mo}`)
    exp(mo, 13, 'Pago de energía eléctrica (CFE)', 'Servicios', int(1500, 2100), `CFE-${Y}${pad(mo)}`)
    if (rng() < 0.6) exp(mo, int(4, 12), 'Papelería y consumibles de oficina', 'Papelería', int(250, 900), `FAC-C ${7600 + mo * 11}`, 'Tarjeta')
  }
  exp(2, 18, 'Mantenimiento de jardinería', 'Mantenimiento', 2400, 'REC-0412', 'Efectivo')
  exp(5, 22, 'Pintura de fachada', 'Mantenimiento', 8900, 'FAC-D 3310')
  exp(8, 7, 'Reparación de bomba de agua', 'Mantenimiento', 4350, 'REC-0498')
  exp(12, 8, 'Impermeabilización de azotea (anticipo)', 'Mantenimiento', 9500, 'REC-0551')
  exp(12, 11, 'Reparación de portón principal', 'Mantenimiento', 5800, 'REC-0559', 'Efectivo')

  return {
    version: DATA_VERSION,
    members: SEED_MEMBERS.map((m) => ({ ...m })),
    charges,
    payments,
    expenses,
    opening: { amount: 12000000, date: '2025-12-31' },
    seq,
  }
}
