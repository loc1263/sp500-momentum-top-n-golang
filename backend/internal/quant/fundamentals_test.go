// Pruebas del respaldo de datos financieros desde los estados financieros.
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-02

package quant

import (
	"math"
	"testing"

	"topwx/internal/company"
)

func tsEntry(typ string, period string, vals ...float64) map[string]any {
	var pts []any
	for i, v := range vals {
		pts = append(pts, map[string]any{"asOfDate": "202" + string(rune('0'+i)) + "-12-31", "periodType": period,
			"reportedValue": map[string]any{"raw": v}})
	}
	return map[string]any{"meta": map[string]any{"type": []any{typ}}, typ: pts}
}

func TestDataFromTimeseriesFallback(t *testing.T) {
	ts := map[string]any{"timeseries": map[string]any{"result": []any{
		tsEntry("quarterlyTotalRevenue", "3M", 100, 100, 100, 100),
		tsEntry("quarterlyOperatingIncome", "3M", 10, 10, 10, 10),
		tsEntry("annualTotalRevenue", "12M", 400),
		tsEntry("annualNetIncome", "12M", 40),
		tsEntry("annualTotalDebt", "12M", 200),
		tsEntry("quarterlyStockholdersEquity", "3M", 100),
		tsEntry("trailingEBITDA", "TTM", 80),
	}}}
	d, err := dataFrom(company.Snapshot{Info: map[string]any{"shortName": "X", "marketCap": 1e9}, TS: ts})
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]float64{"totalRevenue": 400, "operatingMargins": 0.1, "profitMargins": 0.1, "debtToEquity": 200, "ebitda": 80} {
		if v := d.Num[k]; v == nil || math.Abs(*v-want) > 1e-9 {
			t.Errorf("%s = %v, se esperaba %v", k, v, want)
		}
	}
	if _, err := dataFrom(company.Snapshot{Info: map[string]any{"marketCap": 1e9}}); err == nil {
		t.Error("sin info ni series debía fallar")
	}
}
