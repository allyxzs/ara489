package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Servidor do guichê: só escuta em 127.0.0.1:4890, sem rede externa,
// sem fontes/CDN — a página inteira vai embutida neste binário.
func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", pagina)
	mux.HandleFunc("/api/saude", saude)
	mux.HandleFunc("/api/validar", apiValidar)
	mux.HandleFunc("/api/lote", apiLote)
	mux.HandleFunc("/api/exemplos", apiExemplos)
	return mux
}

func servir(endereco string) error {
	fmt.Printf("ARA 489 — Validador BR · guichê aberto em http://%s (Ctrl+C encerra o expediente)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"erro": msg})
}

func pagina(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "guichê não encontrado: "+r.URL.Path)
		return
	}
	if r.Method != http.MethodGet {
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido aqui: "+r.Method)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, paginaHTML)
}

func saude(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		erroJSON(w, http.StatusMethodNotAllowed, "use GET")
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"servico": "ARA 489 — Validador BR", "status": "guichê aberto",
		"endereco": endereco, "tipos": Tipos, "local": true,
	})
}

type pedidoValidar struct {
	Tipo  string `json:"tipo"`
	Valor string `json:"valor"`
}

func apiValidar(w http.ResponseWriter, r *http.Request) {
	var p pedidoValidar
	switch r.Method {
	case http.MethodGet:
		p.Tipo = r.URL.Query().Get("tipo")
		p.Valor = r.URL.Query().Get("valor")
	case http.MethodPost:
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil || json.Unmarshal(corpo, &p) != nil {
			erroJSON(w, http.StatusBadRequest, `JSON inválido; esperado {"tipo":"cpf","valor":"529.982.247-25"}`)
			return
		}
	default:
		erroJSON(w, http.StatusMethodNotAllowed, "use GET ou POST")
		return
	}
	if strings.TrimSpace(p.Valor) == "" {
		erroJSON(w, http.StatusBadRequest, "campo \"valor\" é obrigatório")
		return
	}
	res, ok := Validar(p.Tipo, p.Valor)
	if !ok {
		erroJSON(w, http.StatusBadRequest, "tipo desconhecido: "+p.Tipo+" (use auto, cpf, cnpj, cep, placa, pix, telefone, titulo ou pis)")
		return
	}
	escreverJSON(w, http.StatusOK, res)
}

type pedidoLote struct {
	Tipo    string   `json:"tipo"`
	Valores []string `json:"valores"`
	Linhas  string   `json:"linhas"`
}

func apiLote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		erroJSON(w, http.StatusMethodNotAllowed, "use POST")
		return
	}
	var p pedidoLote
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || json.Unmarshal(corpo, &p) != nil {
		erroJSON(w, http.StatusBadRequest, `JSON inválido; esperado {"tipo":"auto","valores":["...","..."]}`)
		return
	}
	valores := p.Valores
	if len(valores) == 0 && p.Linhas != "" {
		for _, l := range strings.Split(p.Linhas, "\n") {
			if strings.TrimSpace(l) != "" {
				valores = append(valores, strings.TrimSpace(l))
			}
		}
	}
	if len(valores) == 0 {
		erroJSON(w, http.StatusBadRequest, "informe \"valores\" (lista) ou \"linhas\" (um documento por linha)")
		return
	}
	if len(valores) > 500 {
		erroJSON(w, http.StatusBadRequest, "lote máximo de 500 documentos por vez")
		return
	}
	resultados := make([]Resultado, 0, len(valores))
	validos := 0
	for _, v := range valores {
		res, ok := Validar(p.Tipo, v)
		if !ok {
			erroJSON(w, http.StatusBadRequest, "tipo desconhecido: "+p.Tipo)
			return
		}
		if res.Valido {
			validos++
		}
		resultados = append(resultados, res)
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"total": len(resultados), "validos": validos,
		"invalidos": len(resultados) - validos, "resultados": resultados,
	})
}

func apiExemplos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		erroJSON(w, http.StatusMethodNotAllowed, "use GET")
		return
	}
	type item struct {
		Tipo   string `json:"tipo"`
		Valor  string `json:"valor"`
		Valido bool   `json:"valido"`
	}
	itens := make([]item, 0, len(Exemplos))
	for _, e := range Exemplos {
		res, _ := Validar(e.Tipo, e.Valor)
		itens = append(itens, item{e.Tipo, e.Valor, res.Valido})
	}
	escreverJSON(w, http.StatusOK, map[string]any{"exemplos": itens})
}
