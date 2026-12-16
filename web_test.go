package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara840" || corpo["porta"] != float64(8400) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Mesa de Animação") {
		t.Fatalf("página: status %d", rec.Code)
	}
	for _, trecho := range []string{"boneco", "claquete", "fantasma", "REC"} {
		if !strings.Contains(rec.Body.String(), trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	rec = pedir(t, "GET", "/api/demo", "")
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Quadros != 48 || a.Acao != "caminhar" {
		t.Fatalf("demo inesperada: %+v", a)
	}
}

func TestPostPlano(t *testing.T) {
	rec := pedir(t, "POST", "/api/plano",
		`{"acao":"pular","duracao_segundos":3,"fps":12,"onion_skin":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Acao != "pular" || a.Quadros != 36 {
		t.Fatalf("plano inesperado: %+v", a)
	}
	rec = pedir(t, "POST", "/api/plano", `{"acao":"correr"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ação ruim: status %d", rec.Code)
	}
	rec = pedir(t, "GET", "/api/plano", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET no plano: status %d", rec.Code)
	}
	rec = pedir(t, "GET", "/nada", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida: status %d", rec.Code)
	}
}
