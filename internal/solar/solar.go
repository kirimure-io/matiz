// Package solar calcula nascer/pôr do sol 100% offline (equações NOAA simplificadas)
// e determina a variante circadiana do Matiz para qualquer localidade e instante.
package solar

import (
	"fmt"
	"math"
	"time"
)

// DaySchedule contém os horários solares e o início de cada uma das 4 janelas circadianas.
type DaySchedule struct {
	Date            time.Time
	Sunrise         time.Time
	Sunset          time.Time
	AlvoradaStart   time.Time
	DiaStart        time.Time
	EntardecerStart time.Time
	NoiteStart      time.Time
	PolarFallback   bool
}

// PeriodInfo descreve a janela circadiana ativa para um instante.
type PeriodInfo struct {
	Variant  string // alvorada | dia | entardecer | noite
	PeriodID string // ex.: "2026-12-19:entardecer"
	Schedule DaySchedule
}

const (
	degToRad = math.Pi / 180.0
	radToDeg = 180.0 / math.Pi
)

// Calculate retorna o cronograma solar para a data e coordenadas (lat, lon em graus).
// Longitude leste positiva, oeste negativa (ex.: Salvador = -12.9714, -38.5014).
func Calculate(date time.Time, lat, lon float64) DaySchedule {
	loc := date.Location()
	y, m, d := date.Date()
	dayStart := time.Date(y, m, d, 0, 0, 0, 0, loc)
	dayOfYear := dayStart.YearDay()

	daysInYear := 365.0
	if isLeap(y) {
		daysInYear = 366.0
	}

	// Ângulo fracionário do ano (radianos) ao meio-dia local.
	gamma := 2.0 * math.Pi / daysInYear * (float64(dayOfYear) - 1.0)

	// Equação do tempo (minutos) — NOAA.
	eqtime := 229.18 * (0.000075 +
		0.001868*math.Cos(gamma) -
		0.032077*math.Sin(gamma) -
		0.014615*math.Cos(2*gamma) -
		0.040849*math.Sin(2*gamma))

	// Declinação solar (radianos) — NOAA.
	decl := 0.006918 -
		0.399912*math.Cos(gamma) +
		0.070257*math.Sin(gamma) -
		0.006758*math.Cos(2*gamma) +
		0.000907*math.Sin(2*gamma) -
		0.002697*math.Cos(3*gamma) +
		0.00148*math.Sin(3*gamma)

	latRad := lat * degToRad
	zenithRad := 90.833 * degToRad // refração atmosférica padrão + raio solar
	cosHA := (math.Cos(zenithRad) / (math.Cos(latRad) * math.Cos(decl))) - (math.Tan(latRad) * math.Tan(decl))

	if math.IsNaN(cosHA) || cosHA < -1.0 || cosHA > 1.0 {
		// Latitude polar extrema: fallback suave para horários fixos.
		sunrise := time.Date(y, m, d, 6, 0, 0, 0, loc)
		sunset := time.Date(y, m, d, 18, 0, 0, 0, loc)
		return buildSchedule(dayStart, sunrise, sunset, true)
	}

	haDeg := math.Acos(cosHA) * radToDeg
	// Offset do fuso local em minutos (ex.: BRT = -180).
	_, offsetSec := dayStart.Zone()
	tzMin := float64(offsetSec) / 60.0

	sunriseMin := 720.0 - 4.0*(lon+haDeg) - eqtime + tzMin
	sunsetMin := 720.0 - 4.0*(lon-haDeg) - eqtime + tzMin

	sunrise := dayStart.Add(time.Duration(math.Round(sunriseMin)) * time.Minute)
	sunset := dayStart.Add(time.Duration(math.Round(sunsetMin)) * time.Minute)
	return buildSchedule(dayStart, sunrise, sunset, false)
}

func buildSchedule(dayStart, sunrise, sunset time.Time, fallback bool) DaySchedule {
	return DaySchedule{
		Date:            dayStart,
		Sunrise:         sunrise,
		Sunset:          sunset,
		AlvoradaStart:   sunrise.Add(-30 * time.Minute),
		DiaStart:        sunrise.Add(90 * time.Minute),
		EntardecerStart: sunset.Add(-90 * time.Minute),
		NoiteStart:      sunset.Add(45 * time.Minute),
		PolarFallback:   fallback,
	}
}

// CurrentPeriod retorna a variante recomendada e o ID único da janela para now.
func CurrentPeriod(now time.Time, lat, lon float64) PeriodInfo {
	sched := Calculate(now, lat, lon)
	var variant string
	periodDate := now
	switch {
	case !now.Before(sched.AlvoradaStart) && now.Before(sched.DiaStart):
		variant = "alvorada"
	case !now.Before(sched.DiaStart) && now.Before(sched.EntardecerStart):
		variant = "dia"
	case !now.Before(sched.EntardecerStart) && now.Before(sched.NoiteStart):
		variant = "entardecer"
	default:
		variant = "noite"
		if now.Before(sched.AlvoradaStart) {
			// Madrugada pertence à mesma janela noturna iniciada na véspera.
			periodDate = now.AddDate(0, 0, -1)
		}
	}
	return PeriodInfo{
		Variant:  variant,
		PeriodID: fmt.Sprintf("%s:%s", periodDate.Format("2006-01-02"), variant),
		Schedule: sched,
	}
}

func isLeap(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}
