<p align="center"><img src="assets/logo.svg" alt="Logo do Validador BR: brasão 489 com carimbo VÁLIDO" width="180"></p>

# ARA 489 — Validador BR

> **O guichê que confere documento brasileiro sem mandar nada para a nuvem.**

![Demonstração do Validador BR: a fila do guichê anda senha a senha e o carimbo bate VÁLIDO ou INVÁLIDO](assets/demo.gif)

CPF, CNPJ (inclusive o **alfanumérico novo**), CEP, placa antiga e Mercosul,
chave Pix, telefone com DDD, título de eleitor e PIS/PASEP — conferidos
dígito verificador por dígito verificador, com formatação e explicação do
erro em português. Tudo **100% local e privado**: nenhum documento sai da sua
máquina, não há conta, não há nuvem, não há rede (o servidor só escuta em
`127.0.0.1:4890` e a página não carrega fonte nem script externo).

![Print do guichê: formulário pautado com a fila de documentos, senha A-489, vidro e carimbo](assets/print.png)

## O que o guichê confere

| Documento | O que é conferido de verdade |
|---|---|
| **CPF** | 11 dígitos, rejeita repetidos, os 2 dígitos verificadores (módulo 11, pesos 10→2 e 11→2) |
| **CNPJ** | Numérico e **alfanumérico**: 12 caracteres + 2 DVs numéricos; cada letra vale **ASCII − 48** (A=17 … Z=42) |
| **CEP** | 8 dígitos, formato `00000-000` e a faixa postal do 1º dígito (CEP não tem DV — ver limitações) |
| **Placa** | Padrão antigo `ABC-1234` e Mercosul `ABC1D23` |
| **Chave Pix** | Reconhece o tipo: CPF, CNPJ (também alfanumérico), e-mail, telefone `+55…` e aleatória EVP (UUID) — e valida o documento por trás |
| **Telefone BR** | DDD contra a lista dos 67 códigos em uso; celular de 9 dígitos começando com 9; fixo de 8 começando entre 2 e 5; aceita `+55` |
| **Título de eleitor** | 12 dígitos, código de UF 01–28 e os 2 DVs, com as exceções oficiais (resto 10 → 0; resto 0 → 1 só para SP e MG) |
| **PIS/PASEP** | 11 dígitos, DV com pesos 3,2,9,8,7,6,5,4,3,2 |

Cada conferência devolve o **carimbo** (VÁLIDO/INVÁLIDO), o documento
**formatado**, o **despacho** (o motivo, em uma frase) e os **detalhes**:
a soma ponderada, o resto da divisão e o dígito esperado — para você ver
exatamente onde o documento tropeçou.

## Exemplos reais (conferidos)

Somente documentos fictícios/conhecidos de teste:

```text
$ ./validadorbr.sh validar cnpj 12.ABC.345/01DE-35
[VÁLIDO] CNPJ — 12.ABC.345/01DE-35
  formatado: 12.ABC.345/01DE-35
  despacho: CNPJ alfanumérico com os dois dígitos verificadores conferindo.
  · CNPJ alfanumérico: cada letra vale ASCII − 48 (A=17, B=18, …, Z=42); os 2 dígitos verificadores continuam numéricos.
  · 1º dígito: soma ponderada (pesos 5,4,3,2,9…2) = 459; resto 8 → esperado 3, informado 3.
  · 2º dígito: soma ponderada (pesos 6,5,4,3,2,9…2) = 424; resto 6 → esperado 5, informado 5.
```

```text
$ ./validadorbr.sh validar cpf 529.982.247-24
[INVÁLIDO] CPF — 529.982.247-24
  despacho: Segundo dígito verificador errado: esperado 5.
  · 1º dígito: soma ponderada (pesos 10→2) = 295; 295 mod 11 = 9 → dígito esperado 2, informado 2.
  · 2º dígito: soma ponderada (pesos 11→2) = 347; 347 mod 11 = 6 → dígito esperado 5, informado 4.
```

A demo roda a fila inteira do guichê (17 documentos fictícios):

```text
$ ./validadorbr.sh demo
ARA 489 — Validador BR · fila do guichê (documentos fictícios de teste)
------------------------------------------------------------------------
senha 01 · CPF                529.982.247-25                         VÁLIDO
senha 02 · CPF                529.982.247-24                         INVÁLIDO
senha 04 · CNPJ               12.ABC.345/01DE-35                     VÁLIDO
senha 07 · Placa de veículo   BRA2E19                                VÁLIDO
senha 14 · Telefone BR        (20) 98765-4321                        INVÁLIDO
senha 15 · Título de eleitor  1234 5678 0191                         VÁLIDO
------------------------------------------------------------------------
movimento: 17 documentos · 12 VÁLIDOS · 5 INVÁLIDOS
```

## Como rodar

Pré-requisito: Go 1.22 ou mais novo. Só biblioteca padrão — nada para baixar.

```bash
./validadorbr.sh demo                          # a fila de documentos de teste
./validadorbr.sh serve                         # guichê web em http://127.0.0.1:4890
./validadorbr.sh validar auto BRA2E19          # reconhece pelo formato
./validadorbr.sh validar titulo "1234 5678 0191"
./validadorbr.sh grafico                       # regenera assets/grafico.svg
./validadorbr.sh help
# ou, com make:  make demo · make serve · make test · make grafico · make assets
```

`validar` sai com código `0` se o documento é válido e `1` se é inválido —
dá para usar em script e em CI.

## Guichê web e API

`serve` abre o guichê em **http://127.0.0.1:4890** (só nesta máquina):
vidro com abertura, senha de fila A-489, formulário pautado, fichas de
exemplo clicáveis, conferência de um documento ou de um maço (um por linha)
e o carimbo batendo no despacho. Sem fontes ou CDN externos: funciona
offline, com as fontes do sistema.

API JSON (respostas `200`/`400`/`404`/`405` conforme o caso):

```bash
curl -s localhost:4890/api/saude
curl -s -X POST localhost:4890/api/validar \
  -H 'Content-Type: application/json' \
  -d '{"tipo":"cnpj","valor":"12.ABC.345/01DE-35"}'
curl -s "localhost:4890/api/validar?tipo=placa&valor=BRA2E19"
curl -s -X POST localhost:4890/api/lote \
  -H 'Content-Type: application/json' \
  -d '{"tipo":"auto","linhas":"529.982.247-25\nBRA2E19\nlixo"}'
curl -s localhost:4890/api/exemplos
```

Tipos aceitos: `auto`, `cpf`, `cnpj`, `cep`, `placa`, `pix`, `telefone`,
`titulo`, `pis`. No modo `auto`, 11 dígitos são lidos como CPF, mas o
despacho avisa como o mesmo número se sairia como PIS/PASEP e como celular.

## Gráfico do movimento

![Gráfico do movimento do guichê na demo, por tipo de documento](assets/grafico.svg)

`assets/grafico.svg` é gerado pelo próprio código (`validadorbr grafico`) a
partir dos documentos da demo e conferido **byte a byte** nos testes e no CI.

## Testes

```bash
go vet ./...
go test ./...
```

Os testes cobrem cada validador (válidos, inválidos, repetidos, DDD
inexistente, UF inexistente, DV alfanumérico, exceções do título), a
detecção automática, a âncora da demo (17 documentos, 12 válidos, 5
inválidos), o gráfico byte a byte e a API (200/400/404/405, lote, página
offline sem referência externa). A demo é determinística também dentro de
um clone git: não depende de relógio, rede, `git blame` nem data de arquivo.

`assets/demo.gif` e `assets/print.png` (820×460) são gerados da saída real
da demo por `tools/gerar_assets.py` (PIL): o script roda `go run . demo`,
lê as senhas e carimbos e desenha o guichê quadro a quadro.

## Estrutura

```text
ara489/
├── main.go            CLI: demo, serve, validar, grafico, help
├── validador.go       os 8 validadores + detecção automática + exemplos
├── servidor.go        HTTP em 127.0.0.1:4890 e API JSON
├── ui.go              o guichê (HTML/CSS/JS embutidos, offline)
├── grafico.go         assets/grafico.svg desenhado pelo código
├── validador_test.go  testes dos validadores e da demo
├── servidor_test.go   testes da API e da página
├── validadorbr.sh     lançador (go run .)
├── tools/gerar_assets.py
├── assets/            logo.svg, demo.gif, print.png, grafico.svg
├── Makefile · CHANGELOG.md · LICENSE
└── .github/workflows/ci.yml   (ubuntu-24.04: vet, testes, demo, gráfico)
```

## Limitações honestas

- **Válido ≠ existente.** Dígito verificador prova que o número foi bem
  formado, não que ele foi emitido, está ativo ou pertence a alguém. Nada
  aqui consulta Receita, TSE, Detran, Correios ou banco — de propósito:
  é o preço (e a graça) de ser 100% local.
- **CEP e placa não têm dígito verificador**: a conferência é de formato,
  faixa postal e padrão. Um CEP bem formado pode não existir.
- **Chave Pix**: o formato e o documento por trás são conferidos; se a
  chave está cadastrada em algum banco, só o banco sabe.
- **CNPJ alfanumérico** segue a regra publicada pela Receita Federal
  (valor = ASCII − 48, DVs numéricos). Se a regra final mudar, os pesos e
  a conversão estão isolados em `validador.go`.
- Título de eleitor antigo, com menos de 12 dígitos, não é aceito; complete
  com zeros à esquerda antes de apresentar no guichê.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
