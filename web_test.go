package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["agente"] != "ara703" || h["porta"] != float64(7030) {
		t.Fatalf("health inesperado: %v", h)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var r Relatorio
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if r.Nota != 43 || len(r.Achados) != 7 {
		t.Fatalf("demo via API: %+v", r)
	}
	resp, _ = http.Get(srv.URL + "/")
	if resp.StatusCode != 200 {
		t.Fatalf("página: %d", resp.StatusCode)
	}
}

func TestRevisarViaAPI(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/revisar", "application/json",
		strings.NewReader(`{"diff":"+++ b/a.js\n@@ -1 +1 @@\n+eval(x);\n"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("revisar: %v %v", resp, err)
	}
	var r Relatorio
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if len(r.Achados) == 0 || r.Achados[0].Regra != "eval" {
		t.Fatalf("esperava eval: %+v", r.Achados)
	}
}
