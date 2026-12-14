package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, à mão em SVG, o movimento do guichê na demo:
// por tipo de documento, quantos levaram carimbo VÁLIDO e quantos INVÁLIDO.
// Saída determinística: mesmos exemplos, mesmos bytes.
func GraficoSVG() string {
	ordem := []string{"cpf", "cnpj", "cep", "placa", "pix", "telefone", "titulo", "pis"}
	validos := map[string]int{}
	invalidos := map[string]int{}
	for _, e := range Exemplos {
		r, _ := Validar(e.Tipo, e.Valor)
		if r.Valido {
			validos[e.Tipo]++
		} else {
			invalidos[e.Tipo]++
		}
	}
	maximo := 1
	for _, t := range ordem {
		if n := validos[t] + invalidos[t]; n > maximo {
			maximo = n
		}
	}
	const (
		largura  = 820
		altura   = 460
		margemX  = 150
		areaUtil = 560
		topo     = 96
		linhaH   = 40
		barraH   = 24
	)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#f3ecd9"/>` + "\n")
	// pautas do formulário
	for y := topo - 14; y < altura-40; y += linhaH {
		fmt.Fprintf(&b, `<line x1="40" y1="%d" x2="780" y2="%d" stroke="#c9bfa3" stroke-width="1"/>`+"\n", y, y)
	}
	b.WriteString(`<text x="40" y="48" font-family="Georgia, serif" font-size="26" font-weight="bold" fill="#2e4634">Validador BR — movimento do guichê (demo)</text>` + "\n")
	b.WriteString(`<text x="40" y="74" font-family="Courier New, monospace" font-size="14" fill="#6b5d43">documentos fictícios de teste · carimbo verde = válido · carimbo vermelho = inválido</text>` + "\n")
	for i, t := range ordem {
		y := topo + i*linhaH
		v, inv := validos[t], invalidos[t]
		lv := v * areaUtil / maximo
		li := inv * areaUtil / maximo
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia, serif" font-size="16" fill="#2e4634">%s</text>`+"\n", y+17, rotulos[t])
		if v > 0 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="#2e7d4f"/>`+"\n", margemX, y, lv, barraH)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Courier New, monospace" font-size="14" fill="#ffffff">%d</text>`+"\n", margemX+8, y+17, v)
		}
		if inv > 0 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="#b03a2e"/>`+"\n", margemX+lv, y, li, barraH)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Courier New, monospace" font-size="14" fill="#ffffff">%d</text>`+"\n", margemX+lv+8, y+17, inv)
		}
		// carimbo girado no fim da linha
		fmt.Fprintf(&b, `<text x="742" y="%d" font-family="Courier New, monospace" font-size="12" font-weight="bold" fill="#8a7a55" transform="rotate(-4 742 %d)">%d doc.</text>`+"\n", y+17, y+17, v+inv)
	}
	b.WriteString(`<text x="40" y="438" font-family="Courier New, monospace" font-size="13" fill="#6b5d43">ARA 489 · 100% local · nenhum documento sai desta máquina</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
