import type { CashCut, Statement } from '../domain/ledger'
import { fmtDate, fmtDateTime, fmtMoney, localDateTime } from './format'

const ORG = 'Asociación Civil · Control financiero'
const PRIMARY: [number, number, number] = [15, 118, 110]

function download(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

/* ------------------------------------ CSV ------------------------------------ */

type Cell = string | number
const num = (cents: number) => (cents / 100).toFixed(2)
const esc = (v: Cell) => {
  const s = String(v)
  return /[",\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

/** CSV con BOM UTF-8 para que Excel respete acentos. */
export function exportCashCutCSV(cut: CashCut) {
  const rows: Cell[][] = [
    ['Corte de caja', ORG],
    ['Fecha inicial', fmtDate(cut.start)],
    ['Fecha final', fmtDate(cut.end)],
    ['Generado', fmtDateTime(localDateTime())],
    [],
    ['RESUMEN', 'Monto'],
    ['a) Saldo inicial acumulado', num(cut.opening)],
    ['b) Total de ingresos del periodo', num(cut.totalIn)],
    ['c) Total de egresos del periodo', num(cut.totalOut)],
    ['d) Balance neto del periodo (flujo neto)', num(cut.net)],
    ['Saldo final en caja', num(cut.closing)],
    [],
    ['INGRESOS DEL PERIODO'],
    ['Fecha y hora', 'Recibo', 'No. socio', 'Miembro', 'Concepto', 'Tipo', 'Método', 'Referencia', 'Monto'],
    ...cut.incomes.map((i) => [
      i.createdAt.replace('T', ' '), i.receipt, i.member.number, i.member.name, i.charge.concept,
      i.charge.type === 'ORDINARIA' ? 'Ordinaria' : 'Extraordinaria', i.method, i.reference, num(i.amount),
    ]),
    ['Total', '', '', '', '', '', '', '', num(cut.totalIn)],
    [],
    ['INGRESOS POR MÉTODO DE PAGO', 'Movimientos', 'Monto'],
    ...cut.byMethod.map((g) => [g.label, g.count, num(g.amount)]),
    [],
    ['INGRESOS POR CONCEPTO', 'Movimientos', 'Monto'],
    ...cut.byConcept.map((g) => [g.label, g.count, num(g.amount)]),
    [],
    ['INGRESOS POR MIEMBRO', 'Movimientos', 'Monto'],
    ...cut.byMember.map((g) => [g.label, g.count, num(g.amount)]),
    [],
    ['EGRESOS DEL PERIODO'],
    ['Fecha', 'Folio', 'Concepto', 'Categoría', 'Método', 'Monto'],
    ...cut.expenses.map((e) => [e.date, e.folio, e.concept, e.category, e.method, num(e.amount)]),
    ['Total', '', '', '', '', num(cut.totalOut)],
    [],
    ['EGRESOS POR CATEGORÍA', 'Movimientos', 'Monto'],
    ...cut.byCategory.map((g) => [g.label, g.count, num(g.amount)]),
  ]
  const csv = rows.map((r) => r.map(esc).join(',')).join('\r\n')
  download(new Blob(['﻿' + csv], { type: 'text/csv;charset=utf-8' }), `corte-de-caja_${cut.start}_${cut.end}.csv`)
}

/* ------------------------------------ PDF ------------------------------------ */
// jsPDF se carga bajo demanda para no inflar el bundle inicial.

async function pdfKit() {
  const [{ jsPDF }, { default: autoTable }] = await Promise.all([import('jspdf'), import('jspdf-autotable')])
  const doc = new jsPDF({ unit: 'pt', format: 'letter' })
  const lastY = () => (doc as unknown as { lastAutoTable: { finalY: number } }).lastAutoTable.finalY
  const header = (title: string, lines: string[]) => {
    doc.setFillColor(...PRIMARY)
    doc.rect(0, 0, doc.internal.pageSize.getWidth(), 6, 'F')
    doc.setFont('helvetica', 'bold').setFontSize(16).setTextColor(16, 24, 40)
    doc.text(title, 40, 44)
    doc.setFont('helvetica', 'normal').setFontSize(9).setTextColor(102, 112, 133)
    doc.text(ORG, 40, 60)
    lines.forEach((l, i) => doc.text(l, 40, 74 + i * 12))
    return 74 + lines.length * 12 + 8
  }
  const table = (startY: number, title: string, head: string[], body: Cell[][], foot?: Cell[], rightCols: number[] = []) => {
    doc.setFont('helvetica', 'bold').setFontSize(11).setTextColor(16, 24, 40)
    let y = startY
    if (y > doc.internal.pageSize.getHeight() - 90) {
      doc.addPage()
      y = 50
    }
    doc.text(title, 40, y)
    autoTable(doc, {
      startY: y + 8,
      head: [head],
      body: body.map((r) => r.map(String)),
      foot: foot ? [foot.map(String)] : undefined,
      theme: 'grid',
      margin: { left: 40, right: 40 },
      styles: { fontSize: 8.5, cellPadding: 5, lineColor: [228, 231, 236], textColor: [16, 24, 40] },
      headStyles: { fillColor: PRIMARY, textColor: 255 },
      footStyles: { fillColor: [242, 244, 247], textColor: [16, 24, 40], fontStyle: 'bold' },
      columnStyles: Object.fromEntries(rightCols.map((c) => [c, { halign: 'right' as const }])),
    })
    return lastY() + 22
  }
  const footer = () => {
    const pages = doc.getNumberOfPages()
    for (let p = 1; p <= pages; p++) {
      doc.setPage(p)
      doc.setFontSize(8).setTextColor(150)
      doc.text(`Página ${p} de ${pages}`, doc.internal.pageSize.getWidth() - 40, doc.internal.pageSize.getHeight() - 24, { align: 'right' })
    }
  }
  return { doc, header, table, footer }
}

export async function exportCashCutPDF(cut: CashCut, generatedBy: string) {
  const { doc, header, table, footer } = await pdfKit()
  let y = header('Corte de caja', [
    `Periodo: ${fmtDate(cut.start)} al ${fmtDate(cut.end)}`,
    `Generado el ${fmtDateTime(localDateTime())} por ${generatedBy}`,
  ])
  y = table(y, 'Resumen del periodo', ['Concepto', 'Monto'], [
    ['a) Saldo inicial acumulado', fmtMoney(cut.opening)],
    ['b) Total de ingresos del periodo', fmtMoney(cut.totalIn)],
    ['c) Total de egresos del periodo', fmtMoney(cut.totalOut)],
    ['d) Balance neto del periodo (flujo neto)', fmtMoney(cut.net)],
  ], ['Saldo final en caja', fmtMoney(cut.closing)], [1])
  const groups = (title: string, gs: CashCut['byMethod'], total: number) =>
    (y = table(y, title, ['Concepto', 'Mov.', 'Monto'], gs.map((g) => [g.label, g.count, fmtMoney(g.amount)]), ['Total', gs.reduce((a, g) => a + g.count, 0), fmtMoney(total)], [1, 2]))
  groups('Ingresos por método de pago', cut.byMethod, cut.totalIn)
  groups('Ingresos por concepto', cut.byConcept, cut.totalIn)
  groups('Ingresos por miembro', cut.byMember, cut.totalIn)
  y = table(
    y, 'Detalle de ingresos',
    ['Fecha y hora', 'Recibo', 'Miembro', 'Concepto', 'Método', 'Monto'],
    cut.incomes.map((i) => [fmtDateTime(i.createdAt), i.receipt, `${i.member.number} ${i.member.name}`, i.charge.concept, i.method, fmtMoney(i.amount)]),
    ['Total', '', '', '', '', fmtMoney(cut.totalIn)], [5],
  )
  groups('Egresos por categoría', cut.byCategory, cut.totalOut)
  y = table(
    y, 'Detalle de egresos',
    ['Fecha', 'Folio', 'Concepto', 'Categoría', 'Monto'],
    cut.expenses.map((e) => [fmtDate(e.date), e.folio, e.concept, e.category, fmtMoney(e.amount)]),
    ['Total', '', '', '', fmtMoney(cut.totalOut)], [4],
  )
  if (y > doc.internal.pageSize.getHeight() - 100) {
    doc.addPage()
    y = 80
  }
  doc.setDrawColor(150).line(60, y + 40, 260, y + 40).line(340, y + 40, 540, y + 40)
  doc.setFontSize(8).setTextColor(102, 112, 133).text('Elaboró · Tesorería', 160, y + 54, { align: 'center' }).text('Revisó · Presidencia', 440, y + 54, { align: 'center' })
  footer()
  doc.save(`corte-de-caja_${cut.start}_${cut.end}.pdf`)
}

export async function exportStatementPDF(s: Statement) {
  const { doc, header, table, footer } = await pdfKit()
  let y = header('Estado de cuenta', [
    `Socio ${s.member.number} · ${s.member.name} · ${s.member.email}`,
    `Emitido el ${fmtDateTime(localDateTime())} · Documento confidencial`,
  ])
  y = table(y, 'Resumen', ['Concepto', 'Monto'], [
    ['Total cargado', fmtMoney(s.charged)],
    ['Total abonado', fmtMoney(s.paid)],
  ], ['Saldo pendiente por liquidar', fmtMoney(s.balance)], [1])
  const rows = (cs: Statement['ordinary']) => cs.map((c) => [c.folio, c.concept, fmtDate(c.dueDate), fmtMoney(c.amount), fmtMoney(c.paid), fmtMoney(c.balance), c.status])
  const head = ['Folio', 'Concepto', 'Vence', 'Monto', 'Abonado', 'Saldo', 'Estatus']
  y = table(y, 'Cuotas mensuales ordinarias', head, rows(s.ordinary), undefined, [3, 4, 5])
  y = table(y, 'Cargos extraordinarios', head, rows(s.extraordinary), undefined, [3, 4, 5])
  table(y, 'Parcialidades abonadas', ['Fecha y hora', 'Recibo', 'Aplicado a', 'Método', 'Referencia', 'Monto'],
    s.payments.map((p) => [fmtDateTime(p.createdAt), p.receipt, p.charge.concept, p.method, p.reference, fmtMoney(p.amount)]), undefined, [5])
  footer()
  doc.save(`estado-de-cuenta_${s.member.number}.pdf`)
}
