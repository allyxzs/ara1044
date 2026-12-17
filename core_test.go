package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPowerZeroBelowCutInAndAtCutOut(t *testing.T) {
	s := DemoScenario()
	if PowerKWAt(s, 2.9) != 0 || PowerKWAt(s, 25) != 0 {
		t.Fatal("expected zero outside operating range")
	}
}
func TestPowerCappedAtRated(t *testing.T) {
	s := DemoScenario()
	if got := PowerKWAt(s, 20); got != s.RatedKW {
		t.Fatalf("expected cap %v got %v", s.RatedKW, got)
	}
}
func TestThreeBladesBeatTwo(t *testing.T) {
	s := DemoScenario()
	three := PowerKWAt(s, 8)
	s.Blades = 2
	if PowerKWAt(s, 8) >= three {
		t.Fatal("2 blades should produce less in this model")
	}
}
func TestDemoEnergyAndCapacity(t *testing.T) {
	r, err := Simulate(DemoScenario())
	if err != nil {
		t.Fatal(err)
	}
	if diff := r.EnergyKWh - r.PowerKW*24; diff < -1 || diff > 1 || r.CapacityFactor <= 0 || r.CapacityFactor > 1 {
		t.Fatalf("bad demo result %+v", r)
	}
	if len(r.Curve) != 26 {
		t.Fatal("curve must have 26 points")
	}
}
func TestValidation(t *testing.T) {
	s := DemoScenario()
	s.Blades = 9
	if _, err := Simulate(s); err == nil {
		t.Fatal("expected validation error")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "polyline") {
		t.Fatal("grafico not deterministic")
	}
}
func TestI18nSameKeysAndPage(t *testing.T) {
	en := I18N["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(I18N[lang]) != len(en) {
			t.Fatalf("%s key count differs", lang)
		}
		for k := range en {
			if I18N[lang][k] == "" {
				t.Fatalf("%s missing %s", lang, k)
			}
		}
	}
	page := PageHTML()
	for _, want := range []string{"localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "Laboratório", "Laboratorio"} {
		if !strings.Contains(page, want) {
			t.Fatalf("page missing %s", want)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(en), f) {
			t.Fatalf("README.md must link %s", f)
		}
	}
}
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":10440`) {
		t.Fatalf("bad health %d %s", rec.Code, rec.Body.String())
	}
}
