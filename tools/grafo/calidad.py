#!/usr/bin/env python3
# Mide la calidad de cada extractor contra los enlaces curados y detecta degradaciones.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Uso: python calidad.py [10k|13f|8k] [--aceptar]   evalúa esa fuente; --aceptar fija las métricas como referencia.
#
# Los enlaces curados son la verdad conocida. Sobre los enlaces de la fuente que superan el umbral se mide:
#  - exactitud: de los que tocan un par ya curado, cuántos coinciden (tipo y sentido; en 8-K basta el par);
#  - cobertura: qué parte de lo curado aplicable a esa fuente vuelve a aparecer;
#  - contradicciones: suministros deducidos en sentido contrario al curado.
# Una corrida que empeora respecto de la referencia no se publica (ver actualizar.py).

import json
import sys
from pathlib import Path

import jsonio
from catalogo import ARCHIVOS, ENLACES, UMBRAL_CONFIANZA, UMBRALIZADAS, clave

MIN_RELEVANTES = 5  # por debajo de este tamaño de muestra, la exactitud no es concluyente
CAIDA_EXACTITUD = 0.10
CAIDA_COBERTURA = 0.10
CAIDA_TAMANO = 0.40
EXACTITUD_MINIMA = 0.70
EXTRA_CONTRADICCIONES = 3


def ruta_base(fuente):
    return Path(__file__).with_name(f"metricas_base_{fuente}.json")


def evaluar(candidatos, fuente="10k"):
    curados = {clave(o, d, t) for o, d, t in ENLACES}
    pares_vinculo = {frozenset((o, d)) for o, d, t in ENLACES if t != "compite"}
    # Un enlace solo se compara con lo curado de su misma familia: una inversión no contradice un suministro.
    pares_familia = {
        "suministra": {frozenset((o, d)) for o, d, t in ENLACES if t == "suministra"},
        "invierte": {frozenset((o, d)) for o, d, t in ENLACES if t == "invierte"},
        "compite": {frozenset((o, d)) for o, d, t in ENLACES if t == "compite"},
        "acuerdo": pares_vinculo,
    }
    elegidos = [e for e in candidatos if fuente not in UMBRALIZADAS or e["p"] >= UMBRAL_CONFIANZA]
    claves = {clave(e["o"], e["d"], e["t"]) for e in elegidos}

    def coincide(e):
        if e["t"] == "acuerdo":
            return frozenset((e["o"], e["d"])) in pares_vinculo
        return clave(e["o"], e["d"], e["t"]) in curados

    relevantes = [e for e in elegidos if frozenset((e["o"], e["d"])) in pares_familia[e["t"]]]
    exactos = sum(coincide(e) for e in relevantes)
    if fuente == "8k":
        objetivo, hallados = pares_vinculo, {frozenset((e["o"], e["d"])) for e in elegidos}
    elif fuente == "13f":
        objetivo, hallados = {k for k in curados if k[0] == "invierte"}, claves
    else:
        objetivo, hallados = curados, claves
    contradicen = sum(e["t"] == "suministra" and ("suministra", e["d"], e["o"]) in curados for e in elegidos)
    return {
        "umbral": UMBRAL_CONFIANZA,
        "seleccionados": len(elegidos),
        "relevantes": len(relevantes),
        "exactitud": round(exactos / len(relevantes), 3) if relevantes else None,
        "cobertura": round(len(objetivo & hallados) / len(objetivo), 3) if objetivo else None,
        "contradicciones": contradicen,
    }


def cargar_base(fuente="10k"):
    return jsonio.leer(ruta_base(fuente))


def guardar_base(metricas, fuente="10k"):
    jsonio.escribir(ruta_base(fuente), metricas, indent=1)


def verificar(m, base, permitir_vacio=False):
    """Devuelve la lista de problemas; vacía si la corrida es aceptable."""
    problemas = []
    if m["seleccionados"] == 0 and not permitir_vacio:
        problemas.append("ningún enlace supera el umbral de confianza (¿falló la extracción?)")
    if m["relevantes"] >= MIN_RELEVANTES and m["exactitud"] < EXACTITUD_MINIMA:
        problemas.append(f"exactitud {m['exactitud']:.0%} bajo el mínimo absoluto {EXACTITUD_MINIMA:.0%}")
    if base:
        if m["seleccionados"] < base["seleccionados"] * (1 - CAIDA_TAMANO):
            problemas.append(f"enlaces seleccionados {m['seleccionados']} vs {base['seleccionados']} de referencia")
        if m["relevantes"] >= MIN_RELEVANTES and base["exactitud"] is not None \
                and m["exactitud"] < base["exactitud"] - CAIDA_EXACTITUD:
            problemas.append(f"exactitud {m['exactitud']:.0%} vs {base['exactitud']:.0%} de referencia")
        if None not in (base["cobertura"], m["cobertura"]) and m["cobertura"] < base["cobertura"] - CAIDA_COBERTURA:
            problemas.append(f"cobertura {m['cobertura']:.0%} vs {base['cobertura']:.0%} de referencia")
        if m["contradicciones"] > base["contradicciones"] + EXTRA_CONTRADICCIONES:
            problemas.append(f"contradicciones {m['contradicciones']} vs {base['contradicciones']} de referencia")
    return problemas


def main():
    fuente = next((a for a in sys.argv[1:] if a in ARCHIVOS), "10k")
    metricas = evaluar(jsonio.leer(ARCHIVOS[fuente], []), fuente)
    print(json.dumps(metricas, indent=1))
    problemas = verificar(metricas, cargar_base(fuente), permitir_vacio=fuente != "10k")
    for p in problemas:
        print("PROBLEMA:", p)
    if "--aceptar" in sys.argv:
        guardar_base(metricas, fuente)
        print(f"Referencia guardada en {ruta_base(fuente).name}")
    sys.exit(1 if problemas else 0)


if __name__ == "__main__":
    main()
