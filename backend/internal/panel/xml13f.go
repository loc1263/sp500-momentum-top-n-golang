// Lectura de la tabla de posiciones (informationTable) de un 13F-HR.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"strconv"
	"strings"
)

type posicion13F struct {
	Emisor, Clase, CUSIP string
	Valor, Acciones      uint64
	Tipo, PutCall        string
}

var desescape = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&amp;", "&")

func numero13F(s string) uint64 {
	n, err := strconv.ParseUint(strings.ReplaceAll(s, ",", ""), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// nombreEtiqueta quita la barra, los atributos y el prefijo de espacio de nombres: ns1:infoTable e infoTable son lo mismo.
func nombreEtiqueta(marca string) string {
	marca = strings.TrimLeft(marca, "/")
	if i := strings.IndexFunc(marca, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '/' }); i >= 0 {
		marca = marca[:i]
	}
	if i := strings.LastIndex(marca, ":"); i >= 0 {
		marca = marca[i+1:]
	}
	return marca
}

// leerTabla13F extrae las posiciones del XML. La tabla es plana y sencilla, así que se recorre por etiquetas: se ignora el prefijo de
// espacio de nombres y los atributos.
func leerTabla13F(xml string) []posicion13F {
	var posiciones []posicion13F
	var actual *posicion13F
	resto := xml
	for {
		inicio := strings.IndexByte(resto, '<')
		if inicio < 0 {
			break
		}
		fin := strings.IndexByte(resto[inicio:], '>')
		if fin < 0 {
			break
		}
		marca := resto[inicio+1 : inicio+fin]
		resto = resto[inicio+fin+1:]
		if strings.HasPrefix(marca, "?") || strings.HasPrefix(marca, "!") {
			continue
		}
		if strings.HasPrefix(marca, "/") {
			if nombreEtiqueta(marca) == "infoTable" && actual != nil {
				posiciones = append(posiciones, *actual)
				actual = nil
			}
			continue
		}
		// El texto que sigue a una etiqueta de apertura pertenece a ella.
		etiqueta := nombreEtiqueta(marca)
		if etiqueta == "infoTable" && !strings.HasSuffix(marca, "/") {
			actual = &posicion13F{}
		}
		if actual == nil {
			continue
		}
		texto, _, _ := strings.Cut(resto, "<")
		valor := desescape.Replace(strings.TrimSpace(texto))
		switch etiqueta {
		case "nameOfIssuer":
			actual.Emisor = valor
		case "titleOfClass":
			actual.Clase = valor
		case "cusip":
			actual.CUSIP = strings.ToUpper(valor)
		case "value":
			actual.Valor = numero13F(valor)
		case "sshPrnamt":
			actual.Acciones = numero13F(valor)
		case "sshPrnamtType":
			actual.Tipo = valor
		case "putCall":
			actual.PutCall = valor
		}
	}
	return posiciones
}
