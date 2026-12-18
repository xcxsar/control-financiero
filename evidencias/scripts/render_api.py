"""Genera páginas HTML con las peticiones/respuestas reales grabadas por run_cases.py.

Uso: python render_api.py <dir_evidencia> <dir_html>
"""
import html
import json
import os
import sys

ev, out = sys.argv[1], sys.argv[2]
os.makedirs(out, exist_ok=True)

CSS = """
body{margin:0;background:#0d1b24;font:14px/1.45 ui-monospace,SFMono-Regular,Menlo,monospace;color:#d6e2ea}
.wrap{padding:28px 32px;width:1100px}
h1{font:600 17px -apple-system,system-ui,sans-serif;color:#fff;margin:0 0 4px}
.sub{font:13px -apple-system,system-ui,sans-serif;color:#8aa3b3;margin-bottom:18px}
.req{border:1px solid #23394a;border-radius:8px;margin-bottom:12px;overflow:hidden}
.top{background:#132836;padding:8px 12px;display:flex;gap:10px;align-items:center}
.m{font-weight:700;color:#7dd3c0}.p{color:#e7eef3;flex:1;word-break:break-all}.n{color:#8aa3b3;font-size:12px}
.s{font-weight:700;padding:1px 8px;border-radius:4px}
.s2{background:#10392d;color:#5fe0a8}.s4{background:#3d1d1d;color:#ff8f8f}
pre{margin:0;padding:10px 12px;white-space:pre-wrap;color:#c8d6df;font-size:13px}
.b{color:#8aa3b3}
table{border-collapse:collapse;width:100%}td{padding:6px 12px;border-top:1px solid #23394a}
"""


def badge(st):
    return f'<span class="s {"s2" if st < 400 else "s4"}">{st}</span>'


def trim(obj, depth=0):
    if isinstance(obj, list):
        if len(obj) > 4:
            return [trim(x, depth + 1) for x in obj[:3]] + [f"… ({len(obj) - 3} más)"]
        return [trim(x, depth + 1) for x in obj]
    if isinstance(obj, dict):
        return {k: trim(v, depth + 1) for k, v in obj.items()}
    return obj


def block(e, keys=None, show_req=False):
    resp = e["response"]
    if keys and isinstance(resp, dict):
        resp = {k: resp[k] for k in keys if k in resp}
    body = json.dumps(trim(resp), ensure_ascii=False, indent=2) if resp is not None else ""
    req = ""
    if show_req and e.get("request") is not None:
        req = '<pre class="b">// cuerpo enviado\n' + html.escape(json.dumps(e["request"], ensure_ascii=False)) + "</pre>"
    return (f'<div class="req"><div class="top"><span class="m">{e["method"]}</span>'
            f'<span class="p">/api/v1{html.escape(e["path"])}</span><span class="n">{html.escape(e["note"])}</span>'
            f'{badge(e["status"])}</div>{req}<pre>{html.escape(body)}</pre></div>')


def table(entries):
    rows = "".join(f'<tr><td class="m">{e["method"]}</td><td>/api/v1{html.escape(e["path"])}</td>'
                   f'<td style="text-align:right">{badge(e["status"])}</td></tr>' for e in entries)
    return f'<div class="req"><table>{rows}</table></div>'


def page(name, title, sub, parts):
    doc = f'<!doctype html><meta charset="utf-8"><style>{CSS}</style><div class="wrap"><h1>{html.escape(title)}</h1><div class="sub">{html.escape(sub)}</div>{"".join(parts)}</div>'
    open(os.path.join(out, name + ".html"), "w").write(doc)


def load(case):
    return json.load(open(os.path.join(ev, case + ".json")))["log"]


def by_note(log, note, idx=None):
    items = [e for e in log if e.get("note") == note and "method" in e]
    return items if idx is None else items[idx]


SUB = "Petición real a http://localhost:8080 · respuesta recibida del servidor (commit 8267239, 17/12/2026)"

# PS-01
L = load("ps01")
page("api_ps01_idor", "PS-01 · Pasos 5 y 6: el socio 1 intenta ver datos del socio 2", SUB, [
    block(by_note(L, "intento de cambiar identidad por parámetro", 0), ["member", "charges", "total_cargado"]),
    block(by_note(L, "estado de cuenta del socio 2 por ruta admin", 0))])
page("api_ps01_admin", "PS-01 · Pasos 7 y 8: rutas de administrador con token de MIEMBRO", SUB, [
    table(by_note(L, "GET admin como socio") + by_note(L, "escritura admin como socio"))])
page("api_ps01_tokens", "PS-01 · Pasos 9 a 12: rol equivocado, sin token, token alterado y sesión cerrada", SUB, [
    block(by_note(L, "admin en ruta de miembro", 0)), block(by_note(L, "sin token", 0)),
    block(by_note(L, "token con rol alterado", 0)), block(by_note(L, "token alg none", 0)),
    block(by_note(L, "logout socio 1", 0)), block(by_note(L, "token tras logout", 0))])

# PF-01
L = load("pf01")
page("api_pf01_rechazos", "PF-01 · Pasos 4 a 9: abonos rechazados", SUB, [
    block(by_note(L, n, 0), show_req=True) for n in
    ["abono extra a cargo liquidado", "sobrepago cuota 650", "total != detalles", "tres decimales",
     "abono socio 2 a cargo de socio 1", "transferencia sin referencia"]])

# PF-02
L = load("pf02")
page("api_pf02_fondo", "PF-02 · Pasos 1 a 5: fondo acumulado antes y después de cada egreso", SUB, [
    block(by_note(L, "fondo paso 1", 0), ["global"]),
    block(by_note(L, "egreso 150", 0), ["id_egreso", "concepto", "monto", "fecha_egreso"], show_req=False),
    block(by_note(L, "fondo paso 3", 0), ["global"]),
    block(by_note(L, "egreso 250.01", 0), show_req=True),
    block(by_note(L, "fondo en cero", 0), ["global"])])
page("api_pf02_rechazos", "PF-02 · Pasos 6 a 8: egresos rechazados", SUB, [
    block(by_note(L, n, 0), show_req=True) for n in ["egreso con fondo 0", "egreso fecha futura", "egreso como socio"]])

# PF-03
L = load("pf03")
keys = ["fecha_inicio", "fecha_fin", "saldo_inicial", "ingresos_periodo", "egresos_periodo", "flujo_neto", "saldo_final", "by_method"]
page("api_pf03_noviembre", "PF-03 · Pasos 1 a 6: corte del 1 al 30 de noviembre de 2026", SUB, [
    block(by_note(L, "corte noviembre", 0), keys)])
page("api_pf03_diciembre", "PF-03 · Pasos 7 a 9: corte de diciembre, fondo global y cierre guardado", SUB, [
    block(by_note(L, "corte diciembre", 0), keys[:7]), block(by_note(L, "fondo global", 0), ["global"]),
    block(by_note(L, "listar cortes", 0))])
page("api_pf03_rechazos", "PF-03 · Pasos 11 a 13: rangos inválidos", SUB, [
    block(by_note(L, n, 0)) for n in ["rango invertido", "fecha futura", "formato inválido"]])
print("ok")
