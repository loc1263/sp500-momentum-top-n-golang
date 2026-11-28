#!/usr/bin/env python3
# Lectura y escritura de JSON de los scripts del grafo: UTF-8 y saltos de línea LF en cualquier sistema, para que una
# corrida en Windows y otra en GitHub Actions produzcan los mismos bytes y git no vea cambios donde no los hay.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28

import json
from pathlib import Path


def leer(ruta, defecto=None):
    """JSON de ruta; defecto si el archivo no existe."""
    ruta = Path(ruta)
    return json.loads(ruta.read_text(encoding="utf-8")) if ruta.exists() else defecto


def escribir(ruta, datos, **opciones):
    """Escribe datos como JSON (sin escapar tildes) con LF y una línea final; crea las carpetas que falten."""
    ruta = Path(ruta)
    ruta.parent.mkdir(parents=True, exist_ok=True)
    with ruta.open("w", encoding="utf-8", newline="\n") as f:
        f.write(json.dumps(datos, ensure_ascii=False, **opciones) + "\n")
