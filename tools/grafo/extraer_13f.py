#!/usr/bin/env python3
# Extrae participaciones accionarias entre empresas del grafo desde los formularios 13F de la SEC.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Uso: SEC_USER_AGENT="Nombre correo@dominio" python extraer_13f.py [TICKER ...]
# Un 13F lista las acciones que una empresa declara tener en otras: es un dato estructurado, no texto libre,
# por lo que todos los enlaces llevan el puntaje máximo. Solo cubre a las empresas del grafo que presentan 13F.

import re
import xml.etree.ElementTree as ET
from pathlib import Path

import jsonio
from sec import alias_con_nombres_sec, informes, limpiar_cache, preparar, principal

RAIZ = Path(__file__).parent
CACHE = RAIZ / "cache_13f"
SALIDA = RAIZ / "enlaces_13f.json"
PUNTAJE = 10
MIN_ALIAS = 4  # alias más cortos darían coincidencias espurias con nombres de emisores
CAMBIO_UNIDADES = "2023-01-01"  # antes de esta fecha el valor se reportaba en miles de dólares


def local(tag):
    return tag.rsplit("}", 1)[-1]


def leer_posiciones(contenido):
    """[(emisor, valor_reportado, acciones)] de una tabla de información 13F; excluye opciones."""
    posiciones = []
    for fila in ET.fromstring(contenido).iter():
        if local(fila.tag) != "infoTable":
            continue
        campos = {local(c.tag): c for c in fila}
        if "putCall" in campos or "nameOfIssuer" not in campos:
            continue
        cantidad = campos.get("shrsOrPrnAmt")
        acciones = next((c.text for c in cantidad if local(c.tag) == "sshPrnamt"), "0") if cantidad is not None else "0"
        posiciones.append((campos["nameOfIssuer"].text or "", float(campos["value"].text or 0), int(float(acciones))))
    return posiciones


def patrones_emisor(registro):
    alias = alias_con_nombres_sec(registro)
    return {k: re.compile(r"^(?:" + "|".join(re.escape(a.upper()) for a in al if len(a) >= MIN_ALIAS) + r")\b")
            for k, al in alias.items() if any(len(a) >= MIN_ALIAS for a in al) and k in registro}


def ejecutar(destino=SALIDA, contexto=None, completo=True):
    """Lee el último 13F de cada empresa que lo presente. Devuelve la cantidad de enlaces escritos."""
    sec, empresas, registro = contexto or preparar()
    CACHE.mkdir(exist_ok=True)
    patrones = patrones_emisor(registro)
    salida, vigentes = [], set()
    for k, emp in empresas.items():
        try:
            recientes = informes(emp["datos"], emp["cik"], ("13F-HR",), maximo=1)
            if not recientes:
                continue
            inf = recientes[0]
            tabla = max((a for a in sec.archivos(inf["base"]) if a[0].lower().endswith(".xml")
                         and a[0] != "primary_doc.xml"), key=lambda a: a[1], default=None)
            if not tabla:
                continue
            archivo = CACHE / f"{emp['cik']}_{inf['acc']}.xml"
            vigentes.add(archivo.name)
            if not archivo.exists():
                archivo.write_bytes(sec.get(f"{inf['base']}/{tabla[0]}"))
            miles = inf["fecha"] < CAMBIO_UNIDADES
            tenencias = {}
            for emisor, valor, acciones in leer_posiciones(archivo.read_bytes()):
                nombre = re.sub(r"[.,]", "", emisor.upper())
                for destino_k, pat in patrones.items():
                    if destino_k != k and pat.match(nombre):
                        previo = tenencias.get(destino_k, (emisor, 0.0, 0))
                        tenencias[destino_k] = (emisor, previo[1] + valor * (1000 if miles else 1), previo[2] + acciones)
            for d, (emisor, valor, acciones) in tenencias.items():
                frase = (f"{k} declara en su 13F al {inf['periodo']} una posición en {emisor.title()}: "
                         f"{acciones:,} acciones, valor US$ {valor:,.0f}.")
                salida.append({
                    "o": k, "d": d, "t": "invierte", "o_cik": registro[k]["cik"], "d_cik": registro[d]["cik"],
                    "p": PUNTAJE, "informes": 1, "bilateral": False, "fuertes": 1, "ultima": inf["periodo"],
                    "ev": [{"doc": k, "form": "13F-HR", "fecha": inf["fecha"], "url": inf["base"], "frase": frase,
                            "fuerte": True}]})
            print(f"{k}: 13F {inf['fecha']}, {len(tenencias)} participación(es)")
        except Exception as exc:
            print(f"{k}: error ({exc})")
    if completo:
        limpiar_cache(CACHE, "*.xml", vigentes)
    jsonio.escribir(destino, sorted(salida, key=lambda e: (e["o"], e["d"])), indent=1)
    return len(salida)


if __name__ == "__main__":
    principal(ejecutar, SALIDA, "enlaces")
