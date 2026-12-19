package solar

import (
	"testing"
	"time"

	"github.com/kirimure/matiz/internal/config"
)

func TestAllCitiesAcrossSeasons(t *testing.T) {
	dates := []time.Time{
		time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC),  // Equinócio de março
		time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC),  // Solstício de junho
		time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC),  // Equinócio de setembro
		time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC), // Solstício de dezembro
		time.Date(2024, 2, 29, 15, 30, 0, 0, time.UTC), // Ano bissexto
	}

	validVariants := map[string]bool{
		"alvorada":   true,
		"dia":        true,
		"entardecer": true,
		"noite":      true,
	}

	for _, city := range config.Cities {
		for _, d := range dates {
			st := Calculate(d, city.Latitude, city.Longitude)
			if st.PolarFallback {
				t.Fatalf("curated city %s should not be polar on %s", city.Name, d)
			}
			if !st.AlvoradaStart.Before(st.Sunrise) || !st.Sunrise.Before(st.DiaStart) ||
				!st.DiaStart.Before(st.EntardecerStart) || !st.EntardecerStart.Before(st.Sunset) ||
				!st.Sunset.Before(st.NoiteStart) {
				t.Fatalf("solar order broken for %s on %s: %+v", city.Name, d, st)
			}

			for hour := 0; hour < 24; hour += 3 {
				now := time.Date(d.Year(), d.Month(), d.Day(), hour, 15, 0, 0, time.UTC)
				p := CurrentPeriod(now, city.Latitude, city.Longitude)
				if !validVariants[p.Variant] {
					t.Fatalf("invalid variant %q for %s at %v", p.Variant, city.Name, now)
				}
				if p.PeriodID == "" {
					t.Fatalf("empty PeriodID for %s at %v: %+v", city.Name, now, p)
				}
			}
		}
	}
}

func TestPolarExtremesAllSeasons(t *testing.T) {
	polarLocations := []struct {
		name string
		lat  float64
		lon  float64
	}{
		{"Svalbard", 78.2232, 15.6267},
		{"McMurdo", -77.8419, 166.6863},
	}

	dates := []time.Time{
		time.Date(2026, 6, 21, 14, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 21, 2, 0, 0, 0, time.UTC),
	}

	for _, loc := range polarLocations {
		for _, d := range dates {
			p := CurrentPeriod(d, loc.lat, loc.lon)
			if p.Variant == "" || p.PeriodID == "" {
				t.Fatalf("invalid polar fallback for %s on %v: %+v", loc.name, d, p)
			}
		}
	}
}
