#!/usr/bin/env python3
# Extrae acuerdos entre empresas del grafo desde los formularios 8-K (ítems 1.01, 7.01 y 8.01) de la SEC.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Uso: SEC_USER_AGENT="Nombre correo@dominio" python extraer_8k.py [TICKER ...]
# Un 8-K informa hechos puntuales; el ítem 1.01 es la firma de un acuerdo material. Se lee el cuerpo del 8-K y su
# comunicado de prensa (anexo 99). El sentido (quién suministra a quién) no es fiable en estos textos, así que el
# enlace es de tipo "acuerdo", sin dirección.

import re
from pathlib import Path

import jsonio
from sec import alias_con_nombres_sec, armar_patrones, informes, limitar_fallos, limpiar_cache, preparar, principal

RAIZ = Path(__file__).parent
CACHE = RAIZ / "cache_8k"
SALIDA = RAIZ / "enlaces_8k.json"
ITEMS = ("1.01", "7.01", "8.01")
MAX_INFORMES = 15
MAX_ANEXOS = 2
MAX_FRASE = 1200
MAX_EVIDENCIAS = 6

ACUERDO = re.compile(
    r"\b(?:entered|enter|entering) into\b[^.]{0,150}?\b(?:agreements?|contracts?|memorand(?:um|a)|letters? of intent|term sheets?)\b|"
    r"\b(?:power purchase agreements?|PPAs?|supply agreements?|purchase agreements?|master (?:services|supply) agreements?|"
    r"collaboration agreements?|strategic (?:partnership|collaboration)|lease agreements?|definitive agreements?)\b", re.I)
BIOGRAFIA = re.compile(r"\b(?:director|officer|board of directors|served as|prior to joining)\b", re.I)
ANEXO = re.compile(r"ex-?99", re.I)


def analizar(texto, doc, patron):
    """{(a, b, 'acuerdo'): [frases]} para las demás empresas nombradas en frases que mencionan un acuerdo."""
    hallazgos = {}
    for frase in re.split(r"(?<=[.;])\s+(?=[A-Z])", texto):
        if not 40 < len(frase) <= MAX_FRASE or not patron.cualquiera.search(frase) or BIOGRAFIA.search(frase)                 or not ACUERDO.search(frase):
            continue
        citadas = [t for t, pat in patron.items() if t != doc and pat.search(frase)]
        if 0 < len(citadas) <= 3:
            for otra in citadas:
                hallazgos.setdefault((*sorted((doc, otra)), "acuerdo"), []).append(frase)
    return hallazgos


def resumir(acumulado, registro):
    """Puntaje = 3 (la frase afirma un acuerdo) + presentaciones distintas (máx. 2) + 2 si ambas empresas lo informan."""
    filas = []
    for (a, b, t), evs in acumulado.items():
        presentaciones = {(e["doc"], e["acc"]) for e in evs}
        bilateral = {a, b} <= {e["doc"] for e in evs}
        filas.append({
            "o": a, "d": b, "t": t, "o_cik": registro[a]["cik"], "d_cik": registro[b]["cik"],
            "p": 3 + min(2, len(presentaciones)) + (2 if bilateral else 0),
            "informes": len(presentaciones), "bilateral": bilateral, "fuertes": len(presentaciones),
            "ultima": max(e["fecha"] for e in evs),
            "ev": sorted(evs, key=lambda e: e["fecha"], reverse=True)[:MAX_EVIDENCIAS],
        })
    return sorted(filas, key=lambda f: (f["o"], f["d"]))


def texto_presentacion(sec, inf):
    """Cuerpo del 8-K más sus primeros anexos 99 (comunicados de prensa)."""
    partes = [sec.texto(inf["url"])]
    anexos = [n for n, _ in sec.archivos(inf["base"]) if ANEXO.search(n) and n.lower().endswith((".htm", ".html", ".txt"))]
    partes += [sec.texto(f"{inf['base']}/{n}") for n in anexos[:MAX_ANEXOS]]
    return "\n".join(partes)


def ejecutar(destino=SALIDA, contexto=None, completo=True):
    """Descarga y analiza los 8-K recientes; escribe los acuerdos candidatos en destino. Devuelve su cantidad."""
    sec, empresas, registro = contexto or preparar()
    CACHE.mkdir(exist_ok=True)
    patron = armar_patrones(alias_con_nombres_sec(registro))
    acumulado, vigentes, fallos = {}, set(), 0
    for k, emp in empresas.items():
        n = 0
        try:
            lista = informes(emp["datos"], emp["cik"], ("8-K",), items=ITEMS, maximo=MAX_INFORMES)
        except Exception as exc:
            print(f"{k}: error ({exc})")
            fallos += 1
            continue
        for inf in lista:
            archivo = CACHE / f"{emp['cik']}_{inf['acc']}.txt"
            vigentes.add(archivo.name)
            try:
                if not archivo.exists():
                    archivo.write_text(texto_presentacion(sec, inf), encoding="utf-8")
            except Exception as exc:  # un 8-K ilegible no detiene a los demás
                print(f"{k} {inf['fecha']}: error ({exc})")
                fallos += 1
                continue
            for clave, frases in analizar(archivo.read_text(encoding="utf-8"), k, patron).items():
                if clave[0] in registro and clave[1] in registro:
                    n += 1
                    acumulado.setdefault(clave, []).extend(
                        {"doc": k, "form": "8-K", "fecha": inf["fecha"], "acc": inf["acc"], "url": inf["url"],
                         "frase": f[:600], "fuerte": True} for f in frases[:2])
        print(f"{k}: {len(lista)} 8-K, {n} acuerdo(s) detectado(s)")
    limitar_fallos(fallos, len(empresas))
    if completo:
        limpiar_cache(CACHE, "*.txt", vigentes)
    salida = resumir(acumulado, registro)
    jsonio.escribir(destino, salida, indent=1)
    return len(salida)


if __name__ == "__main__":
    principal(ejecutar, SALIDA, "acuerdos candidatos")
