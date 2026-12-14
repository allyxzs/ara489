package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Resultado é o despacho do guichê: o carimbo (Válido), o documento
// formatado e a explicação passo a passo de como se chegou lá.
type Resultado struct {
	Tipo        string   `json:"tipo"`
	Rotulo      string   `json:"rotulo"`
	Entrada     string   `json:"entrada"`
	Normalizado string   `json:"normalizado"`
	Formatado   string   `json:"formatado"`
	Valido      bool     `json:"valido"`
	Carimbo     string   `json:"carimbo"`
	Motivo      string   `json:"motivo"`
	Detalhes    []string `json:"detalhes"`
}

var rotulos = map[string]string{
	"cpf": "CPF", "cnpj": "CNPJ", "cep": "CEP", "placa": "Placa de veículo",
	"pix": "Chave Pix", "telefone": "Telefone BR", "titulo": "Título de eleitor",
	"pis": "PIS/PASEP",
}

// Tipos aceitos, na ordem em que aparecem no formulário.
var Tipos = []string{"auto", "cpf", "cnpj", "cep", "placa", "pix", "telefone", "titulo", "pis"}

func novo(tipo, entrada string) Resultado {
	return Resultado{Tipo: tipo, Rotulo: rotulos[tipo], Entrada: entrada, Detalhes: []string{}}
}

func (r *Resultado) carimbar(ok bool, motivo string) Resultado {
	r.Valido = ok
	r.Motivo = motivo
	if ok {
		r.Carimbo = "VÁLIDO"
	} else {
		r.Carimbo = "INVÁLIDO"
	}
	return *r
}

func soDigitos(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

func todosIguais(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return len(s) > 0
}

// dvMod11 calcula um dígito verificador módulo 11: resto < 2 vira 0.
func dvMod11(valores, pesos []int) (dv, soma, resto int) {
	for i := range valores {
		soma += valores[i] * pesos[i]
	}
	resto = soma % 11
	if resto < 2 {
		return 0, soma, resto
	}
	return 11 - resto, soma, resto
}

func digitosDe(s string) []int {
	v := make([]int, len(s))
	for i, c := range s {
		v[i] = int(c - '0')
	}
	return v
}

func pesosDe(inicio, fim int) []int {
	var p []int
	for w := inicio; w >= fim; w-- {
		p = append(p, w)
	}
	return p
}

// ---------- CPF ----------

func ValidarCPF(entrada string) Resultado {
	r := novo("cpf", entrada)
	d := soDigitos(entrada)
	r.Normalizado = d
	if len(d) != 11 {
		return r.carimbar(false, fmt.Sprintf("CPF tem 11 dígitos; vieram %d.", len(d)))
	}
	r.Formatado = d[0:3] + "." + d[3:6] + "." + d[6:9] + "-" + d[9:11]
	if todosIguais(d) {
		return r.carimbar(false, "Sequência de dígitos repetidos não é CPF, mesmo passando na conta.")
	}
	dv1, soma1, resto1 := dvMod11(digitosDe(d[:9]), pesosDe(10, 2))
	dv2, soma2, resto2 := dvMod11(digitosDe(d[:10]), pesosDe(11, 2))
	r.Detalhes = append(r.Detalhes,
		fmt.Sprintf("1º dígito: soma ponderada (pesos 10→2) = %d; %d mod 11 = %d → dígito esperado %d, informado %c.", soma1, soma1, resto1, dv1, d[9]),
		fmt.Sprintf("2º dígito: soma ponderada (pesos 11→2) = %d; %d mod 11 = %d → dígito esperado %d, informado %c.", soma2, soma2, resto2, dv2, d[10]),
		"Regra: resto menor que 2 vira dígito 0; senão o dígito é 11 − resto.")
	if int(d[9]-'0') != dv1 {
		return r.carimbar(false, fmt.Sprintf("Primeiro dígito verificador errado: esperado %d.", dv1))
	}
	if int(d[10]-'0') != dv2 {
		return r.carimbar(false, fmt.Sprintf("Segundo dígito verificador errado: esperado %d.", dv2))
	}
	return r.carimbar(true, "Os dois dígitos verificadores conferem.")
}

// ---------- CNPJ (numérico e alfanumérico) ----------

var reCNPJ = regexp.MustCompile(`^[0-9A-Z]{12}[0-9]{2}$`)

// valorCNPJ: no CNPJ alfanumérico cada caractere vale seu código ASCII − 48
// ('0'→0 … '9'→9, 'A'→17 … 'Z'→42), conforme a regra da Receita Federal.
func valorCNPJ(c byte) int { return int(c) - 48 }

func ValidarCNPJ(entrada string) Resultado {
	r := novo("cnpj", entrada)
	limpo := strings.ToUpper(strings.NewReplacer(".", "", "/", "", "-", "", " ", "").Replace(strings.TrimSpace(entrada)))
	r.Normalizado = limpo
	if len(limpo) != 14 {
		return r.carimbar(false, fmt.Sprintf("CNPJ tem 14 caracteres; vieram %d.", len(limpo)))
	}
	if !reCNPJ.MatchString(limpo) {
		return r.carimbar(false, "Formato esperado: 12 caracteres (letras maiúsculas ou dígitos) + 2 dígitos verificadores numéricos.")
	}
	r.Formatado = limpo[0:2] + "." + limpo[2:5] + "." + limpo[5:8] + "/" + limpo[8:12] + "-" + limpo[12:14]
	alfanumerico := false
	for i := 0; i < 12; i++ {
		if limpo[i] >= 'A' && limpo[i] <= 'Z' {
			alfanumerico = true
		}
	}
	if todosIguais(limpo) {
		return r.carimbar(false, "Sequência repetida não é CNPJ.")
	}
	valores := make([]int, 13)
	for i := 0; i < 13; i++ {
		valores[i] = valorCNPJ(limpo[i])
	}
	pesos1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	pesos2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	dv1, soma1, resto1 := dvMod11(valores[:12], pesos1)
	dv2, soma2, resto2 := dvMod11(valores[:13], pesos2)
	if alfanumerico {
		r.Detalhes = append(r.Detalhes, "CNPJ alfanumérico: cada letra vale ASCII − 48 (A=17, B=18, …, Z=42); os 2 dígitos verificadores continuam numéricos.")
	} else {
		r.Detalhes = append(r.Detalhes, "CNPJ numérico clássico.")
	}
	r.Detalhes = append(r.Detalhes,
		fmt.Sprintf("1º dígito: soma ponderada (pesos 5,4,3,2,9…2) = %d; resto %d → esperado %d, informado %c.", soma1, resto1, dv1, limpo[12]),
		fmt.Sprintf("2º dígito: soma ponderada (pesos 6,5,4,3,2,9…2) = %d; resto %d → esperado %d, informado %c.", soma2, resto2, dv2, limpo[13]))
	if int(limpo[12]-'0') != dv1 {
		return r.carimbar(false, fmt.Sprintf("Primeiro dígito verificador errado: esperado %d.", dv1))
	}
	if int(limpo[13]-'0') != dv2 {
		return r.carimbar(false, fmt.Sprintf("Segundo dígito verificador errado: esperado %d.", dv2))
	}
	if alfanumerico {
		return r.carimbar(true, "CNPJ alfanumérico com os dois dígitos verificadores conferindo.")
	}
	return r.carimbar(true, "Os dois dígitos verificadores conferem.")
}

// ---------- CEP ----------

var regioesCEP = []string{
	"Grande São Paulo", "interior de SP", "RJ e ES", "MG",
	"BA e SE", "PE, AL, PB e RN", "CE, PI, MA, PA, AP, AM, RR e AC",
	"DF, GO, TO, MT, RO e MS", "PR e SC", "RS",
}

func ValidarCEP(entrada string) Resultado {
	r := novo("cep", entrada)
	d := soDigitos(entrada)
	r.Normalizado = d
	if len(d) != 8 {
		return r.carimbar(false, fmt.Sprintf("CEP tem 8 dígitos; vieram %d.", len(d)))
	}
	r.Formatado = d[0:5] + "-" + d[5:8]
	regiao := regioesCEP[d[0]-'0']
	r.Detalhes = append(r.Detalhes,
		fmt.Sprintf("Faixa postal %c: %s.", d[0], regiao),
		"CEP não tem dígito verificador: isto confere formato e faixa, não prova que o endereço existe.")
	if d == "00000000" {
		return r.carimbar(false, "CEP zerado não corresponde a faixa postal alguma.")
	}
	return r.carimbar(true, "Formato e faixa postal coerentes ("+regiao+").")
}

// ---------- Placa ----------

var (
	rePlacaAntiga   = regexp.MustCompile(`^[A-Z]{3}-?[0-9]{4}$`)
	rePlacaMercosul = regexp.MustCompile(`^[A-Z]{3}[0-9][A-Z][0-9]{2}$`)
)

func ValidarPlaca(entrada string) Resultado {
	r := novo("placa", entrada)
	limpo := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(entrada), " ", ""))
	r.Normalizado = strings.ReplaceAll(limpo, "-", "")
	switch {
	case rePlacaMercosul.MatchString(limpo):
		r.Formatado = limpo
		r.Detalhes = append(r.Detalhes, "Padrão Mercosul: 3 letras, dígito, letra, 2 dígitos (LLLNLNN), sem hífen.")
		return r.carimbar(true, "Placa no padrão Mercosul.")
	case rePlacaAntiga.MatchString(limpo):
		semHifen := strings.ReplaceAll(limpo, "-", "")
		r.Formatado = semHifen[0:3] + "-" + semHifen[3:7]
		r.Detalhes = append(r.Detalhes, "Padrão antigo (pré-Mercosul): 3 letras + 4 dígitos, com hífen na exibição.")
		return r.carimbar(true, "Placa no padrão antigo.")
	default:
		r.Detalhes = append(r.Detalhes,
			"Padrões aceitos: antiga ABC-1234 ou Mercosul ABC1D23.",
			"Placa não tem dígito verificador: isto confere o padrão, não o registro no Detran.")
		return r.carimbar(false, "Não casa com o padrão antigo (ABC-1234) nem com o Mercosul (ABC1D23).")
	}
}

// ---------- Telefone BR ----------

// DDDs em uso no Brasil (67 códigos).
var ddds = map[string]bool{}
var listaDDD = []string{
	"11", "12", "13", "14", "15", "16", "17", "18", "19",
	"21", "22", "24", "27", "28",
	"31", "32", "33", "34", "35", "37", "38",
	"41", "42", "43", "44", "45", "46", "47", "48", "49",
	"51", "53", "54", "55",
	"61", "62", "63", "64", "65", "66", "67", "68", "69",
	"71", "73", "74", "75", "77", "79",
	"81", "82", "83", "84", "85", "86", "87", "88", "89",
	"91", "92", "93", "94", "95", "96", "97", "98", "99",
}

func init() {
	for _, d := range listaDDD {
		ddds[d] = true
	}
}

func ValidarTelefone(entrada string) Resultado {
	r := novo("telefone", entrada)
	d := soDigitos(entrada)
	if strings.HasPrefix(strings.TrimSpace(entrada), "+") || (len(d) > 11 && strings.HasPrefix(d, "55")) {
		if !strings.HasPrefix(d, "55") {
			return r.carimbar(false, "Código de país diferente de +55 não é telefone brasileiro.")
		}
		d = d[2:]
		r.Detalhes = append(r.Detalhes, "Código de país +55 removido para a conferência.")
	}
	r.Normalizado = d
	if len(d) != 10 && len(d) != 11 {
		return r.carimbar(false, fmt.Sprintf("Telefone BR tem DDD (2) + 8 ou 9 dígitos; vieram %d dígitos.", len(d)))
	}
	ddd, numero := d[0:2], d[2:]
	if !ddds[ddd] {
		return r.carimbar(false, fmt.Sprintf("DDD %s não existe na lista de códigos em uso no Brasil.", ddd))
	}
	r.Detalhes = append(r.Detalhes, fmt.Sprintf("DDD %s existe.", ddd))
	if len(numero) == 9 {
		if numero[0] != '9' {
			return r.carimbar(false, "Celular de 9 dígitos começa com 9.")
		}
		r.Formatado = fmt.Sprintf("(%s) %s-%s", ddd, numero[0:5], numero[5:9])
		r.Detalhes = append(r.Detalhes, "9 dígitos começando com 9: celular.")
		return r.carimbar(true, "Celular brasileiro bem formado.")
	}
	if numero[0] < '2' || numero[0] > '5' {
		return r.carimbar(false, "Fixo de 8 dígitos começa com 2, 3, 4 ou 5; 9 dígitos é celular.")
	}
	r.Formatado = fmt.Sprintf("(%s) %s-%s", ddd, numero[0:4], numero[4:8])
	r.Detalhes = append(r.Detalhes, "8 dígitos começando entre 2 e 5: telefone fixo.")
	return r.carimbar(true, "Telefone fixo brasileiro bem formado.")
}

// ---------- Título de eleitor ----------

var ufsTitulo = map[string]string{
	"01": "SP", "02": "MG", "03": "RJ", "04": "RS", "05": "BA", "06": "PR",
	"07": "CE", "08": "PE", "09": "SC", "10": "GO", "11": "MA", "12": "PB",
	"13": "PA", "14": "ES", "15": "PI", "16": "RN", "17": "AL", "18": "MT",
	"19": "MS", "20": "DF", "21": "SE", "22": "AM", "23": "RO", "24": "AC",
	"25": "AP", "26": "RR", "27": "TO", "28": "exterior (ZZ)",
}

// dvTitulo: resto 10 vira 0; resto 0 vira 1 só para SP (01) e MG (02).
func dvTitulo(soma int, uf string) (dv, resto int) {
	resto = soma % 11
	switch {
	case resto == 10:
		return 0, resto
	case resto == 0 && (uf == "01" || uf == "02"):
		return 1, resto
	default:
		return resto, resto
	}
}

func ValidarTitulo(entrada string) Resultado {
	r := novo("titulo", entrada)
	d := soDigitos(entrada)
	r.Normalizado = d
	if len(d) != 12 {
		return r.carimbar(false, fmt.Sprintf("Título de eleitor tem 12 dígitos; vieram %d.", len(d)))
	}
	r.Formatado = d[0:4] + " " + d[4:8] + " " + d[8:12]
	uf := d[8:10]
	nomeUF, ok := ufsTitulo[uf]
	if !ok {
		return r.carimbar(false, fmt.Sprintf("Código de UF %s não existe (válidos: 01 a 28).", uf))
	}
	soma1 := 0
	for i := 0; i < 8; i++ {
		soma1 += int(d[i]-'0') * (i + 2)
	}
	dv1, resto1 := dvTitulo(soma1, uf)
	soma2 := int(uf[0]-'0')*7 + int(uf[1]-'0')*8 + dv1*9
	dv2, resto2 := dvTitulo(soma2, uf)
	r.Detalhes = append(r.Detalhes,
		fmt.Sprintf("UF de emissão: código %s = %s.", uf, nomeUF),
		fmt.Sprintf("1º dígito: soma (pesos 2→9) = %d; resto %d → esperado %d, informado %c.", soma1, resto1, dv1, d[10]),
		fmt.Sprintf("2º dígito: soma sobre UF + 1º dígito (pesos 7,8,9) = %d; resto %d → esperado %d, informado %c.", soma2, resto2, dv2, d[11]),
		"Exceções: resto 10 vira 0; resto 0 vira 1 apenas para SP e MG.")
	if int(d[10]-'0') != dv1 {
		return r.carimbar(false, fmt.Sprintf("Primeiro dígito verificador errado: esperado %d.", dv1))
	}
	if int(d[11]-'0') != dv2 {
		return r.carimbar(false, fmt.Sprintf("Segundo dígito verificador errado: esperado %d.", dv2))
	}
	return r.carimbar(true, "Dígitos verificadores conferem (UF "+nomeUF+").")
}

// ---------- PIS/PASEP ----------

func ValidarPIS(entrada string) Resultado {
	r := novo("pis", entrada)
	d := soDigitos(entrada)
	r.Normalizado = d
	if len(d) != 11 {
		return r.carimbar(false, fmt.Sprintf("PIS/PASEP tem 11 dígitos; vieram %d.", len(d)))
	}
	r.Formatado = d[0:3] + "." + d[3:8] + "." + d[8:10] + "-" + d[10:11]
	if todosIguais(d) {
		return r.carimbar(false, "Sequência de dígitos repetidos não é PIS/PASEP.")
	}
	pesos := []int{3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	soma := 0
	for i := 0; i < 10; i++ {
		soma += int(d[i]-'0') * pesos[i]
	}
	resto := soma % 11
	dv := 11 - resto
	if dv >= 10 {
		dv = 0
	}
	r.Detalhes = append(r.Detalhes,
		fmt.Sprintf("Soma ponderada (pesos 3,2,9,8,7,6,5,4,3,2) = %d; %d mod 11 = %d → 11 − %d = %d (≥10 vira 0) → dígito esperado %d, informado %c.",
			soma, soma, resto, resto, 11-resto, dv, d[10]))
	if int(d[10]-'0') != dv {
		return r.carimbar(false, fmt.Sprintf("Dígito verificador errado: esperado %d.", dv))
	}
	return r.carimbar(true, "Dígito verificador confere.")
}

// ---------- Chave Pix ----------

var (
	reEmail = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
	reEVP   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func ValidarPix(entrada string) Resultado {
	r := novo("pix", entrada)
	v := strings.TrimSpace(entrada)
	r.Normalizado = v
	switch {
	case strings.Contains(v, "@"):
		if len(v) > 77 {
			return r.carimbar(false, "Chave Pix de e-mail tem no máximo 77 caracteres.")
		}
		if !reEmail.MatchString(v) {
			return r.carimbar(false, "E-mail mal formado para chave Pix.")
		}
		r.Formatado = strings.ToLower(v)
		r.Detalhes = append(r.Detalhes, "Tipo de chave: e-mail. Formato conferido localmente; a existência da chave só o banco confirma.")
		return r.carimbar(true, "Chave Pix do tipo e-mail, bem formada.")
	case reEVP.MatchString(v):
		r.Formatado = strings.ToLower(v)
		r.Detalhes = append(r.Detalhes, "Tipo de chave: aleatória (EVP), UUID de 36 caracteres com hífens.")
		return r.carimbar(true, "Chave Pix aleatória (EVP) bem formada.")
	case strings.HasPrefix(v, "+"):
		tel := ValidarTelefone(v)
		r.Formatado = "+55" + tel.Normalizado
		r.Normalizado = r.Formatado
		r.Detalhes = append(r.Detalhes, "Tipo de chave: telefone, no formato internacional +55DDDnumero.")
		r.Detalhes = append(r.Detalhes, tel.Detalhes...)
		if !tel.Valido {
			return r.carimbar(false, "Telefone da chave Pix inválido: "+tel.Motivo)
		}
		return r.carimbar(true, "Chave Pix do tipo telefone, bem formada.")
	default:
		d := soDigitos(v)
		limpo := strings.ToUpper(strings.NewReplacer(".", "", "/", "", "-", "", " ", "").Replace(v))
		if len(d) == 11 && len(limpo) == 11 {
			cpf := ValidarCPF(v)
			r.Formatado, r.Normalizado = cpf.Formatado, cpf.Normalizado
			r.Detalhes = append(r.Detalhes, "Tipo de chave: CPF (só dígitos, sem pontuação, no cadastro do banco).")
			r.Detalhes = append(r.Detalhes, cpf.Detalhes...)
			if !cpf.Valido {
				return r.carimbar(false, "CPF da chave Pix inválido: "+cpf.Motivo)
			}
			return r.carimbar(true, "Chave Pix do tipo CPF, dígitos conferindo.")
		}
		if len(limpo) == 14 {
			cnpj := ValidarCNPJ(v)
			r.Formatado, r.Normalizado = cnpj.Formatado, cnpj.Normalizado
			r.Detalhes = append(r.Detalhes, "Tipo de chave: CNPJ (numérico ou alfanumérico).")
			r.Detalhes = append(r.Detalhes, cnpj.Detalhes...)
			if !cnpj.Valido {
				return r.carimbar(false, "CNPJ da chave Pix inválido: "+cnpj.Motivo)
			}
			return r.carimbar(true, "Chave Pix do tipo CNPJ, dígitos conferindo.")
		}
		r.Detalhes = append(r.Detalhes, "Tipos de chave Pix: CPF, CNPJ, e-mail, telefone (+55…) e aleatória (EVP/UUID).")
		return r.carimbar(false, "Não reconheci o tipo da chave: não é CPF, CNPJ, e-mail, telefone +55 nem EVP.")
	}
}

// ---------- Despacho / detecção automática ----------

// Validar roda o validador do tipo pedido; "auto" tenta reconhecer pelo formato.
func Validar(tipo, valor string) (Resultado, bool) {
	valor = strings.TrimSpace(valor)
	switch strings.ToLower(strings.TrimSpace(tipo)) {
	case "cpf":
		return ValidarCPF(valor), true
	case "cnpj":
		return ValidarCNPJ(valor), true
	case "cep":
		return ValidarCEP(valor), true
	case "placa":
		return ValidarPlaca(valor), true
	case "pix":
		return ValidarPix(valor), true
	case "telefone", "fone", "celular":
		return ValidarTelefone(valor), true
	case "titulo", "título", "eleitor":
		return ValidarTitulo(valor), true
	case "pis", "pasep":
		return ValidarPIS(valor), true
	case "auto", "":
		return detectar(valor), true
	default:
		return Resultado{}, false
	}
}

func detectar(v string) Resultado {
	d := soDigitos(v)
	limpo := strings.ToUpper(strings.NewReplacer(".", "", "/", "", "-", "", " ", "").Replace(v))
	switch {
	case strings.Contains(v, "@"), reEVP.MatchString(v), strings.HasPrefix(v, "+"):
		return ValidarPix(v)
	case rePlacaMercosul.MatchString(limpo), rePlacaAntiga.MatchString(strings.ToUpper(v)):
		return ValidarPlaca(v)
	case len(limpo) == 14 && reCNPJ.MatchString(limpo):
		return ValidarCNPJ(v)
	case len(d) == 8:
		return ValidarCEP(v)
	case len(d) == 12:
		return ValidarTitulo(v)
	case len(d) == 11:
		// 11 dígitos pode ser CPF, PIS ou celular com DDD: o CPF manda,
		// mas o despacho avisa as outras leituras possíveis.
		cpf := ValidarCPF(v)
		pis := ValidarPIS(v)
		tel := ValidarTelefone(v)
		cpf.Detalhes = append(cpf.Detalhes, fmt.Sprintf(
			"Detecção automática: 11 dígitos também pode ser PIS/PASEP (%s) ou celular com DDD (%s). Para cravar, escolha o tipo no formulário.",
			simNao(pis.Valido), simNao(tel.Valido)))
		return cpf
	case len(d) == 10:
		return ValidarTelefone(v)
	default:
		r := novo("cpf", v)
		r.Tipo, r.Rotulo = "auto", "Não reconhecido"
		r.Detalhes = append(r.Detalhes, "Formatos reconhecidos: CPF, CNPJ (inclusive alfanumérico), CEP, placa, chave Pix, telefone, título de eleitor e PIS/PASEP.")
		return r.carimbar(false, "Não reconheci o documento pelo formato; escolha o tipo no formulário.")
	}
}

func simNao(ok bool) string {
	if ok {
		return "válido nessa leitura"
	}
	return "inválido nessa leitura"
}

// Exemplos da demo: somente documentos fictícios/conhecidos de teste.
type Exemplo struct{ Tipo, Valor string }

var Exemplos = []Exemplo{
	{"cpf", "529.982.247-25"},
	{"cpf", "529.982.247-24"},
	{"cnpj", "11.222.333/0001-81"},
	{"cnpj", "12.ABC.345/01DE-35"},
	{"cnpj", "12.ABC.345/01DE-36"},
	{"cep", "01310-100"},
	{"placa", "BRA2E19"},
	{"placa", "ABC-1234"},
	{"placa", "AB12345"},
	{"pix", "contato@exemplo.com.br"},
	{"pix", "+5511987654321"},
	{"pix", "123e4567-e89b-12d3-a456-426614174000"},
	{"telefone", "(11) 98765-4321"},
	{"telefone", "(20) 98765-4321"},
	{"titulo", "1234 5678 0191"},
	{"pis", "120.44567.89-1"},
	{"pis", "120.44567.89-2"},
}
