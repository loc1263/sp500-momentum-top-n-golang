// Cliente HTTP de la SEC: ritmo máximo común a todas las goroutines y reintentos con espera creciente. La SEC permite 10 solicitudes por
// segundo por IP y exige identificarse; un bloqueo cuesta más que la velocidad ganada.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-03

package panel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/loc1263/gologx"
)

// maxCuerpo es el tope de lo que se lee de una respuesta; los companyfacts más grandes pesan decenas de MB.
const maxCuerpo = 256 << 20

// leerAcotado lee todo r y falla si supera max bytes.
func leerAcotado(r io.Reader, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err == nil && int64(len(b)) > max {
		err = fmt.Errorf("la respuesta supera %d MB", max>>20)
	}
	return b, err
}

type clienteSEC struct {
	http       *http.Client
	userAgent  string
	intervalo  time.Duration
	reintentos int
	espera     time.Duration

	mu        sync.Mutex
	siguiente time.Time
}

func nuevoClienteSEC(userAgent string, timeout, intervalo time.Duration, reintentos int, espera time.Duration) *clienteSEC {
	return &clienteSEC{http: &http.Client{Timeout: timeout}, userAgent: userAgent, intervalo: intervalo, reintentos: reintentos, espera: espera}
}

// esperarTurno reserva el próximo hueco del ritmo común y duerme hasta él.
func (c *clienteSEC) esperarTurno(ctx context.Context) error {
	if c.intervalo <= 0 {
		return ctx.Err()
	}
	c.mu.Lock()
	turno := c.siguiente
	if now := time.Now(); turno.Before(now) {
		turno = now
	}
	c.siguiente = turno.Add(c.intervalo)
	c.mu.Unlock()
	select {
	case <-time.After(time.Until(turno)):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// reintentar ejecuta f hasta c.reintentos veces; cada intento respeta el ritmo y, si falla, espera más que el anterior.
func (c *clienteSEC) reintentar(ctx context.Context, contexto string, f func() error) error {
	var ultimo error
	for intento := 1; intento <= c.reintentos; intento++ {
		if err := c.esperarTurno(ctx); err != nil {
			return err
		}
		if ultimo = f(); ultimo == nil {
			return nil
		}
		gologx.Debugf("Panel: %s: intento %d/%d falló: %v", contexto, intento, c.reintentos, ultimo)
		select {
		case <-time.After(c.espera * time.Duration(intento)):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return ultimo
}

func (c *clienteSEC) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d en %s", resp.StatusCode, url)
	}
	return resp, nil
}

// json baja una URL y la decodifica en v.
func (c *clienteSEC) json(ctx context.Context, url string, v any) error {
	return c.reintentar(ctx, url, func() error {
		resp, err := c.get(ctx, url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		return json.NewDecoder(io.LimitReader(resp.Body, maxCuerpo)).Decode(v)
	})
}

// texto baja una URL como texto.
func (c *clienteSEC) texto(ctx context.Context, url string) (string, error) {
	var s string
	err := c.reintentar(ctx, url, func() error {
		resp, err := c.get(ctx, url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		b, err := leerAcotado(resp.Body, maxCuerpo)
		s = string(b)
		return err
	})
	return s, err
}
