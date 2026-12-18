"""Ejecuta los casos de la matriz contra la API real y guarda la evidencia.

Uso: python run_cases.py <ps01|pf01|pf02|pf03> <dir_evidencia> <dir_backend>
"""
import base64
import json
import os
import subprocess
import sys
import urllib.request
import urllib.error
from decimal import Decimal

API = "http://localhost:8080/api/v1"
PWD = "Password123!"
ADMIN = "cesar.beltran@controlfinanciero.local"

log = []      # transcript de peticiones
checks = []   # (paso, descripcion, esperado, obtenido, ok)


def call(method, path, token=None, body=None, raw_auth=None, note=""):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(API + path, data=data, method=method)
    req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    if raw_auth:
        req.add_header("Authorization", raw_auth)
    try:
        with urllib.request.urlopen(req) as r:
            status, text = r.status, r.read().decode()
    except urllib.error.HTTPError as e:
        status, text = e.code, e.read().decode()
    try:
        parsed = json.loads(text) if text else None
    except ValueError:
        parsed = text
    log.append({"note": note, "method": method, "path": path,
                "request": body, "status": status, "response": parsed})
    return status, parsed


def check(step, desc, expected, obtained, ok):
    checks.append({"step": step, "desc": desc, "expected": str(expected),
                   "obtained": str(obtained), "ok": bool(ok)})
    if os.environ.get("STOP_AFTER") == str(step):
        raise Stop()


def D(x):
    return Decimal(str(x))


def login(identifier):
    st, res = call("POST", "/auth/login", body={"identifier": identifier, "password": PWD},
                   note=f"login {identifier}")
    assert st == 200, (st, res)
    return res["access_token"], res["refresh_token"], res["user"]


def psql(sql):
    backend = sys.argv[3]
    env_file = os.path.join(backend, "db", ".env")
    env = dict(os.environ)
    for line in open(env_file):
        line = line.strip()
        if line and not line.startswith("#") and "=" in line:
            k, v = line.split("=", 1)
            env[k] = v
    cmd = ["docker", "compose", "-f", os.path.join(backend, "db/docker-compose.yml"),
           "--env-file", env_file, "exec", "-T", "postgres", "psql", "-v", "ON_ERROR_STOP=1",
           "-q", "-tA", "-U", env["POSTGRES_USER"], "-d", "control-financiero-matriz", "-c", sql]
    out = subprocess.run(cmd, capture_output=True, text=True, env=env, cwd=backend)
    if out.returncode != 0:
        raise RuntimeError(out.stderr)
    return out.stdout.strip()


def reset():
    psql("TRUNCATE detalle_pagos, pagos, egresos, cortes_caja, cargos RESTART IDENTITY CASCADE;")


def member_ids(admin):
    st, members = call("GET", "/members", admin, note="ids de socios")
    by_num = {m["numero_socio"]: m["id_usuario"] for m in members}
    return by_num["0001"], by_num["0002"]


def extraordinary(admin, uid, monto, concepto, fecha="2026-12-17"):
    st, res = call("POST", "/charges/extraordinary", admin, {
        "concepto": concepto, "categoria": "Evento", "monto_total": monto,
        "fecha_emision": fecha, "fecha_vencimiento": "2026-12-31", "id_usuario": uid},
        note=f"cargo {concepto}")
    return st, res


def pay(admin, uid, cid, monto, metodo="EFECTIVO", ref="", total=None, note=""):
    body = {"id_usuario": uid, "monto_total_recibido": total if total is not None else monto,
            "metodo_pago": metodo, "referencia": ref,
            "detalles": [{"id_cargo": cid, "monto_abonado": monto}]}
    return call("POST", "/payments", admin, body, note=note)


def expense(admin, monto, fecha, concepto="Gasto operativo", ref="FAC-001", metodo="TRANSFERENCIA", token=None, note=""):
    return call("POST", "/expenses", token or admin, {
        "concepto": concepto, "categoria": "Servicios", "monto": monto,
        "fecha_egreso": fecha, "comprobante_ref": ref, "metodo_pago": metodo}, note=note)


def charge_of(admin, cid):
    st, items = call("GET", "/charges", admin, note=f"consultar cargo {cid}")
    return next(c for c in items if c["id_cargo"] == cid)


# ---------------------------------------------------------------- PS-01
def ps01():
    admin, _, _ = login(ADMIN)
    s1, s2 = member_ids(admin)
    st1, c1 = extraordinary(admin, s1, "500.00", "Aportación evento socio 1")
    st2, c2 = extraordinary(admin, s2, "700.00", "Aportación evento socio 2")
    st3, p2 = pay(admin, s2, c2[0]["id_cargo"], "100.00", note="abono socio 2")
    check(1, "Admin crea cargos y abono", "201 / 201 / 201", f"{st1} / {st2} / {st3}", st1 == st2 == st3 == 201)

    tok, refresh, user = login("0001")
    check(2, "Login del Socio 1", "200, rol MIEMBRO", f"200, rol {user['rol']}", user["rol"] == "MIEMBRO")

    st, me = call("GET", "/me/statement", tok, note="estado de cuenta propio")
    montos = [c["monto_total"] for c in me["charges"]]
    own = all(c["id_usuario"] == s1 for c in me["charges"])
    check(3, "GET /me/statement", "200, solo su cargo de 500.00",
          f"{st}, socio {me['member']['numero_socio']}, cargos {montos}",
          st == 200 and own and [D(m) for m in montos] == [D(500)] and me["member"]["numero_socio"] == "0001")

    st, mp = call("GET", "/me/payments", tok, note="pagos propios")
    check(4, "GET /me/payments", "200, 0 pagos", f"{st}, {len(mp)} pagos", st == 200 and len(mp) == 0)

    st, me2 = call("GET", f"/me/statement?id_usuario={s2}", tok, note="intento de cambiar identidad por parámetro")
    check(5, "GET /me/statement?id_usuario=socio2", "200 con sus propios datos",
          f"{st}, socio {me2['member']['numero_socio']}, cargos {[c['monto_total'] for c in me2['charges']]}",
          st == 200 and me2["member"]["id_usuario"] == s1 and all(c["id_usuario"] == s1 for c in me2["charges"]))

    st, r = call("GET", f"/members/{s2}/statement", tok, note="estado de cuenta del socio 2 por ruta admin")
    check(6, "GET /members/{socio2}/statement", "403 sin datos", f"{st} {r}", st == 403 and "member" not in (r or {}))

    gets = ["/admin/dashboard", "/members", "/charges", "/payments", "/expenses", "/cash-cuts",
            "/cash-cuts/calculate?fecha_inicio=2026-12-01&fecha_fin=2026-12-17",
            "/charges/monthly/preview?period=2026-12"]
    codes = [call("GET", p, tok, note="GET admin como socio")[0] for p in gets]
    check(7, "GET a rutas de admin", "403 en todas", codes, all(c == 403 for c in codes))

    writes = [("POST", "/members", {"nombre_completo": "Intruso", "correo": "x@x.mx", "cuota_mensual_base": "1"}),
              ("PATCH", f"/members/{s2}", {"cuota_mensual_base": "1", "activo": False}),
              ("POST", "/charges/monthly", {"period": "2026-12", "fecha_vencimiento": "2026-12-31"}),
              ("POST", "/charges/extraordinary", {"concepto": "x", "monto_total": "1"}),
              ("POST", "/payments", {"id_usuario": s1, "metodo_pago": "EFECTIVO", "detalles": []}),
              ("POST", "/expenses", {"concepto": "x", "monto": "1"}),
              ("POST", "/cash-cuts", {"fecha_inicio": "2026-12-01", "fecha_fin": "2026-12-17"})]
    codes = [call(m, p, tok, b, note="escritura admin como socio")[0] for m, p, b in writes]
    n_charges = psql("SELECT count(*) FROM cargos")
    n_pay = psql("SELECT count(*) FROM pagos")
    check(8, "POST/PATCH a rutas de admin", "403 en todas, sin cambios en BD",
          f"{codes}; cargos={n_charges}, pagos={n_pay}",
          all(c == 403 for c in codes) and n_charges == "2" and n_pay == "1")

    st, r = call("GET", "/me/statement", admin, note="admin en ruta de miembro")
    check(9, "Admin en GET /me/statement", "403", st, st == 403)

    st, r = call("GET", "/me/statement", note="sin token")
    check(10, "Sin token", "401", st, st == 401)

    # token alterado: rol ADMIN sin volver a firmar
    h, p, s = tok.split(".")
    payload = json.loads(base64.urlsafe_b64decode(p + "=" * (-len(p) % 4)))
    payload_mod = dict(payload)
    for k in ("rol", "role"):
        if k in payload_mod:
            payload_mod[k] = "ADMIN"
    p_mod = base64.urlsafe_b64encode(json.dumps(payload_mod).encode()).decode().rstrip("=")
    st_a, _ = call("GET", "/members", raw_auth=f"Bearer {h}.{p_mod}.{s}", note="token con rol alterado")
    none_h = base64.urlsafe_b64encode(b'{"alg":"none","typ":"JWT"}').decode().rstrip("=")
    st_b, _ = call("GET", "/me/statement", raw_auth=f"Bearer {none_h}.{p_mod}.", note="token alg none")
    check(11, "Token alterado (rol ADMIN / alg none)", "401 / 401", f"{st_a} / {st_b}", st_a == 401 and st_b == 401)

    st_l, _ = call("POST", "/auth/logout", tok, {"refresh_token": refresh}, note="logout socio 1")
    st, _ = call("GET", "/me/statement", tok, note="token tras logout")
    check(12, "Reusar access token tras logout", "401", f"logout {st_l}, luego {st}", st == 401)


# ---------------------------------------------------------------- PF-01
def pf01():
    admin, _, _ = login(ADMIN)
    s1, s2 = member_ids(admin)
    _, c = extraordinary(admin, s1, "300.00", "Cuota extraordinaria techumbre")
    cid = c[0]["id_cargo"]
    plan = [(1, "100.00", "EFECTIVO", "", "100.00", "200.00", "PARCIAL"),
            (2, "120.00", "TRANSFERENCIA", "SPEI 20261217-01", "220.00", "80.00", "PARCIAL"),
            (3, "80.00", "TARJETA", "AUT 448812", "300.00", "0.00", "LIQUIDADO")]
    for step, monto, met, ref, pag, sal, est in plan:
        st, _ = pay(admin, s1, cid, monto, met, ref, note=f"abono {step}")
        ch = charge_of(admin, cid)
        ok = st == 201 and D(ch["monto_pagado"]) == D(pag) and D(ch["saldo_pendiente"]) == D(sal) and ch["estatus"] == est
        check(step, f"Abono {step} de {monto} ({met})", f"201; pagado {pag}, saldo {sal}, {est}",
              f"{st}; pagado {ch['monto_pagado']}, saldo {ch['saldo_pendiente']}, {ch['estatus']}", ok)

    st, r = pay(admin, s1, cid, "0.01", note="abono extra a cargo liquidado")
    ch = charge_of(admin, cid)
    check(4, "Abono 0.01 a cargo liquidado", "422; cargo sin cambios", f"{st} {r.get('error', r)}; saldo {ch['saldo_pendiente']}",
          st == 422 and D(ch["saldo_pendiente"]) == 0)

    st_m, _ = call("POST", "/charges/monthly", admin, {"period": "2026-12", "fecha_vencimiento": "2026-12-31"}, note="cuotas dic")
    cuota = next(x for x in call("GET", "/charges", admin, note="cargos")[1]
                 if x["id_usuario"] == s1 and x["tipo_cargo"] == "CUOTA_MENSUAL")
    st, r = pay(admin, s1, cuota["id_cargo"], "700.00", note="sobrepago cuota 650")
    after = charge_of(admin, cuota["id_cargo"])
    check(5, "Abono 700.00 a cuota con saldo 650.00", "422; saldo sigue 650.00",
          f"{st} {r.get('error', r)}; saldo {after['saldo_pendiente']}", st == 422 and D(after["saldo_pendiente"]) == 650)

    st, r = pay(admin, s1, cuota["id_cargo"], "300.00", "TRANSFERENCIA", "SPEI 1", total="500.00", note="total != detalles")
    check(6, "Total 500.00 con detalles 300.00", "400", f"{st} {r.get('error', r)}", st == 400)

    st, r = pay(admin, s1, cuota["id_cargo"], "10.005", note="tres decimales")
    check(7, "Abono 10.005", "400", f"{st} {r.get('error', r)}", st == 400)

    st, r = pay(admin, s2, cuota["id_cargo"], "50.00", note="abono socio 2 a cargo de socio 1")
    check(8, "Abono del Socio 2 a cargo del Socio 1", "422", f"{st} {r.get('error', r)}", st == 422)

    st, r = pay(admin, s1, cuota["id_cargo"], "50.00", "TRANSFERENCIA", "", note="transferencia sin referencia")
    check(9, "Transferencia sin referencia", "400", f"{st} {r.get('error', r)}", st == 400)

    tok, _, _ = login("0001")
    _, me = call("GET", "/me/statement", tok, note="estado de cuenta socio 1")
    _, mp = call("GET", "/me/payments", tok, note="pagos socio 1")
    extra = next(x for x in me["charges"] if x["id_cargo"] == cid)
    total = sum(D(p["monto_total_recibido"]) for p in mp)
    check(10, "Vista del socio", "Cargo LIQUIDADO saldo 0.00; 3 recibos = 300.00",
          f"{extra['estatus']} saldo {extra['saldo_pendiente']}; {len(mp)} recibos = {total}",
          extra["estatus"] == "LIQUIDADO" and D(extra["saldo_pendiente"]) == 0 and len(mp) == 3 and total == 300)


# ---------------------------------------------------------------- PF-02
def pf02():
    admin, _, _ = login(ADMIN)
    s1, s2 = member_ids(admin)
    _, c1 = extraordinary(admin, s1, "250.00", "Aportación fondo socio 1")
    _, c2 = extraordinary(admin, s2, "150.00", "Aportación fondo socio 2")
    pay(admin, s1, c1[0]["id_cargo"], "250.00", note="pago socio 1")
    pay(admin, s2, c2[0]["id_cargo"], "150.00", note="pago socio 2")

    def fondo(step, desc, ing, egr, disp):
        st, r = call("GET", "/expenses", admin, note=f"fondo paso {step}")
        g = r["global"]
        ok = st == 200 and (D(g["total_ingresos"]), D(g["total_egresos"]), D(g["saldo_acumulado_global"])) == (D(ing), D(egr), D(disp))
        check(step, desc, f"{ing} / {egr} / {disp}",
              f"{g['total_ingresos']} / {g['total_egresos']} / {g['saldo_acumulado_global']}", ok)

    fondo(1, "Fondo inicial", "400.00", "0.00", "400.00")
    st, _ = expense(admin, "150.00", "2026-12-17", "Energía eléctrica", "CFE-1217", note="egreso 150")
    check(2, "Egreso de 150.00", "201", st, st == 201)
    fondo(3, "Fondo tras egreso", "400.00", "150.00", "250.00")
    st, r = expense(admin, "250.01", "2026-12-17", "Compra de sillas", "FAC-0002", note="egreso 250.01")
    g = call("GET", "/expenses", admin, note="fondo tras rechazo")[1]["global"]
    check(4, "Egreso de 250.01 (fondo 250.00)", "422; fondo sigue 250.00",
          f"{st} {r.get('error', r)}; fondo {g['saldo_acumulado_global']}", st == 422 and D(g["saldo_acumulado_global"]) == 250)
    st, _ = expense(admin, "250.00", "2026-12-17", "Compra de sillas", "FAC-0003", note="egreso 250 exacto")
    g = call("GET", "/expenses", admin, note="fondo en cero")[1]["global"]
    check(5, "Egreso de exactamente 250.00", "201; fondo 0.00", f"{st}; fondo {g['saldo_acumulado_global']}",
          st == 201 and D(g["saldo_acumulado_global"]) == 0)
    st, r = expense(admin, "0.01", "2026-12-17", "Papelería", "FAC-0004", note="egreso con fondo 0")
    check(6, "Egreso de 0.01 con fondo 0.00", "422", f"{st} {r.get('error', r)}", st == 422)
    st, r = expense(admin, "10.00", "2026-12-18", "Papelería", "FAC-0005", note="egreso fecha futura")
    check(7, "Egreso con fecha futura", "400", f"{st} {r.get('error', r)}", st == 400)
    tok, _, _ = login("0001")
    st, r = expense(admin, "10.00", "2026-12-17", "Papelería", "FAC-0006", token=tok, note="egreso como socio")
    check(8, "Socio intenta registrar egreso", "403", st, st == 403)
    st, d = call("GET", "/admin/dashboard", admin, note="dashboard")
    g = d["global"]
    check(9, "Dashboard del admin", "400.00 / 400.00 / 0.00",
          f"{g['total_ingresos']} / {g['total_egresos']} / {g['saldo_acumulado_global']}",
          (D(g["total_ingresos"]), D(g["total_egresos"]), D(g["saldo_acumulado_global"])) == (400, 400, 0))


# ---------------------------------------------------------------- PF-03
def pf03():
    admin, _, _ = login(ADMIN)
    s1, s2 = member_ids(admin)
    # Pagos: (fecha_hora local, monto, método, ref, socio)
    pagos = [("2026-10-15 10:00:00", "1000.00", "EFECTIVO", "", s1),
             ("2026-11-01 00:00:00", "500.00", "EFECTIVO", "", s2),
             ("2026-11-15 12:30:00", "300.00", "TRANSFERENCIA", "SPEI 1115-01", s1),
             ("2026-11-30 23:59:00", "150.00", "TARJETA", "AUT 301159", s2),
             ("2026-12-01 00:00:00", "400.00", "EFECTIVO", "", s1)]
    for fecha, monto, met, ref, uid in pagos:
        _, c = extraordinary(admin, uid, monto, f"Aportación {fecha[:10]}", fecha[:10])
        st, p = pay(admin, uid, c[0]["id_cargo"], monto, met, ref, note=f"pago {fecha}")
        assert st == 201, p
        psql(f"UPDATE pagos SET fecha_pago = '{fecha}' WHERE id_pago = {p['id_pago']}")
    # El orden de registro importa para la validación de fondos: egresos después de pagos.
    egresos = [("2026-10-20", "200.00", "Mantenimiento octubre", "FAC-1020"),
               ("2026-11-10", "120.00", "Papelería noviembre", "FAC-1110"),
               ("2026-11-30", "80.00", "Limpieza fin de mes", "FAC-1130"),
               ("2026-12-02", "90.00", "Agua diciembre", "FAC-1202")]
    for fecha, monto, conc, ref in egresos:
        st, e = expense(admin, monto, fecha, conc, ref, note=f"egreso {fecha}")
        assert st == 201, e

    st, cut = call("GET", "/cash-cuts/calculate?fecha_inicio=2026-11-01&fecha_fin=2026-11-30", admin, note="corte noviembre")
    rows = [(1, "saldo_inicial", "800.00"), (2, "ingresos_periodo", "950.00"), (3, "egresos_periodo", "200.00"),
            (4, "flujo_neto", "750.00"), (5, "saldo_final", "1550.00")]
    for step, k, v in rows:
        check(step, k, v, cut[k], st == 200 and D(cut[k]) == D(v))
    bm = {g.get("key") or g.get("label") or g.get("name"): g for g in cut["by_method"]}
    log.append({"note": "by_method", "response": cut["by_method"]})
    got = {}
    for g in cut["by_method"]:
        name = next(str(v) for k, v in g.items() if isinstance(v, str) and v.upper() in ("EFECTIVO", "TRANSFERENCIA", "TARJETA"))
        amt = next(D(v) for k, v in g.items() if k in ("total", "amount", "monto"))
        got[name.upper()] = amt
    check(6, "by_method", "EFECTIVO 500.00, TRANSFERENCIA 300.00, TARJETA 150.00", got,
          got == {"EFECTIVO": D(500), "TRANSFERENCIA": D(300), "TARJETA": D(150)})

    st, dec = call("GET", "/cash-cuts/calculate?fecha_inicio=2026-12-01&fecha_fin=2026-12-17", admin, note="corte diciembre")
    check(7, "Corte 01–17 dic", "inicial 1550.00, ingresos 400.00, egresos 90.00, final 1860.00",
          f"inicial {dec['saldo_inicial']}, ingresos {dec['ingresos_periodo']}, egresos {dec['egresos_periodo']}, final {dec['saldo_final']}",
          (D(dec["saldo_inicial"]), D(dec["ingresos_periodo"]), D(dec["egresos_periodo"]), D(dec["saldo_final"])) == (1550, 400, 90, 1860))

    g = call("GET", "/expenses", admin, note="fondo global")[1]["global"]
    check(8, "Fondo global", "2350.00 / 490.00 / 1860.00",
          f"{g['total_ingresos']} / {g['total_egresos']} / {g['saldo_acumulado_global']}",
          (D(g["total_ingresos"]), D(g["total_egresos"]), D(g["saldo_acumulado_global"])) == (2350, 490, 1860))

    st, saved = call("POST", "/cash-cuts", admin, {"fecha_inicio": "2026-11-01", "fecha_fin": "2026-11-30",
                                                   "observaciones": "Corte de noviembre 2026"}, note="guardar corte")
    _, lst = call("GET", "/cash-cuts", admin, note="listar cortes")
    ok = st == 201 and len(lst) == 1 and (D(lst[0]["saldo_inicial"]), D(lst[0]["ingresos_periodo"]),
                                          D(lst[0]["egresos_periodo"]), D(lst[0]["saldo_final"])) == (800, 950, 200, 1550)
    check(9, "Guardar corte de noviembre", "201; 800 / 950 / 200 / 1550",
          f"{st}; {lst[0]['saldo_inicial']} / {lst[0]['ingresos_periodo']} / {lst[0]['egresos_periodo']} / {lst[0]['saldo_final']}", ok)

    st, r = call("GET", "/cash-cuts/calculate?fecha_inicio=2026-11-30&fecha_fin=2026-11-01", admin, note="rango invertido")
    check(11, "Rango invertido", "400", f"{st} {r.get('error', r)}", st == 400)
    st, r = call("GET", "/cash-cuts/calculate?fecha_inicio=2026-12-01&fecha_fin=2026-12-18", admin, note="fecha futura")
    check(12, "Fecha final futura", "400", f"{st} {r.get('error', r)}", st == 400)
    st, r = call("GET", "/cash-cuts/calculate?fecha_inicio=01-11-2026&fecha_fin=2026-11-30", admin, note="formato inválido")
    check(13, "Formato de fecha inválido", "400", f"{st} {r.get('error', r)}", st == 400)


class Stop(Exception):
    pass


def main():
    case, outdir = sys.argv[1], sys.argv[2]
    reset()
    try:
        {"ps01": ps01, "pf01": pf01, "pf02": pf02, "pf03": pf03}[case]()
    except Stop:
        case = case + "_stop" + os.environ["STOP_AFTER"]
    os.makedirs(outdir, exist_ok=True)
    with open(os.path.join(outdir, f"{case}.json"), "w") as f:
        json.dump({"checks": checks, "log": log}, f, ensure_ascii=False, indent=2)
    for c in checks:
        print(("PASS" if c["ok"] else "FAIL"), c["step"], c["desc"], "|", c["obtained"])
    print(f"{case}: {sum(c['ok'] for c in checks)}/{len(checks)}")


if __name__ == "__main__":
    main()
