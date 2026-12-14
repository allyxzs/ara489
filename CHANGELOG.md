# Changelog

## 1.0.0 — 2026-12-14

- Guichê de conferência local (127.0.0.1:4890) com vidro, senha de fila,
  formulário pautado e carimbos VÁLIDO/INVÁLIDO.
- Validadores com dígitos verificadores reais e explicação do erro:
  CPF, CNPJ numérico e alfanumérico (letras valem ASCII − 48), CEP,
  placa antiga e Mercosul, chave Pix (CPF/CNPJ/e-mail/telefone/EVP),
  telefone BR com DDD, título de eleitor e PIS/PASEP.
- CLI com `demo`, `serve`, `validar`, `grafico` e `help`; API JSON com
  `/api/saude`, `/api/validar`, `/api/lote` e `/api/exemplos`.
- Demo determinística só com documentos fictícios de teste; gráfico SVG
  gerado pelo próprio código e conferido byte a byte nos testes.
