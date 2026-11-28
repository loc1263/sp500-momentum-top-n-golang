#!/usr/bin/env python3
# Utilidades comunes de los extractores de la SEC: cliente HTTP con límite de velocidad, CIK y alias de empresas.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28

import html
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from datetime import date, timedelta
from html.parser import HTMLParser

import jsonio
from catalogo import CIKS, NODOS

VENTANA_ANIOS = 3
MAX_FALLOS = 0.25  # fracción de empresas con error de descarga tolerada antes de abortar
REINTENTOS = 4  # intentos por descarga ante cortes o límites de la SEC (429, 5xx), con espera creciente
ESPERA_ENTRE_PEDIDOS = 0.15  # la SEC permite 10 pedidos por segundo

ALIAS = {
    "NVDA": ["NVIDIA"], "AMD": ["Advanced Micro Devices", "AMD"], "AVGO": ["Broadcom"],
    "QCOM": ["Qualcomm"], "MRVL": ["Marvell"], "INTC": ["Intel"], "ARM": ["Arm Holdings", "Arm Limited"],
    "MU": ["Micron"], "TSM": ["TSMC", "Taiwan Semiconductor"], "GFS": ["GlobalFoundries"], "AMKR": ["Amkor"],
    "ASML": ["ASML"], "AMAT": ["Applied Materials"], "LRCX": ["Lam Research"], "KLAC": ["KLA Corporation", "KLA"],
    "SNPS": ["Synopsys"], "CDNS": ["Cadence Design", "Cadence"], "SMCI": ["Super Micro"], "DELL": ["Dell"],
    "HPE": ["Hewlett Packard Enterprise", "HPE"], "ANET": ["Arista"], "CSCO": ["Cisco"], "CRDO": ["Credo"],
    "ALAB": ["Astera Labs"], "MSFT": ["Microsoft"], "AMZN": ["Amazon", "AWS"], "GOOGL": ["Alphabet", "Google"],
    "META": ["Meta Platforms", "Facebook"], "ORCL": ["Oracle"], "CRWV": ["CoreWeave"], "AAPL": ["Apple"],
    "EQIX": ["Equinix"], "DLR": ["Digital Realty"], "VRT": ["Vertiv"], "ETN": ["Eaton"],
    "GEV": ["GE Vernova"], "CEG": ["Constellation Energy"], "VST": ["Vistra"], "TLN": ["Talen"],
    "BE": ["Bloom Energy"], "APH": ["Amphenol"], "NBIS": ["Nebius"], "CORZ": ["Core Scientific"],
    "APLD": ["Applied Digital"], "IREN": ["IREN", "Iris Energy"], "CIFR": ["Cipher Mining"],
    "PWR": ["Quanta Services"], "EME": ["EMCOR"], "FIX": ["Comfort Systems"], "STRL": ["Sterling Infrastructure"],
    "TT": ["Trane Technologies", "Trane"], "JCI": ["Johnson Controls"], "NVT": ["nVent"], "MOD": ["Modine"],
    "CAT": ["Caterpillar"], "CMI": ["Cummins"], "NRG": ["NRG Energy"], "OKLO": ["Oklo"], "CCJ": ["Cameco"],
    "WMB": ["Williams Companies"], "D": ["Dominion Energy"], "SO": ["Southern Company", "Georgia Power"],
    "AEP": ["American Electric Power"], "ETR": ["Entergy"], "NEE": ["NextEra Energy", "NextEra"],
    "DUK": ["Duke Energy"], "JBL": ["Jabil"], "FLEX": ["Flex Ltd"], "CLS": ["Celestica"], "FN": ["Fabrinet"],
    "COHR": ["Coherent Corp"], "LITE": ["Lumentum"], "CIEN": ["Ciena"], "GLW": ["Corning"],
    "WDC": ["Western Digital"], "STX": ["Seagate"], "SNDK": ["SanDisk"], "P": ["Everpure", "Pure Storage"],
    "NTAP": ["NetApp"], "TXN": ["Texas Instruments"], "ADI": ["Analog Devices"], "NXPI": ["NXP"],
    "ON": ["onsemi", "ON Semiconductor"], "MCHP": ["Microchip"], "TER": ["Teradyne"], "PLTR": ["Palantir"],
    "CRM": ["Salesforce"], "NOW": ["ServiceNow"], "SNOW": ["Snowflake"],
    "IBM": ["IBM", "International Business Machines"], "TSLA": ["Tesla"],
}

SUFIJOS = re.compile(r"[,.]?\s+(?:inc|corp|corporation|co|company|ltd|limited|plc|n\.v|holdings?|group|s\.a)\.?$", re.I)


class Patrones(dict):
    """{ticker: patrón del alias}; `cualquiera` detecta de una vez si una frase nombra a alguna empresa."""

    def __init__(self, alias):
        super().__init__({t: re.compile(r"\b(?:" + "|".join(re.escape(a) for a in al) + r")\b") for t, al in alias.items()})
        todos = sorted({a for al in alias.values() for a in al}, key=len, reverse=True)
        self.cualquiera = re.compile(r"\b(?:" + "|".join(re.escape(a) for a in todos) + r")\b")


def armar_patrones(alias):
    return Patrones(alias)


PATRON = armar_patrones(ALIAS)


def nombre_corto(nombre):
    """Nombre comercial sin sufijos legales; None si queda demasiado corto o ambiguo."""
    previo = None
    while previo != nombre:
        previo, nombre = nombre, SUFIJOS.sub("", nombre).strip(" ,.")
    return nombre if len(nombre) >= 5 else None


def alias_con_nombres_sec(registro):
    """Suma el nombre vigente según la SEC, para que un cambio de nombre no deje de detectarse."""
    alias = {t: list(al) for t, al in ALIAS.items()}
    for clave, datos in registro.items():
        corto = nombre_corto(datos.get("nombre", ""))
        if clave in alias and corto:
            for variante in {corto, corto.title()} if corto.isupper() else {corto}:
                if variante not in alias[clave]:
                    alias[clave].append(variante)
    return alias


class Texto(HTMLParser):
    OMITIR = {"script", "style", "ix:header"}
    BLOQUES = {"p", "div", "br", "tr", "li", "table", "h1", "h2", "h3", "h4"}

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.partes, self.omitir = [], 0

    def handle_starttag(self, tag, attrs):
        if tag in self.OMITIR:
            self.omitir += 1
        elif tag in self.BLOQUES:
            self.partes.append(" ")

    def handle_endtag(self, tag):
        if tag in self.OMITIR:
            self.omitir = max(0, self.omitir - 1)

    def handle_data(self, data):
        if not self.omitir:
            self.partes.append(data)


def html_a_texto(contenido):
    p = Texto()
    p.feed(contenido)
    return re.sub(r"\s+", " ", html.unescape("".join(p.partes))).strip()


class Sec:
    def __init__(self, user_agent):
        self.ua = user_agent
        self.ultimo = 0.0

    def get(self, url):
        """Descarga url respetando el límite de la SEC; reintenta cortes de red, 429 y errores 5xx."""
        req = urllib.request.Request(url, headers={"User-Agent": self.ua, "Accept-Encoding": "identity"})
        for intento in range(1, REINTENTOS + 1):
            espera = ESPERA_ENTRE_PEDIDOS - (time.time() - self.ultimo)
            if espera > 0:
                time.sleep(espera)
            try:
                with urllib.request.urlopen(req, timeout=60) as r:
                    self.ultimo = time.time()
                    return r.read()
            except (urllib.error.URLError, TimeoutError, ConnectionError) as exc:
                self.ultimo = time.time()
                definitivo = isinstance(exc, urllib.error.HTTPError) and exc.code not in (429, 500, 502, 503, 504)
                if definitivo or intento == REINTENTOS:
                    raise
                time.sleep(2 ** intento)

    def tickers(self):
        datos = json.loads(self.get("https://www.sec.gov/files/company_tickers.json"))
        return {v["ticker"]: v["cik_str"] for v in datos.values()}

    def empresa(self, cik):
        return json.loads(self.get(f"https://data.sec.gov/submissions/CIK{cik:010d}.json"))

    def archivos(self, base):
        """Nombre y tamaño de los archivos de una presentación."""
        datos = json.loads(self.get(f"{base}/index.json"))
        return [(f["name"], int(f["size"] or 0)) for f in datos["directory"]["item"]]

    def texto(self, url):
        return html_a_texto(self.get(url).decode("utf-8", "replace"))


def informes(datos, cik, formas, items=None, maximo=3):
    """Informes recientes de una empresa. items: si se indica, solo 8-K que traten alguno de esos ítems."""
    corte = (date.today() - timedelta(days=365 * VENTANA_ANIOS)).isoformat()
    rec = datos["filings"]["recent"]
    salida = []
    for i, forma in enumerate(rec["form"]):
        fecha = rec["filingDate"][i]
        if forma not in formas or fecha < corte:
            continue
        if items and not set(items) & set(rec["items"][i].split(",")):
            continue
        acc = rec["accessionNumber"][i].replace("-", "")
        base = f"https://www.sec.gov/Archives/edgar/data/{cik}/{acc}"
        salida.append({"forma": forma, "fecha": fecha, "acc": acc, "base": base,
                       "url": f"{base}/{rec['primaryDocument'][i]}", "periodo": rec["reportDate"][i]})
    return salida[:maximo]


def preparar(claves=None):
    """Resuelve CIK y datos de cada empresa. Devuelve (cliente, {clave: {cik, datos}}, registro)."""
    ua = os.environ.get("SEC_USER_AGENT")
    if not ua:
        raise SystemExit('Falta SEC_USER_AGENT (p. ej. "Nombre correo@dominio"): la SEC lo exige.')
    claves = [c.upper() for c in claves] if claves else [t for t in NODOS if t in ALIAS]
    sec = Sec(ua)
    por_ticker = sec.tickers()
    registro = jsonio.leer(CIKS, {})
    empresas, fallos = {}, 0
    for k in claves:
        try:
            cik = registro.get(k, {}).get("cik") or por_ticker.get(k)
            if not cik:
                print(f"{k}: sin CIK en la SEC, se omite")
                fallos += 1
                continue
            datos = sec.empresa(cik)
            actual = (datos.get("tickers") or [k])[0]
            if actual != k:
                print(f"AVISO {k}: el CIK {cik} cotiza ahora como {actual}; actualizar NODOS")
            registro[k] = {"cik": cik, "ticker_sec": actual, "nombre": datos.get("name", "")}
            empresas[k] = {"cik": cik, "datos": datos}
        except Exception as exc:  # una empresa caída no debe detener las demás
            print(f"{k}: error ({exc})")
            fallos += 1
    limitar_fallos(fallos, len(claves))
    jsonio.escribir(CIKS, registro, indent=1)
    return sec, empresas, registro


def limitar_fallos(fallos, total):
    """Aborta si fallaron demasiadas descargas: mejor conservar lo anterior que publicar datos a medias."""
    if fallos > MAX_FALLOS * max(1, total):
        raise SystemExit(f"Demasiados errores de descarga ({fallos}/{total}); se aborta sin escribir resultados.")


def limpiar_cache(carpeta, patron, vigentes):
    """Borra de la caché los archivos que ya no usa ningún informe de la ventana de años."""
    for archivo in carpeta.glob(patron):
        if archivo.name not in vigentes:
            archivo.unlink()


def principal(ejecutar, salida, unidad):
    """Punto de entrada de cada extractor: `python extraer_x.py [TICKER ...]`. Con tickers no limpia la caché."""
    args = sys.argv[1:]
    n = ejecutar(salida, preparar(args or None), completo=not args)
    print(f"OK: {salida.name} ({n} {unidad})")
