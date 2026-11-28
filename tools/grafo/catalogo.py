#!/usr/bin/env python3
# Catálogo del grafo de relaciones entre empresas tecnológicas de EE. UU.: las empresas (NODOS), la referencia curada
# de memoria (ENLACES) y la configuración compartida por los extractores, la validación y el generador del JSON.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Para ampliar: agregar empresas a NODOS (y sus alias en sec.py); no hay posiciones que calcular.
# Fuentes del grafo: enlaces_10k/13f/8k.json (documentos de la SEC) y la referencia curada (memoria), apagada por defecto.

from pathlib import Path

# ticker: (nombre, sector, cotiza_en_EEUU)
NODOS = {
    # Diseño de chips
    "NVDA": ("NVIDIA", "Chips", True),
    "AMD": ("AMD", "Chips", True),
    "AVGO": ("Broadcom", "Chips", True),
    "QCOM": ("Qualcomm", "Chips", True),
    "MRVL": ("Marvell", "Chips", True),
    "INTC": ("Intel", "Chips", True),
    "ARM": ("Arm", "Chips", True),
    # Memoria
    "MU": ("Micron", "Memoria y almacenamiento", True),
    # Fabricación y empaque
    "TSM": ("TSMC (ADR)", "Fabricación", True),
    "GFS": ("GlobalFoundries", "Fabricación", True),
    "AMKR": ("Amkor", "Fabricación", True),
    # Equipos y software de diseño
    "ASML": ("ASML (ADR)", "Herramientas", True),
    "AMAT": ("Applied Materials", "Herramientas", True),
    "LRCX": ("Lam Research", "Herramientas", True),
    "KLAC": ("KLA", "Herramientas", True),
    "SNPS": ("Synopsys", "Herramientas", True),
    "CDNS": ("Cadence", "Herramientas", True),
    # Servidores y redes
    "SMCI": ("Super Micro", "Servidores y redes", True),
    "DELL": ("Dell", "Servidores y redes", True),
    "HPE": ("HP Enterprise", "Servidores y redes", True),
    "ANET": ("Arista", "Servidores y redes", True),
    "CSCO": ("Cisco", "Servidores y redes", True),
    "CRDO": ("Credo", "Servidores y redes", True),
    "ALAB": ("Astera Labs", "Servidores y redes", True),
    # Nubes e IA
    "MSFT": ("Microsoft", "Nubes e IA", True),
    "AMZN": ("Amazon", "Nubes e IA", True),
    "GOOGL": ("Alphabet", "Nubes e IA", True),
    "META": ("Meta", "Nubes e IA", True),
    "ORCL": ("Oracle", "Nubes e IA", True),
    "CRWV": ("CoreWeave", "Nubes e IA", True),
    # Dispositivos
    "AAPL": ("Apple", "Dispositivos", True),
    "APH": ("Amphenol", "Servidores y redes", True),
    "JBL": ("Jabil", "Servidores y redes", True),
    "FLEX": ("Flex", "Servidores y redes", True),
    "CLS": ("Celestica", "Servidores y redes", True),
    "FN": ("Fabrinet", "Servidores y redes", True),
    "COHR": ("Coherent", "Servidores y redes", True),
    "LITE": ("Lumentum", "Servidores y redes", True),
    "CIEN": ("Ciena", "Servidores y redes", True),
    "GLW": ("Corning", "Servidores y redes", True),
    # Almacenamiento
    "WDC": ("Western Digital", "Memoria y almacenamiento", True),
    "STX": ("Seagate", "Memoria y almacenamiento", True),
    "SNDK": ("SanDisk", "Memoria y almacenamiento", True),
    "P": ("Everpure (ex Pure Storage)", "Memoria y almacenamiento", True),
    "NTAP": ("NetApp", "Memoria y almacenamiento", True),
    # Semiconductores analógicos y de potencia
    "TXN": ("Texas Instruments", "Chips", True),
    "ADI": ("Analog Devices", "Chips", True),
    "NXPI": ("NXP", "Chips", True),
    "ON": ("onsemi", "Chips", True),
    "MCHP": ("Microchip", "Chips", True),
    "TER": ("Teradyne", "Herramientas", True),
    # Software y clientes de IA
    "PLTR": ("Palantir", "Software", True),
    "CRM": ("Salesforce", "Software", True),
    "NOW": ("ServiceNow", "Software", True),
    "SNOW": ("Snowflake", "Software", True),
    "IBM": ("IBM", "Software", True),
    "TSLA": ("Tesla", "Dispositivos", True),
    "NBIS": ("Nebius", "Nubes e IA", True),
    # Centros de datos y capacidad de cómputo alojada
    "EQIX": ("Equinix", "Centros de datos", True),
    "DLR": ("Digital Realty", "Centros de datos", True),
    "CORZ": ("Core Scientific", "Centros de datos", True),
    "APLD": ("Applied Digital", "Centros de datos", True),
    "IREN": ("IREN", "Centros de datos", True),
    "CIFR": ("Cipher Mining", "Centros de datos", True),
    # Construcción e ingeniería
    "PWR": ("Quanta Services", "Construcción", True),
    "EME": ("EMCOR", "Construcción", True),
    "FIX": ("Comfort Systems", "Construcción", True),
    "STRL": ("Sterling Infrastructure", "Construcción", True),
    # Equipos eléctricos, climatización y respaldo
    "VRT": ("Vertiv", "Equipos eléctricos y clima", True),
    "ETN": ("Eaton", "Equipos eléctricos y clima", True),
    "TT": ("Trane", "Equipos eléctricos y clima", True),
    "JCI": ("Johnson Controls", "Equipos eléctricos y clima", True),
    "NVT": ("nVent", "Equipos eléctricos y clima", True),
    "MOD": ("Modine", "Equipos eléctricos y clima", True),
    "CAT": ("Caterpillar", "Equipos eléctricos y clima", True),
    "CMI": ("Cummins", "Equipos eléctricos y clima", True),
    # Generación y combustible
    "GEV": ("GE Vernova", "Energía", True),
    "CEG": ("Constellation", "Energía", True),
    "VST": ("Vistra", "Energía", True),
    "TLN": ("Talen", "Energía", True),
    "NRG": ("NRG Energy", "Energía", True),
    "BE": ("Bloom Energy", "Energía", True),
    "OKLO": ("Oklo", "Energía", True),
    "CCJ": ("Cameco", "Energía", True),
    "WMB": ("Williams", "Energía", True),
    # Empresas eléctricas reguladas
    "D": ("Dominion Energy", "Empresas eléctricas", True),
    "SO": ("Southern Company", "Empresas eléctricas", True),
    "AEP": ("American Electric Power", "Empresas eléctricas", True),
    "ETR": ("Entergy", "Empresas eléctricas", True),
    "NEE": ("NextEra Energy", "Empresas eléctricas", True),
    "DUK": ("Duke Energy", "Empresas eléctricas", True),
}

# Referencia curada de memoria, sin documento: fuente "memoria" (apagada por defecto en el HTML) y verdad conocida
# para medir la calidad de los extractores (calidad.py). (origen, destino, tipo):
#   suministra: origen provee productos o servicios a destino
#   invierte:   origen tiene una inversión o participación en destino
#   compite:    rivales directos (sin dirección)
ENLACES = []


def sumin(origen, *destinos):
    ENLACES.extend((origen, d, "suministra") for d in destinos)


def invierte(origen, *destinos):
    ENLACES.extend((origen, d, "invierte") for d in destinos)


def compite(*grupo):
    ENLACES.extend((a, b, "compite") for i, a in enumerate(grupo) for b in grupo[i + 1:])


# Equipos y software de diseño
sumin("ASML", "TSM", "INTC", "MU")
sumin("AMAT", "TSM", "INTC", "MU", "GFS")
sumin("LRCX", "TSM", "INTC", "MU")
sumin("KLAC", "TSM", "INTC", "MU", "GFS")
sumin("SNPS", "NVDA", "AMD", "AVGO", "QCOM", "MRVL", "INTC", "ARM")
sumin("CDNS", "NVDA", "AMD", "AVGO", "QCOM", "MRVL", "INTC", "ARM")
# Fabricación, memoria, empaque
sumin("TSM", "NVDA", "AMD", "AAPL", "AVGO", "QCOM", "MRVL", "INTC")
sumin("GFS", "AMD", "QCOM")
sumin("AMKR", "NVDA", "AAPL", "QCOM")
sumin("MU", "NVDA", "AMD")
sumin("ARM", "AAPL", "QCOM", "NVDA", "AMZN")
# Chips hacia servidores y nubes
sumin("NVDA", "SMCI", "DELL", "HPE", "MSFT", "AMZN", "GOOGL", "META", "ORCL", "CRWV")
sumin("AMD", "SMCI", "DELL", "HPE", "MSFT", "META", "ORCL")
sumin("AVGO", "GOOGL", "META", "ANET", "CSCO", "AAPL")
sumin("MRVL", "AMZN", "MSFT", "GOOGL")
sumin("QCOM", "AAPL")
sumin("INTC", "DELL", "HPE", "SMCI")
sumin("CRDO", "AMZN", "MSFT")
sumin("ALAB", "AMZN", "NVDA")
# Servidores y redes hacia nubes
sumin("SMCI", "CRWV", "ORCL")
sumin("DELL", "CRWV", "ORCL", "META")
sumin("HPE", "ORCL")
sumin("ANET", "MSFT", "META")
sumin("CSCO", "MSFT", "AMZN")
# Nubes entre sí
sumin("CRWV", "MSFT", "META")
sumin("ORCL", "META")
# Centros de datos y energía
sumin("EQIX", "MSFT", "AMZN", "GOOGL", "META", "ORCL")
sumin("DLR", "MSFT", "AMZN", "GOOGL", "META", "ORCL")
sumin("VRT", "EQIX", "DLR", "CRWV", "MSFT", "META")
sumin("ETN", "EQIX", "DLR", "CRWV", "MSFT", "META")
sumin("GEV", "VST", "CEG", "TLN", "NRG", "D", "SO", "AEP", "ETR", "NEE", "DUK")
sumin("CEG", "MSFT", "META")
sumin("VST", "META")
sumin("TLN", "AMZN")
sumin("BE", "ORCL", "EQIX", "AEP")
# Capacidad alojada para nubes de GPU y nubes grandes
sumin("CORZ", "CRWV")
sumin("APLD", "CRWV")
sumin("IREN", "MSFT")
sumin("CIFR", "AMZN")
sumin("NBIS", "MSFT", "META")
sumin("NVDA", "NBIS", "IREN", "APLD", "CORZ")
sumin("APH", "NVDA")
# Ensamblaje, óptica y almacenamiento
sumin("FN", "NVDA", "CSCO")
sumin("JBL", "AMZN", "AAPL", "CSCO")
sumin("CLS", "GOOGL", "AMZN", "META")
sumin("FLEX", "NVDA", "CSCO")
sumin("COHR", "NVDA")
sumin("LITE", "NVDA", "AAPL")
sumin("CIEN", "MSFT", "AMZN", "GOOGL", "META")
sumin("GLW", "AAPL")
sumin("WDC", "AMZN", "MSFT", "GOOGL", "META")
sumin("STX", "AMZN", "MSFT", "GOOGL", "META")
sumin("SNDK", "DELL")
sumin("P", "META")
sumin("NTAP", "MSFT", "GOOGL", "AMZN")
# Chips analógicos, pruebas y software
sumin("TXN", "NVDA")
sumin("ON", "NVDA")
sumin("NXPI", "AAPL")
sumin("TER", "AMKR", "TSM", "NVDA")
sumin("NVDA", "IBM", "TSLA", "PLTR", "NOW")
sumin("AMD", "IBM")
sumin("TSM", "TSLA")
sumin("AMZN", "SNOW", "PLTR")
sumin("MSFT", "SNOW", "PLTR")
sumin("GOOGL", "SNOW", "PLTR")
# Construcción y equipos del centro de datos
sumin("PWR", "D", "SO", "AEP", "ETR", "NEE", "DUK", "GEV")
sumin("EME", "EQIX", "DLR")
sumin("FIX", "EQIX", "DLR")
sumin("STRL", "EQIX", "DLR")
sumin("TT", "EQIX", "DLR")
sumin("JCI", "EQIX", "DLR")
sumin("NVT", "EQIX", "DLR")
sumin("MOD", "EQIX", "DLR")
sumin("CAT", "EQIX", "DLR")
sumin("CMI", "EQIX", "DLR")
# Energía hacia centros de datos y nubes
sumin("D", "AMZN", "EQIX", "DLR")
sumin("SO", "META", "GOOGL")
sumin("AEP", "AMZN", "MSFT", "GOOGL", "META")
sumin("ETR", "META", "AMZN")
sumin("NEE", "GOOGL", "META")
sumin("DUK", "AMZN", "MSFT")
sumin("OKLO", "META", "EQIX")
sumin("WMB", "META")
sumin("CCJ", "CEG", "VST", "D")

invierte("NVDA", "INTC", "CRWV")

compite("NVDA", "AMD", "INTC")
compite("AVGO", "MRVL")
compite("AMAT", "LRCX", "KLAC")
compite("SNPS", "CDNS")
compite("DELL", "SMCI", "HPE")
compite("MSFT", "AMZN", "GOOGL", "ORCL")
compite("ANET", "CSCO")
compite("EQIX", "DLR")
compite("TSM", "INTC")
compite("CEG", "VST", "TLN", "NRG")
compite("VRT", "ETN")
compite("TT", "JCI")
compite("CAT", "CMI")
compite("CRWV", "NBIS")
compite("CORZ", "APLD", "IREN", "CIFR")
compite("PWR", "EME", "FIX", "STRL")
compite("WDC", "STX")
compite("MU", "SNDK")
compite("P", "NTAP")
compite("TXN", "ADI", "NXPI", "ON", "MCHP")
compite("COHR", "LITE")
compite("JBL", "FLEX", "CLS", "FN")
compite("CRM", "NOW")
compite("IBM", "ORCL")

SALIDA = Path(__file__).resolve().parents[2] / "frontend" / "public" / "grafo" / "grafo.json"
ARCHIVOS = {
    "10k": Path(__file__).with_name("enlaces_10k.json"),
    "13f": Path(__file__).with_name("enlaces_13f.json"),
    "8k": Path(__file__).with_name("enlaces_8k.json"),
}
# Cuello de botella: empresa con muchos clientes visibles y sin proveedor alternativo en su sector (ver grafo.js).
CUELLO = {"dependientes": 3, "sin_alternativa": 2, "fraccion": 0.5}
UMBRALIZADAS = ("10k", "8k")  # fuentes de texto libre: se filtran por puntaje; 13F es dato estructurado
FUENTES = [  # id, texto, color, activa por defecto
    ("10k", "10-K / 20-F / 40-F", "#185FA5", True),
    ("13f", "13F (participaciones)", "#0F6E56", True),
    ("8k", "8-K (acuerdos)", "#BA7517", True),
    ("memoria", "Memoria de Claude (sin documento)", "#888780", False),
]
CIKS = Path(__file__).with_name("ciks.json")
UMBRAL_CONFIANZA = 4  # puntaje mínimo (ver extraer_10k.resumir) para mostrar por defecto un enlace de 10-K


def clave(o, d, t):
    return (t, *sorted((o, d))) if t in ("compite", "acuerdo") else (t, o, d)
