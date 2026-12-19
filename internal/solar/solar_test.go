package solar

import (
	"testing"
	"time"
)

func TestSalvadorEquinoxAndSolstice(t *testing.T) {
	brt := time.FixedZone("BRT", -3*3600)
	date := time.Date(2026, 12, 19, 10, 0, 0, 0, brt)
	s := Calculate(date, -12.9714, -38.5014)
	if s.PolarFallback {
		t.Fatal("Salvador não deve cair em fallback polar")
	}
	// Em dezembro em Salvador, o sol nasce por volta de 05:00 e se põe por volta de 17:45-18:05 BRT.
	if s.Sunrise.Hour() < 4 || s.Sunrise.Hour() > 6 {
		t.Fatalf("nascer do sol fora da faixa esperada em Salvador: %s", s.Sunrise.Format("15:04"))
	}
	if s.Sunset.Hour() < 17 || s.Sunset.Hour() > 19 {
		t.Fatalf("pôr do sol fora da faixa esperada em Salvador: %s", s.Sunset.Format("15:04"))
	}
	if !s.AlvoradaStart.Before(s.DiaStart) || !s.DiaStart.Before(s.EntardecerStart) || !s.EntardecerStart.Before(s.NoiteStart) {
		t.Fatal("janelas circadianas fora de ordem")
	}
}

func TestCurrentPeriodWindows(t *testing.T) {
	brt := time.FixedZone("BRT", -3*3600)
	s := Calculate(time.Date(2026, 6, 21, 12, 0, 0, 0, brt), -23.5505, -46.6333)
	cases := []struct {
		when time.Time
		want string
	}{
		{s.AlvoradaStart.Add(5 * time.Minute), "alvorada"},
		{s.DiaStart.Add(30 * time.Minute), "dia"},
		{s.EntardecerStart.Add(15 * time.Minute), "entardecer"},
		{s.NoiteStart.Add(15 * time.Minute), "noite"},
		{s.AlvoradaStart.Add(-30 * time.Minute), "noite"},
	}
	for _, tc := range cases {
		info := CurrentPeriod(tc.when, -23.5505, -46.6333)
		if info.Variant != tc.want {
			t.Fatalf("em %s: obtido %q, esperado %q", tc.when.Format("15:04"), info.Variant, tc.want)
		}
	}
}

func TestLisboaAndPolarFallback(t *testing.T) {
	wet := time.FixedZone("WET", 0)
	sLis := Calculate(time.Date(2026, 3, 20, 12, 0, 0, 0, wet), 38.7223, -9.1393)
	if sLis.PolarFallback || sLis.Sunrise.Hour() < 5 || sLis.Sunrise.Hour() > 8 {
		t.Fatalf("Lisboa nascer inesperado: %s (fallback=%v)", sLis.Sunrise.Format("15:04"), sLis.PolarFallback)
	}
	sPolar := Calculate(time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC), 78.2232, 15.6267)
	if !sPolar.PolarFallback {
		t.Fatal("Svalbard no solstício de verão deve acionar fallback polar")
	}
}
