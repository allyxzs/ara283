package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	var corpo map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["agente"] != "ara283" || corpo["porta"] != float64(2830) || corpo["ok"] != true {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(rec.Body.String(), "Saúde") {
		t.Fatal("página sem o título")
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var a Analise
	if err := json.NewDecoder(rec.Body).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if a.Resumo.Suspeitas != 2 {
		t.Fatalf("demo inesperada: %+v", a.Resumo)
	}
}

func TestPostChecar(t *testing.T) {
	corpo := `{"informacoes":[{"titulo":"Cura total garantida","promessa_milagrosa":true}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/checar", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST falhou: %d %s", rec.Code, rec.Body.String())
	}
	var a Analise
	if err := json.NewDecoder(rec.Body).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if len(a.Informacoes) != 1 || a.Informacoes[0].Nivel != "suspeito" {
		t.Fatalf("checagem inesperada: %+v", a.Informacoes)
	}
}
