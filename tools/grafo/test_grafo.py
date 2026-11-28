#!/usr/bin/env python3
# Tests de los scripts del grafo (sin red): extractores, validación de calidad, unión de fuentes y descargas con reintento.
# Autor: Luis Oyanader C + Claude
# Fecha: 2026-11-28
#
# Uso: python -m unittest test_grafo   (desde tools/grafo)

import tempfile
import unittest
import urllib.error
from pathlib import Path
from unittest import mock

import calidad
import extraer_10k
import extraer_13f
import extraer_8k
import grafo_tech
import jsonio
import sec
from catalogo import ENLACES, NODOS

REGISTRO = {t: {"cik": i, "ticker_sec": t, "nombre": n} for i, (t, n) in enumerate(
    [("NVDA", "NVIDIA CORP"), ("TSM", "TAIWAN SEMICONDUCTOR MANUFACTURING CO LTD"), ("AAPL", "Apple Inc.")], 1)}
PATRON = sec.armar_patrones(sec.alias_con_nombres_sec(REGISTRO))


class Catalogo(unittest.TestCase):
    def test_enlaces_curados_usan_empresas_conocidas(self):
        desconocidos = {t for o, d, _ in ENLACES for t in (o, d) if t not in NODOS}
        self.assertEqual(desconocidos, set())

    def test_todas_las_empresas_tienen_alias_para_los_extractores(self):
        self.assertEqual(sorted(t for t in NODOS if t not in sec.ALIAS), [])

    def test_combinar_marca_la_fuente_de_cada_enlace(self):
        enlaces = grafo_tech.combinar()
        self.assertTrue(enlaces)
        self.assertTrue(all(e["o"] in NODOS and e["d"] in NODOS and e["src"] for e in enlaces))
        self.assertEqual(len({(e["t"], e["o"], e["d"]) for e in enlaces}), len(enlaces))


class Extractor10K(unittest.TestCase):
    def test_proveedor_con_frase_fuerte(self):
        texto = "We rely on TSMC as our sole foundry to manufacture our GPUs and networking chips for data centers."
        hallazgos = extraer_10k.analizar(texto, "NVDA", PATRON)
        self.assertEqual(list(hallazgos), [("TSM", "NVDA", "suministra")])
        self.assertTrue(hallazgos[("TSM", "NVDA", "suministra")][0][1])

    def test_cliente_invierte_el_sentido(self):
        texto = "Apple accounted for 15% of our total revenue in fiscal year 2026 and is our largest customer."
        self.assertIn(("NVDA", "AAPL", "suministra"), extraer_10k.analizar(texto, "NVDA", PATRON))

    def test_competidor_no_tiene_direccion(self):
        texto = "Our principal competitors include Apple and other large technology companies worldwide."
        self.assertIn(("AAPL", "NVDA", "compite"), extraer_10k.analizar(texto, "NVDA", PATRON))

    def test_ignora_biografias_y_frases_sin_otra_empresa(self):
        self.assertEqual(extraer_10k.analizar("Mr. Smith served as a director of Apple before joining the company.", "NVDA", PATRON), {})
        self.assertEqual(extraer_10k.analizar("We rely on a single supplier to manufacture our products worldwide.", "NVDA", PATRON), {})

    def test_resumir_penaliza_el_sentido_contrario(self):
        def ev(doc, fecha, fuerte=True):
            return {"doc": doc, "form": "10-K", "fecha": fecha, "url": "u", "frase": "f", "fuerte": fuerte}
        acumulado = {
            ("TSM", "NVDA", "suministra"): [ev("NVDA", "2025-01-01"), ev("TSM", "2025-02-01"), ev("NVDA", "2026-01-01")],
            ("NVDA", "TSM", "suministra"): [ev("NVDA", "2025-01-01", False)],
        }
        filas = {(f["o"], f["d"]): f for f in extraer_10k.resumir(acumulado, REGISTRO)}
        self.assertEqual(filas[("TSM", "NVDA")]["p"], 3 + 3 + 2 - 1)  # 3 informes, bilateral, 2 fuertes, menos el inverso
        self.assertEqual(filas[("NVDA", "TSM")]["p"], 1 - 8)


class Extractor13F(unittest.TestCase):
    XML = b"""<informationTable xmlns="http://www.sec.gov/edgar/document/thirteenf/informationtable">
      <infoTable><nameOfIssuer>INTEL CORP</nameOfIssuer><value>5000</value><shrsOrPrnAmt><sshPrnamt>100</sshPrnamt></shrsOrPrnAmt></infoTable>
      <infoTable><nameOfIssuer>APPLE INC</nameOfIssuer><value>9</value><shrsOrPrnAmt><sshPrnamt>1</sshPrnamt></shrsOrPrnAmt><putCall>Put</putCall></infoTable>
    </informationTable>"""

    def test_lee_posiciones_y_excluye_opciones(self):
        self.assertEqual(extraer_13f.leer_posiciones(self.XML), [("INTEL CORP", 5000.0, 100)])


class Extractor8K(unittest.TestCase):
    def test_acuerdo_entre_dos_empresas(self):
        texto = "NVIDIA entered into a supply agreement with TSMC to secure advanced packaging capacity through 2028."
        self.assertEqual(list(extraer_8k.analizar(texto, "NVDA", PATRON)), [("NVDA", "TSM", "acuerdo")])

    def test_sin_acuerdo_no_hay_enlace(self):
        self.assertEqual(extraer_8k.analizar("TSMC reported record quarterly revenue and strong demand for its services.", "NVDA", PATRON), {})


class Calidad(unittest.TestCase):
    BASE = {"seleccionados": 100, "relevantes": 40, "exactitud": 0.95, "cobertura": 0.30, "contradicciones": 1}

    def test_corrida_igual_a_la_referencia_es_aceptable(self):
        self.assertEqual(calidad.verificar(dict(self.BASE), self.BASE), [])

    def test_detecta_degradaciones(self):
        peor = dict(self.BASE, seleccionados=30, exactitud=0.60, cobertura=0.10, contradicciones=9)
        self.assertEqual(len(calidad.verificar(peor, self.BASE)), 5)

    def test_fuente_vacia_solo_se_tolera_si_se_permite(self):
        vacia = dict(self.BASE, seleccionados=0, relevantes=0, exactitud=None, cobertura=0.0)
        self.assertTrue(calidad.verificar(vacia, None))
        self.assertEqual(calidad.verificar(vacia, None, permitir_vacio=True), [])


class Descargas(unittest.TestCase):
    def cliente(self):
        c = sec.Sec("test test@example.com")
        return c

    def respuesta(self, datos):
        r = mock.MagicMock()
        r.__enter__.return_value.read.return_value = datos
        return r

    def test_reintenta_errores_transitorios(self):
        error = urllib.error.HTTPError("u", 503, "x", {}, None)
        with mock.patch("urllib.request.urlopen", side_effect=[error, self.respuesta(b"ok")]) as abrir, \
                mock.patch("time.sleep"):
            self.assertEqual(self.cliente().get("http://x"), b"ok")
        self.assertEqual(abrir.call_count, 2)

    def test_no_reintenta_errores_definitivos(self):
        error = urllib.error.HTTPError("u", 404, "x", {}, None)
        with mock.patch("urllib.request.urlopen", side_effect=error) as abrir, mock.patch("time.sleep"):
            with self.assertRaises(urllib.error.HTTPError):
                self.cliente().get("http://x")
        self.assertEqual(abrir.call_count, 1)

    def test_limite_de_fallos(self):
        sec.limitar_fallos(2, 10)
        with self.assertRaises(SystemExit):
            sec.limitar_fallos(3, 10)


class EscrituraJson(unittest.TestCase):
    def test_usa_lf_y_conserva_tildes(self):
        with tempfile.TemporaryDirectory() as d:
            ruta = Path(d) / "sub" / "x.json"
            jsonio.escribir(ruta, {"a": "ñandú", "b": [1, 2]}, indent=1)
            crudo = ruta.read_bytes()
        self.assertNotIn(b"\r", crudo)
        self.assertIn("ñandú".encode("utf-8"), crudo)
        self.assertTrue(crudo.endswith(b"\n"))


if __name__ == "__main__":
    unittest.main()
