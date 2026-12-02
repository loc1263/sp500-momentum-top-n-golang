#!/usr/bin/env python3
# Genera frontend/public/grafo/grafo.json: datos del grafo de relaciones entre empresas tecnológicas de EE. UU.
# (la página «Grafo» del sitio, frontend/src/views/GrafoView.vue, los dibuja).
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Uso: python grafo_tech.py  ->  une las fuentes (SEC + memoria) y escribe el JSON en el sitio; no necesita internet.
# Las empresas y los enlaces curados están en catalogo.py.

import jsonio
from catalogo import ARCHIVOS, CIKS, CUELLO, ENLACES, FUENTES, NODOS, SALIDA, UMBRAL_CONFIANZA, UMBRALIZADAS, clave


def combinar():
    """Une las fuentes en un enlace por relación: {o, d, t, src: {fuente: {p, ev}}}."""
    por_cik = {v["cik"]: k for k, v in jsonio.leer(CIKS, {}).items() if k in NODOS}
    todos = {}

    def agregar(o, d, t, fuente, p, ev):
        e = todos.setdefault(clave(o, d, t), {"o": o, "d": d, "t": t, "src": {}})
        e["src"][fuente] = {"p": p, "ev": ev}

    for o, d, t in ENLACES:
        agregar(o, d, t, "memoria", None, [])
    for fuente, ruta in ARCHIVOS.items():
        for e in jsonio.leer(ruta, []):
            o, d = por_cik.get(e.get("o_cik"), e["o"]), por_cik.get(e.get("d_cik"), e["d"])
            if o in NODOS and d in NODOS:
                agregar(o, d, e["t"], fuente, e["p"], e["ev"])
    return list(todos.values())


def main():
    desconocidos = {t for o, d, _ in ENLACES for t in (o, d) if t not in NODOS}
    if desconocidos:
        raise SystemExit(f"Tickers en ENLACES que no están en NODOS: {sorted(desconocidos)}")
    ciks = jsonio.leer(CIKS, {})
    datos = {
        "umbral": UMBRAL_CONFIANZA,
        "umbralizadas": list(UMBRALIZADAS),
        "cuello": CUELLO,
        "fuentes": [{"id": i, "txt": t, "color": c, "activa": a} for i, t, c, a in FUENTES],
        "nodos": [{"id": t, "tk": ciks.get(t, {}).get("ticker_sec", t), "n": n, "s": s, "us": us}
                  for t, (n, s, us) in NODOS.items()],
        "enlaces": combinar(),
    }
    jsonio.escribir(SALIDA, datos, separators=(",", ":"))
    print(f"OK: {SALIDA} ({len(NODOS)} empresas, {len(datos['enlaces'])} enlaces)")


if __name__ == "__main__":
    main()
