package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := NovoServidor()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara559" || health["porta"] != float64(5590) {
		t.Fatalf("health = %v", health)
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var resumo Resumo
	if err := json.Unmarshal(rec.Body.Bytes(), &resumo); err != nil {
		t.Fatal(err)
	}
	if resumo.TotalPets != 5 || resumo.VacinasVencidas != 1 {
		t.Fatalf("demo = %+v", resumo)
	}
}

func TestPaginaEPost(t *testing.T) {
	srv := NovoServidor()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "carteirinha") {
		t.Fatalf("página: código %d", rec.Code)
	}
	corpo := `{"dados":{"pets":[{"nome":"Luna","especie":"gata","dono":"Ana"}],` +
		`"agendamentos":[{"pet":"Luna","servico":"banho","data":"2026-12-20","hora":"10:00","valor":50,"status":"agendado"}],` +
		`"vacinas":[{"pet":"Luna","vacina":"V4","vencimento":"2026-12-01"}]}}`
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo)))
	var resumo Resumo
	if err := json.Unmarshal(rec.Body.Bytes(), &resumo); err != nil {
		t.Fatal(err)
	}
	if resumo.ReceitaPrevista != 50 || resumo.VacinasVencidas != 1 {
		t.Fatalf("POST = %+v", resumo)
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado deveria dar 400, deu %d", rec.Code)
	}
}
