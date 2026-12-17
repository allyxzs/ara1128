
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPlan(t *testing.T) {
	s, err := planSupport(demoInput())
	if err != nil { t.Fatal(err) }
	if s.PauseCount != 7 || s.TotalPauseMin != 21 || s.BreathsPerPause != 15 || s.TotalBreaths != 105 || s.EnvScore != 75 {
		t.Fatalf("unexpected %+v", s)
	}
	if s.Pauses[0].Time != "10:00" || s.Pauses[6].Time != "16:00" { t.Fatalf("times %+v", s.Pauses) }
	if _, err := planSupport(SupportInput{StartHour: 17, EndHour: 9, EveryMinutes: 60, BreakMinutes: 3, Pattern: [3]int{4, 2, 6}}); err == nil {
		t.Fatal("expected error")
	}
}
func TestTrilingual(t *testing.T) {
	for _, k := range []string{`"title":`, `"slogan":`, `"disclaimer":`, `"submit":`, `"f1":`, `"h6":`} {
		if strings.Count(pagina, k) != 3 { t.Fatalf("key %s count %d", k, strings.Count(pagina, k)) }
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1128-lang", "chest pain", "dor no peito", "dolor en el pecho"} {
		if !strings.Contains(pagina, s) { t.Fatalf("missing %s", s) }
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "assets/demo.gif") {
			t.Fatalf("readme %s links", f)
		}
	}
}
func TestAPI(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	r, _ := http.Get(srv.URL + "/api/health")
	var h map[string]any
	json.NewDecoder(r.Body).Decode(&h)
	if h["agente"] != "ara1128" || h["porta"] != float64(11280) { t.Fatalf("health %v", h) }
	r, _ = http.Post(srv.URL+"/api/support", "application/json",
		strings.NewReader(`{"startHour":9,"endHour":12,"everyMinutes":60,"breakMinutes":2,"pattern":[4,0,4],"environment":{"window":true}}`))
	var s Support
	json.NewDecoder(r.Body).Decode(&s)
	if s.PauseCount != 2 || s.BreathsPerPause != 15 { t.Fatalf("support %+v", s) }
	if !strings.Contains(grafico(), "breaths per pause") { t.Fatal("chart") }
}
