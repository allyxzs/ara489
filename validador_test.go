package main

import (
	"os"
	"strings"
	"testing"
)

func confere(t *testing.T, tipo, valor string, valido bool) Resultado {
	t.Helper()
	r, ok := Validar(tipo, valor)
	if !ok {
		t.Fatalf("tipo %q não reconhecido", tipo)
	}
	if r.Valido != valido {
		t.Errorf("%s %q: válido=%v, esperado %v (motivo: %s)", tipo, valor, r.Valido, valido, r.Motivo)
	}
	if r.Carimbo != map[bool]string{true: "VÁLIDO", false: "INVÁLIDO"}[valido] {
		t.Errorf("%s %q: carimbo %q incoerente", tipo, valor, r.Carimbo)
	}
	return r
}

func TestCPF(t *testing.T) {
	r := confere(t, "cpf", "529.982.247-25", true)
	if r.Formatado != "529.982.247-25" || r.Normalizado != "52998224725" {
		t.Errorf("formatação inesperada: %+v", r)
	}
	confere(t, "cpf", "11144477735", true)
	confere(t, "cpf", "529.982.247-24", false) // 2º dígito errado
	confere(t, "cpf", "529.982.247-15", false) // 1º dígito errado
	confere(t, "cpf", "111.111.111-11", false) // repetido
	confere(t, "cpf", "123", false)
}

func TestCNPJNumerico(t *testing.T) {
	confere(t, "cnpj", "11.222.333/0001-81", true)
	confere(t, "cnpj", "04252011000110", true)
	confere(t, "cnpj", "11.222.333/0001-82", false)
	confere(t, "cnpj", "00.000.000/0000-00", false)
}

func TestCNPJAlfanumerico(t *testing.T) {
	// Vetor conferido à mão: base 12ABC34501DE, letras valem ASCII−48
	// (A=17, B=18, C=19, D=20, E=21) → dígitos verificadores 3 e 5.
	r := confere(t, "cnpj", "12.ABC.345/01DE-35", true)
	if r.Formatado != "12.ABC.345/01DE-35" {
		t.Errorf("formatado: %q", r.Formatado)
	}
	if !strings.Contains(strings.Join(r.Detalhes, " "), "alfanumérico") {
		t.Errorf("detalhes deveriam explicar a conversão das letras: %v", r.Detalhes)
	}
	confere(t, "cnpj", "12abc34501de35", true) // minúsculas normalizam
	confere(t, "cnpj", "12.ABC.345/01DE-36", false)
	confere(t, "cnpj", "AB123CD4000188", true)
	confere(t, "cnpj", "12.ABC.345/01DE-3A", false) // DV tem de ser numérico
}

func TestCEP(t *testing.T) {
	r := confere(t, "cep", "01310-100", true)
	if r.Formatado != "01310-100" || !strings.Contains(r.Motivo, "São Paulo") {
		t.Errorf("cep inesperado: %+v", r)
	}
	confere(t, "cep", "20040020", true)
	confere(t, "cep", "0131", false)
	confere(t, "cep", "00000-000", false)
}

func TestPlaca(t *testing.T) {
	confere(t, "placa", "BRA2E19", true) // Mercosul
	confere(t, "placa", "bra2e19", true)
	r := confere(t, "placa", "ABC1234", true) // antiga sem hífen
	if r.Formatado != "ABC-1234" {
		t.Errorf("formatado: %q", r.Formatado)
	}
	confere(t, "placa", "ABC-1234", true)
	confere(t, "placa", "AB12345", false)
	confere(t, "placa", "ABC12D3", false)
	confere(t, "placa", "ABC1D234", false)
}

func TestTelefone(t *testing.T) {
	r := confere(t, "telefone", "(11) 98765-4321", true)
	if r.Formatado != "(11) 98765-4321" {
		t.Errorf("formatado: %q", r.Formatado)
	}
	confere(t, "telefone", "+55 21 3456-7890", true) // fixo com +55
	confere(t, "telefone", "8532221100", true)
	confere(t, "telefone", "(20) 98765-4321", false) // DDD inexistente
	confere(t, "telefone", "(11) 88765-4321", false) // celular sem 9
	confere(t, "telefone", "(11) 9876-5432", false)  // fixo começando com 9
	confere(t, "telefone", "98765-4321", false)      // sem DDD
}

func TestTitulo(t *testing.T) {
	r := confere(t, "titulo", "1234 5678 0191", true) // UF 01 = SP
	if !strings.Contains(r.Motivo, "SP") {
		t.Errorf("motivo: %q", r.Motivo)
	}
	confere(t, "titulo", "004356870906", true) // UF 09 = SC
	confere(t, "titulo", "1234 5678 0192", false)
	confere(t, "titulo", "1234 5678 2991", false) // UF 29 não existe
	confere(t, "titulo", "12345678", false)
}

func TestPIS(t *testing.T) {
	r := confere(t, "pis", "120.44567.89-1", true)
	if r.Formatado != "120.44567.89-1" {
		t.Errorf("formatado: %q", r.Formatado)
	}
	confere(t, "pis", "17033259504", true)
	confere(t, "pis", "120.44567.89-2", false)
	confere(t, "pis", "11111111111", false)
}

func TestPix(t *testing.T) {
	confere(t, "pix", "contato@exemplo.com.br", true)
	confere(t, "pix", "sem-arroba.exemplo.com", false)
	confere(t, "pix", "+5511987654321", true)
	confere(t, "pix", "+5520987654321", false)                      // DDD 20
	confere(t, "pix", "123e4567-e89b-12d3-a456-426614174000", true) // EVP
	confere(t, "pix", "52998224725", true)                          // CPF
	confere(t, "pix", "52998224724", false)
	confere(t, "pix", "11222333000181", true) // CNPJ
	confere(t, "pix", "12ABC34501DE35", true) // CNPJ alfanumérico
	confere(t, "pix", "chave-qualquer", false)
}

func TestAuto(t *testing.T) {
	if r := confere(t, "auto", "12.ABC.345/01DE-35", true); r.Tipo != "cnpj" {
		t.Errorf("auto cnpj alfa: tipo %q", r.Tipo)
	}
	if r := confere(t, "auto", "BRA2E19", true); r.Tipo != "placa" {
		t.Errorf("auto placa: tipo %q", r.Tipo)
	}
	if r := confere(t, "auto", "01310-100", true); r.Tipo != "cep" {
		t.Errorf("auto cep: tipo %q", r.Tipo)
	}
	if r := confere(t, "auto", "a@exemplo.com", true); r.Tipo != "pix" {
		t.Errorf("auto pix: tipo %q", r.Tipo)
	}
	confere(t, "auto", "???", false)
	if _, ok := Validar("rg", "123"); ok {
		t.Error("tipo rg deveria ser desconhecido")
	}
}

func TestDemoDeterministica(t *testing.T) {
	// Âncora da demo: 17 documentos fictícios, 12 válidos, 5 inválidos.
	validos := 0
	for _, e := range Exemplos {
		r, _ := Validar(e.Tipo, e.Valor)
		if r.Valido {
			validos++
		}
	}
	if len(Exemplos) != 17 || validos != 12 {
		t.Errorf("demo: %d documentos, %d válidos; esperado 17/12", len(Exemplos), validos)
	}
}

func TestGraficoConfereComArquivo(t *testing.T) {
	esperado, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatalf("ler assets/grafico.svg: %v", err)
	}
	if GraficoSVG() != string(esperado) {
		t.Error("assets/grafico.svg difere do gerado pelo código; rode: go run . grafico")
	}
	if GraficoSVG() != GraficoSVG() {
		t.Error("gráfico não é determinístico")
	}
}
