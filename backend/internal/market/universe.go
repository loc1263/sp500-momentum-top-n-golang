// Define los universos de acciones (por capitalización mínima) con sus etiquetas y títulos.
//
// Fecha: 2026-11-19

package market

import (
	"fmt"
	"math"

	"topwx/internal/config"
)

const (
	LargeCapB = 10
	MegaCapB  = 200

	FullIndexLabel = "índice completo"
)

type Universe struct {
	Shares         map[string]float64
	MinCapBillions float64
}

func (u *Universe) MinCapUSD() float64 { return u.MinCapBillions * 1e9 }

func (u *Universe) Select(tickers []string, prices []float64) []string {
	var out []string
	for i, t := range tickers {
		sh, ok := u.Shares[t]
		if !ok || math.IsNaN(prices[i]) {
			continue
		}
		if prices[i]*sh >= u.MinCapUSD() {
			out = append(out, t)
		}
	}
	return out
}

func ExplicitMinCap(cfg config.Config, largeCap bool, minCapBillions *float64) (float64, bool) {
	if minCapBillions != nil {
		return *minCapBillions, true
	}
	if largeCap {
		return cfg.Universe.MinCapBillions, true
	}
	return 0, false
}

func Label(minCapB float64) string {
	switch {
	case minCapB == 0:
		return FullIndexLabel
	case minCapB >= MegaCapB:
		return "mega-cap"
	case minCapB >= LargeCapB:
		return "large-cap + mega-cap"
	}
	return fmt.Sprintf("cap. ≥ US$ %g B", minCapB)
}

func Title(minCapB float64) string {
	if minCapB == 0 {
		return ""
	}
	return " " + Label(minCapB)
}
