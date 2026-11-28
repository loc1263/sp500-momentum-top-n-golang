#!/usr/bin/env python3
# Extrae relaciones proveedor/cliente/competidor desde los 10-K, 20-F y 40-F de la SEC, con puntaje de confianza.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Uso: SEC_USER_AGENT="Nombre correo@dominio" python extraer_10k.py [TICKER ...]
# Para ejecución automática usar actualizar.py, que además valida la calidad antes de publicar.
#
# Diseño:
#  - Las empresas se identifican por CIK (ciks.json); el ticker puede cambiar, el CIK no.
#  - Solo cuentan informes de los últimos VENTANA_ANIOS años: un enlace que ningún informe reciente repite caduca solo.
#  - Cada enlace recibe un puntaje (ver resumir) según repetición entre años, corroboración de ambas empresas y
#    tipo de frase. La publicación filtra por umbral; aquí se guardan todos los candidatos.

import re
from pathlib import Path

import jsonio
from sec import (PATRON, alias_con_nombres_sec, armar_patrones, informes, limitar_fallos, limpiar_cache, preparar,
                 principal)

RAIZ = Path(__file__).parent
CACHE = RAIZ / "cache_10k"
SALIDA = RAIZ / "enlaces_10k.json"
FORMULARIOS = ("10-K", "20-F", "40-F")
MAX_INFORMES = 3

PROVEEDOR = re.compile(r"\bsuppl(?:y|ies|ier|iers)\b|manufactur|foundry|fabricat|wafers? |purchase[sd]? (?:from|of)|"
                       r"rel(?:y|ies|iance) (?:on|upon)|depend(?:s|ent|ence)? (?:on|upon)|licens\w+ from|assembl", re.I)
CLIENTE = re.compile(r"\bcustomers?\b|\bsales? to\b|\bsold to\b|revenue from|accounted for|purchas(?:es|ed|ing) (?:our|by)", re.I)
COMPETENCIA = re.compile(r"\bcompet", re.I)
BIOGRAFIA = re.compile(r"\b(?:director|officer|board of directors|served as|prior to joining|joined)\b", re.I)
# Frases estructurales: afirman la relación en lugar de mencionarla de pasada.
FUERTE_PROV = re.compile(r"\b(?:sole|single|primary|principal|key|critical)[- ](?:source|supplier|foundry)|"
                         r"rel(?:y|ies|iance) (?:on|upon)|depend(?:s|ent|ence)? (?:on|upon)|"
                         r"we (?:use|utilize|purchase|source|outsource)|manufactured by|fabricated by", re.I)
FUERTE_CLI = re.compile(r"(?:accounted for|represent\w*|comprised|constitut\w*)[^.]{0,60}?\d+(?:\.\d+)?\s?%|"
                        r"\d+(?:\.\d+)?\s?% of (?:our |total |net |consolidated )*(?:revenue|sales)|"
                        r"(?:largest|significant|major|principal|key|top) customers?", re.I)
FUERTE_COMP = re.compile(r"(?:principal|primary|main|key|major|direct)\s+competitors?|competitors? (?:include|are)|"
                         r"compete (?:directly )?with", re.I)
MAX_FRASE = 450
MAX_EVIDENCIAS = 6


def analizar(texto, ticker, patron=PATRON):
    """Devuelve {(origen, destino, tipo): [(frase, es_fuerte)]} para las demás empresas citadas en el documento."""
    hallazgos = {}
    for frase in re.split(r"(?<=[.;])\s+(?=[A-Z])", texto):
        if not 40 < len(frase) <= MAX_FRASE or not patron.cualquiera.search(frase) or BIOGRAFIA.search(frase):
            continue
        citadas = [t for t, pat in patron.items() if t != ticker and pat.search(frase)]
        if not citadas or len(citadas) > 3:
            continue
        prov, cli, comp = bool(PROVEEDOR.search(frase)), bool(CLIENTE.search(frase)), bool(COMPETENCIA.search(frase))
        for otra in citadas:
            if comp:
                clave, fuerte = (*sorted((ticker, otra)), "compite"), bool(FUERTE_COMP.search(frase))
            elif prov != cli:
                if prov:
                    clave, fuerte = (otra, ticker, "suministra"), bool(FUERTE_PROV.search(frase))
                else:
                    clave, fuerte = (ticker, otra, "suministra"), bool(FUERTE_CLI.search(frase))
            else:
                continue
            hallazgos.setdefault(clave, []).append((frase, fuerte))
    return hallazgos


def resumir(acumulado, ciks):
    """Convierte las evidencias en enlaces con puntaje.

    puntaje = informes distintos (máx. 4) + 3 si ambas empresas lo mencionan + frases fuertes (máx. 2);
    en suministros se resta el puntaje del sentido contrario, para no publicar la dirección dudosa.
    """
    filas = {}
    for (o, d, t), evs in acumulado.items():
        docs = {(e["doc"], e["fecha"]) for e in evs}
        fuertes = {(e["doc"], e["fecha"]) for e in evs if e["fuerte"]}
        bilateral = {o, d} <= {e["doc"] for e in evs}
        filas[(o, d, t)] = {
            "o": o, "d": d, "t": t, "o_cik": ciks[o]["cik"], "d_cik": ciks[d]["cik"],
            "p": min(4, len(docs)) + (3 if bilateral else 0) + min(2, len(fuertes)),
            "informes": len(docs), "bilateral": bilateral, "fuertes": len(fuertes),
            "ultima": max(e["fecha"] for e in evs),
            "ev": sorted(evs, key=lambda e: (e["fuerte"], e["fecha"]), reverse=True)[:MAX_EVIDENCIAS],
        }
    brutos = {clave: fila["p"] for clave, fila in filas.items()}  # puntajes antes de restar, para que el orden no importe
    for (o, d, t), fila in filas.items():
        if t == "suministra":
            fila["p"] -= brutos.get((d, o, t), 0)
    return sorted(filas.values(), key=lambda f: (f["o"], f["d"], f["t"]))


def ejecutar(destino=SALIDA, contexto=None, completo=True):
    """Descarga y analiza los informes; escribe los enlaces candidatos en destino. Devuelve su cantidad."""
    sec, empresas, registro = contexto or preparar()
    CACHE.mkdir(exist_ok=True)
    lista, fallos = {}, 0
    for k, emp in empresas.items():
        try:
            lista[k] = []
            for inf in informes(emp["datos"], emp["cik"], FORMULARIOS, maximo=MAX_INFORMES):
                archivo = CACHE / f"{emp['cik']}_{inf['forma']}_{inf['fecha']}.txt"
                if not archivo.exists():
                    archivo.write_text(sec.texto(inf["url"]), encoding="utf-8")
                lista[k].append((inf["forma"], inf["fecha"], inf["url"], archivo))
            print(f"{k}: {len(lista[k])} informe(s)")
        except Exception as exc:
            print(f"{k}: error ({exc})")
            fallos += 1
    limitar_fallos(fallos, len(empresas))
    if completo:
        limpiar_cache(CACHE, "*.txt", {a.name for ls in lista.values() for *_, a in ls})

    patron = armar_patrones(alias_con_nombres_sec(registro))
    acumulado = {}
    for k, ls in lista.items():
        for forma, fecha, url, archivo in ls:
            for clave, frases in analizar(archivo.read_text(encoding="utf-8"), k, patron).items():
                if clave[0] in registro and clave[1] in registro:
                    acumulado.setdefault(clave, []).extend(
                        {"doc": k, "form": forma, "fecha": fecha, "url": url, "frase": f, "fuerte": fuerte}
                        for f, fuerte in frases[:3])
    salida = resumir(acumulado, registro)
    jsonio.escribir(destino, salida, indent=1)
    return len(salida)


if __name__ == "__main__":
    principal(ejecutar, SALIDA, "enlaces candidatos")
