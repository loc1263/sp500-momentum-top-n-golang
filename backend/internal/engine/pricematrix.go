// Package engine calcula el ranking de acciones por retorno sobre una matriz de precios (Top actual).
//
// Fecha: 2026-11-19
package engine

import (
	"cmp"
	"math"
	"slices"
	"sort"
	"sync"
	"time"

	"topwx/internal/model"
)

type Matrix struct {
	*model.Prices
	nanCum  []int32
	once    sync.Once
	ffilled []float64
}

func NewMatrix(p *model.Prices) *Matrix {
	rows, cols := p.Rows(), p.Cols()
	nan := make([]int32, (rows+1)*cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			n := nan[i*cols+j]
			if math.IsNaN(p.Px[i*cols+j]) {
				n++
			}
			nan[(i+1)*cols+j] = n
		}
	}
	return &Matrix{Prices: p, nanCum: nan}
}

func (m *Matrix) RowsUntil(when time.Time) int {
	return sort.Search(m.Rows(), func(i int) bool { return m.Dates[i].After(when) })
}

func (m *Matrix) complete(from, to, col int) bool {
	c := m.Cols()
	return m.nanCum[to*c+col] == m.nanCum[from*c+col]
}

type Ranked struct {
	Ticker string
	Return float64
}

func (m *Matrix) Returns(tickers []string, when time.Time, lookback int) (out []Ranked, ok bool) {
	end := m.RowsUntil(when)
	start := end - (lookback + 1)
	if start < 0 {
		return nil, false
	}
	for _, t := range tickers {
		j, found := m.Col(t)
		if !found || !m.complete(start, end, j) {
			continue
		}
		first, last := m.At(start, j), m.At(end-1, j)
		if r := last/first - 1; !math.IsNaN(r) {
			out = append(out, Ranked{t, r})
		}
	}
	slices.SortStableFunc(out, func(a, b Ranked) int { return cmp.Compare(b.Return, a.Return) })
	return out, true
}

func (m *Matrix) LastPrices(tickers []string, when time.Time) []float64 {
	m.once.Do(func() {
		rows, cols := m.Rows(), m.Cols()
		ff := make([]float64, len(m.Px))
		copy(ff, m.Px)
		for i := 1; i < rows; i++ {
			for j := 0; j < cols; j++ {
				if math.IsNaN(ff[i*cols+j]) {
					ff[i*cols+j] = ff[(i-1)*cols+j]
				}
			}
		}
		m.ffilled = ff
	})
	out := make([]float64, len(tickers))
	row := m.RowsUntil(when) - 1
	for k, t := range tickers {
		j, found := m.Col(t)
		if !found || row < 0 {
			out[k] = math.NaN()
			continue
		}
		out[k] = m.ffilled[row*m.Cols()+j]
	}
	return out
}
