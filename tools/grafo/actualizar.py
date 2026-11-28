#!/usr/bin/env python3
# Pipeline automático: extrae de la SEC (10-K, 13F, 8-K), valida cada fuente y regenera el JSON del grafo del sitio.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Uso: python actualizar.py [--aceptar-base]
# Cada fuente se valida por separado: si una empeora o falla, conserva su versión anterior y las demás se publican.
# Código de salida 0 si todas las fuentes se actualizaron; 1 si alguna falló (para que lo detecte el programador).

import json
import os
import sys

import calidad
import extraer_10k
import extraer_13f
import extraer_8k
import grafo_tech
import jsonio
import sec
from catalogo import ARCHIVOS, UMBRAL_CONFIANZA, UMBRALIZADAS

MODULOS = {"10k": extraer_10k, "13f": extraer_13f, "8k": extraer_8k}


def elegidos(ruta, fuente):
    """Enlaces (origen, destino, tipo) de un archivo que superan el umbral de confianza de su fuente."""
    return {(e["o"], e["d"], e["t"]) for e in jsonio.leer(ruta, [])
            if fuente not in UMBRALIZADAS or e.get("p", 0) >= UMBRAL_CONFIANZA}


def procesar(fuente, contexto):
    """Actualiza una fuente. Devuelve True si quedó actualizada."""
    ruta = ARCHIVOS[fuente]
    nuevo = ruta.with_name(ruta.stem + ".nuevo.json")
    print(f"\n== {fuente} ==")
    try:
        MODULOS[fuente].ejecutar(nuevo, contexto)
    except (SystemExit, Exception) as exc:
        print(f"[{fuente}] falló: {exc}. Se conserva la versión anterior.")
        nuevo.unlink(missing_ok=True)
        return False
    metricas = calidad.evaluar(jsonio.leer(nuevo), fuente)
    base = calidad.cargar_base(fuente)
    print(json.dumps(metricas))
    problemas = calidad.verificar(metricas, base, permitir_vacio=fuente != "10k")
    if problemas:
        for p in problemas:
            print(f"[{fuente}] PROBLEMA:", p)
        print(f"[{fuente}] No se publicó: se conserva la versión anterior.")
        nuevo.unlink()
        return False
    antes, despues = elegidos(ruta, fuente), elegidos(nuevo, fuente)
    os.replace(nuevo, ruta)
    if base is None or "--aceptar-base" in sys.argv:
        calidad.guardar_base(metricas, fuente)
        print(f"[{fuente}] Referencia de calidad actualizada.")
    for etiqueta, conjunto in (("Nuevos", despues - antes), ("Desaparecidos", antes - despues)):
        if conjunto:
            print(f"[{fuente}] {etiqueta} ({len(conjunto)}): " + ", ".join(f"{o}-{d}[{t}]" for o, d, t in sorted(conjunto)))
    return True


def main():
    try:
        contexto = sec.preparar()
    except SystemExit as exc:
        print(f"No se pudo preparar la descarga: {exc}")
        sys.exit(1)
    resultados = {fuente: procesar(fuente, contexto) for fuente in MODULOS}
    grafo_tech.main()
    fallidas = [f for f, ok in resultados.items() if not ok]
    if fallidas:
        print(f"Fuentes sin actualizar: {', '.join(fallidas)}")
        sys.exit(1)


if __name__ == "__main__":
    main()
