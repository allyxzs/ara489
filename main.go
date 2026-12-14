// ARA 489 — Validador BR
// O guichê que confere documento brasileiro sem mandar nada para a nuvem.
package main

import (
	"fmt"
	"os"
	"strings"
)

const endereco = "127.0.0.1:4890"

func main() {
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "demo":
		demo()
	case "serve", "servir":
		if err := servir(endereco); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "grafico", "gráfico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", destino)
	case "validar":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "uso: validadorbr validar <tipo> <valor>   (tipos: auto cpf cnpj cep placa pix telefone titulo pis)")
			os.Exit(2)
		}
		r, ok := Validar(args[1], strings.Join(args[2:], " "))
		if !ok {
			fmt.Fprintln(os.Stderr, "tipo desconhecido:", args[1])
			os.Exit(2)
		}
		imprimir(r)
		if !r.Valido {
			os.Exit(1)
		}
	case "help", "-h", "--help", "ajuda":
		ajuda()
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", cmd)
		ajuda()
		os.Exit(2)
	}
}

func ajuda() {
	fmt.Print(`ARA 489 — Validador BR
O guichê que confere documento brasileiro sem mandar nada para a nuvem.

Uso:
  validadorbr demo                    roda a fila de documentos fictícios de teste
  validadorbr serve                   abre o guichê web em http://127.0.0.1:4890
  validadorbr validar <tipo> <valor>  carimba um documento (tipos: auto cpf cnpj
                                      cep placa pix telefone titulo pis)
  validadorbr grafico [arquivo]       gera assets/grafico.svg
  validadorbr help                    esta ajuda

Tudo roda local: nenhum documento sai desta máquina.
`)
}

func imprimir(r Resultado) {
	fmt.Printf("[%s] %s — %s\n", r.Carimbo, r.Rotulo, r.Entrada)
	if r.Formatado != "" {
		fmt.Printf("  formatado: %s\n", r.Formatado)
	}
	fmt.Printf("  despacho: %s\n", r.Motivo)
	for _, d := range r.Detalhes {
		fmt.Printf("  · %s\n", d)
	}
}

// demo é determinística: só documentos fictícios/conhecidos de teste,
// sem relógio, sem rede, sem depender do checkout.
func demo() {
	fmt.Println("ARA 489 — Validador BR · fila do guichê (documentos fictícios de teste)")
	fmt.Println(strings.Repeat("-", 72))
	validos, invalidos := 0, 0
	for i, e := range Exemplos {
		r, _ := Validar(e.Tipo, e.Valor)
		if r.Valido {
			validos++
		} else {
			invalidos++
		}
		fmt.Printf("senha %02d · %-18s %-38s %s\n", i+1, r.Rotulo, e.Valor, r.Carimbo)
		fmt.Printf("           despacho: %s\n", r.Motivo)
	}
	fmt.Println(strings.Repeat("-", 72))
	fmt.Printf("movimento: %d documentos · %d VÁLIDOS · %d INVÁLIDOS\n", len(Exemplos), validos, invalidos)
	fmt.Println("guichê web: validadorbr serve → http://127.0.0.1:4890 (só nesta máquina)")
}
