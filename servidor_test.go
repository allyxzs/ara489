package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func chamar(t *testing.T, metodo, caminho, corpo string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var req *http.Request
	if corpo != "" {
		req = httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	} else {
		req = httptest.NewRequest(metodo, caminho, nil)
	}
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	var dados map[string]any
	if strings.Contains(rec.Header().Get("Content-Type"), "json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
			t.Fatalf("%s %s: JSON inválido: %v", metodo, caminho, err)
		}
	}
	return rec, dados
}

func TestPaginaGuiche(t *testing.T) {
	rec, _ := chamar(t, "GET", "/", "")
	if rec.Code != 200 {
		t.Fatalf("GET / = %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"Guichê nº 489", "A-489", "carimbo", "Requerimento de conferência"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	for _, externo := range []string{"http://", "https://", "//cdn", "fonts.g"} {
		if strings.Contains(html, externo) {
			t.Errorf("página referencia recurso externo %q (tem de ser offline)", externo)
		}
	}
}

func TestAPISaudeEValidar(t *testing.T) {
	rec, d := chamar(t, "GET", "/api/saude", "")
	if rec.Code != 200 || d["endereco"] != "127.0.0.1:4890" {
		t.Errorf("saúde: %d %v", rec.Code, d)
	}
	rec, d = chamar(t, "POST", "/api/validar", `{"tipo":"cnpj","valor":"12.ABC.345/01DE-35"}`)
	if rec.Code != 200 || d["valido"] != true || d["carimbo"] != "VÁLIDO" {
		t.Errorf("validar cnpj alfa: %d %v", rec.Code, d)
	}
	rec, d = chamar(t, "GET", "/api/validar?tipo=cpf&valor=529.982.247-24", "")
	if rec.Code != 200 || d["valido"] != false {
		t.Errorf("validar cpf inválido via GET: %d %v", rec.Code, d)
	}
}

func TestAPIErros(t *testing.T) {
	casos := []struct {
		metodo, caminho, corpo string
		status                 int
	}{
		{"POST", "/api/validar", `{quebrado`, 400},
		{"POST", "/api/validar", `{"tipo":"cpf","valor":""}`, 400},
		{"POST", "/api/validar", `{"tipo":"rg","valor":"123"}`, 400},
		{"GET", "/nao-existe", "", 404},
		{"DELETE", "/api/validar", "", 405},
		{"POST", "/api/saude", `{}`, 405},
		{"GET", "/api/lote", "", 405},
		{"POST", "/api/lote", `{"tipo":"auto","valores":[]}`, 400},
	}
	for _, c := range casos {
		rec, d := chamar(t, c.metodo, c.caminho, c.corpo)
		if rec.Code != c.status || d["erro"] == nil {
			t.Errorf("%s %s = %d (%v), esperado %d com erro", c.metodo, c.caminho, rec.Code, d, c.status)
		}
	}
}

func TestAPILoteEExemplos(t *testing.T) {
	rec, d := chamar(t, "POST", "/api/lote", `{"tipo":"auto","linhas":"529.982.247-25\nBRA2E19\nlixo"}`)
	if rec.Code != 200 || d["total"] != float64(3) || d["validos"] != float64(2) || d["invalidos"] != float64(1) {
		t.Errorf("lote: %d %v", rec.Code, d)
	}
	rec, d = chamar(t, "GET", "/api/exemplos", "")
	exemplos, _ := d["exemplos"].([]any)
	if rec.Code != 200 || len(exemplos) != len(Exemplos) {
		t.Errorf("exemplos: %d, %d itens", rec.Code, len(exemplos))
	}
}
