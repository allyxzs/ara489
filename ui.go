package main

// paginaHTML é o guichê: vidro com abertura semicircular, senha de fila
// em papel picotado, formulário pautado e carimbo que bate no despacho.
// CSS/SVG desenhados à mão, fontes do sistema, zero rede externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 489 — Validador BR · Guichê de conferência</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; color:#2b2b26;
         background:#d8cfb4 repeating-linear-gradient(0deg,#d8cfb4 0 46px,#d0c5a6 46px 47px); }
  .placa { background:#2e4634; color:#f3ecd9; text-align:center; padding:18px 12px 12px;
           border-bottom:6px solid #8a6d3b; box-shadow:0 4px 10px rgba(0,0,0,.35); }
  .placa h1 { margin:0; font-size:30px; letter-spacing:3px; font-variant:small-caps; }
  .placa p { margin:4px 0 2px; font-style:italic; color:#cfd8bd; }
  .placa .brasao { display:inline-block; border:2px solid #c9b458; border-radius:50%;
                   width:54px; height:54px; line-height:50px; font-size:22px; color:#e8d98a;
                   font-family:"Courier New",monospace; font-weight:bold; margin-bottom:6px; }
  main { max-width:860px; margin:22px auto 0; padding:0 14px 30px; }
  /* o vidro do guichê */
  .vidro { position:relative; background:linear-gradient(115deg,rgba(210,228,220,.55),rgba(240,246,240,.25) 45%,rgba(200,220,210,.5));
           border:10px solid #5a4632; border-radius:6px; padding:20px 22px 0;
           box-shadow:inset 0 0 0 3px #8a6d3b, 0 8px 22px rgba(0,0,0,.3); }
  .vidro::before { content:""; position:absolute; top:0; left:0; right:0; height:70px;
           background:linear-gradient(100deg,transparent 30%,rgba(255,255,255,.35) 42%,transparent 55%); pointer-events:none; }
  .vidro h2 { margin:0 0 4px; font-variant:small-caps; letter-spacing:2px; color:#2e4634; }
  .vidro .aviso { font-size:14px; font-style:italic; color:#5c5340; margin:0 0 14px; }
  .abertura { width:300px; max-width:80%; height:64px; margin:16px auto 0; background:#3d3125;
              border-radius:150px 150px 0 0; border:6px solid #5a4632; border-bottom:none;
              box-shadow:inset 0 10px 18px rgba(0,0,0,.7); position:relative; }
  .abertura span { position:absolute; left:0; right:0; bottom:6px; text-align:center;
              color:#cbbd97; font-family:"Courier New",monospace; font-size:12px; letter-spacing:2px; }
  /* senha de fila */
  .senha { float:right; width:150px; background:#fffdf4; padding:10px 8px 8px; text-align:center;
           font-family:"Courier New",monospace; transform:rotate(2deg);
           box-shadow:2px 3px 8px rgba(0,0,0,.3);
           background-image:radial-gradient(circle at 6px 6px,#d8cfb4 3px,transparent 3.5px);
           background-size:16px 16px; background-repeat:repeat-x; background-position:top; }
  .senha small { display:block; letter-spacing:2px; color:#8a7a55; margin-top:8px; }
  .senha b { font-size:34px; color:#2e4634; }
  .senha em { display:block; font-size:11px; color:#8a7a55; font-style:normal; }
  /* formulário pautado */
  .formulario { background:#f7f1dc repeating-linear-gradient(0deg,#f7f1dc 0 31px,#c9bfa3 31px 32px);
                border:1px solid #b3a582; padding:18px 22px 22px; margin-top:18px;
                box-shadow:0 6px 16px rgba(0,0,0,.25); }
  .formulario h3 { margin:0 0 2px; font-variant:small-caps; letter-spacing:2px; color:#2e4634; }
  .formulario .sub { font-family:"Courier New",monospace; font-size:12px; color:#8a7a55; margin:0 0 14px; }
  label { display:block; font-variant:small-caps; letter-spacing:1px; margin:12px 0 4px; color:#4a4232; }
  select, input[type=text], textarea { width:100%; font-family:"Courier New",monospace; font-size:17px;
    padding:9px 10px; border:none; border-bottom:2px dotted #8a7a55; background:rgba(255,255,255,.55); color:#222; }
  textarea { min-height:86px; resize:vertical; }
  select:focus, input:focus, textarea:focus { outline:2px solid #2e7d4f; background:#fff; }
  .botoes { margin-top:18px; display:flex; gap:12px; flex-wrap:wrap; }
  button { font-family:Georgia,serif; font-variant:small-caps; letter-spacing:2px; font-size:16px;
           padding:11px 22px; cursor:pointer; border:2px solid #2e4634; background:#2e4634; color:#f3ecd9;
           box-shadow:3px 3px 0 #8a6d3b; }
  button:hover { background:#3a5a43; } button:active { transform:translate(2px,2px); box-shadow:1px 1px 0 #8a6d3b; }
  button.secundario { background:#f7f1dc; color:#2e4634; }
  .fichas { margin-top:16px; }
  .fichas p { font-family:"Courier New",monospace; font-size:12px; color:#8a7a55; margin:0 0 6px; }
  .ficha { display:inline-block; margin:0 6px 6px 0; padding:4px 9px; background:#fffdf4; cursor:pointer;
           border:1px dashed #8a7a55; font-family:"Courier New",monospace; font-size:13px; }
  .ficha:hover { background:#efe6c8; }
  /* despacho com carimbo */
  #despacho { display:none; position:relative; background:#fffdf4; border:1px solid #b3a582;
              margin-top:18px; padding:20px 24px 24px; box-shadow:0 6px 16px rgba(0,0,0,.25); overflow:hidden; }
  #despacho h3 { margin:0 0 8px; font-variant:small-caps; letter-spacing:2px; color:#2e4634; }
  #despacho .linha { font-family:"Courier New",monospace; font-size:15px; margin:5px 0; }
  #despacho ul { margin:10px 0 0; padding-left:20px; font-size:15px; line-height:1.5; }
  .carimbo { position:absolute; right:22px; top:34px; padding:6px 16px; font-family:"Courier New",monospace;
             font-weight:bold; font-size:30px; letter-spacing:4px; border:4px double currentColor;
             border-radius:6px; transform:rotate(-9deg); opacity:.88; mix-blend-mode:multiply;
             animation:bater .28s ease-in; }
  .carimbo.ok { color:#1e6b3c; } .carimbo.erro { color:#a02c22; }
  @keyframes bater { 0% { transform:rotate(-9deg) scale(2.4); opacity:0; }
                     70% { transform:rotate(-9deg) scale(.94); opacity:.95; }
                     100% { transform:rotate(-9deg) scale(1); opacity:.88; } }
  table { width:100%; border-collapse:collapse; font-family:"Courier New",monospace; font-size:14px; margin-top:10px; }
  td, th { border-bottom:1px dotted #b3a582; padding:6px 4px; text-align:left; }
  .v { color:#1e6b3c; font-weight:bold; } .i { color:#a02c22; font-weight:bold; }
  .balcao { height:26px; background:repeating-linear-gradient(90deg,#6b4e2e 0 90px,#5f4428 90px 92px);
            border-top:4px solid #8a6d3b; box-shadow:0 -3px 8px rgba(0,0,0,.3); }
  footer { text-align:center; font-family:"Courier New",monospace; font-size:12px; color:#5c5340; padding:14px; }
  @media (max-width:560px){ .senha{float:none;margin:0 auto 12px;} .carimbo{font-size:22px;top:auto;bottom:16px;} }
</style>
</head>
<body>
<header class="placa">
  <div class="brasao">489</div>
  <h1>Validador BR</h1>
  <p>Guichê de conferência de documentos brasileiros — sem fila e sem nuvem.</p>
</header>
<main>
  <section class="vidro">
    <div class="senha"><small>SUA SENHA</small><b>A-489</b><em>aguarde ser chamado<br>pelo carimbo</em></div>
    <h2>Guichê nº 489</h2>
    <p class="aviso">Apresente o documento pela abertura. Conferimos CPF, CNPJ (inclusive o
    alfanumérico novo), CEP, placa, chave Pix, telefone, título de eleitor e PIS/PASEP —
    dígito verificador por dígito verificador, tudo nesta máquina.</p>
    <div class="abertura"><span>· PASSE O DOCUMENTO ·</span></div>
  </section>

  <section class="formulario">
    <h3>Requerimento de conferência</h3>
    <p class="sub">form. 489-A · preencher em letra de forma · não rasurar</p>
    <label for="tipo">Tipo de documento</label>
    <select id="tipo">
      <option value="auto">Reconhecer pelo formato (automático)</option>
      <option value="cpf">CPF</option>
      <option value="cnpj">CNPJ (numérico ou alfanumérico)</option>
      <option value="cep">CEP</option>
      <option value="placa">Placa (antiga ou Mercosul)</option>
      <option value="pix">Chave Pix</option>
      <option value="telefone">Telefone BR com DDD</option>
      <option value="titulo">Título de eleitor</option>
      <option value="pis">PIS/PASEP</option>
    </select>
    <label for="valor">Documento apresentado</label>
    <input type="text" id="valor" placeholder="ex.: 529.982.247-25" autocomplete="off" spellcheck="false">
    <div class="botoes">
      <button id="conferir" type="button">Apresentar documento</button>
    </div>
    <div class="fichas">
      <p>fichas de exemplo (documentos fictícios de teste — clique para preencher):</p>
      <span id="fichas"></span>
    </div>
    <label for="lote">Ou apresente um maço: um documento por linha</label>
    <textarea id="lote" placeholder="529.982.247-25&#10;12.ABC.345/01DE-35&#10;BRA2E19"></textarea>
    <div class="botoes">
      <button id="conferirLote" type="button" class="secundario">Conferir o maço</button>
    </div>
  </section>

  <section id="despacho" aria-live="polite"></section>
</main>
<div class="balcao"></div>
<footer>ARA 489 · expediente local em 127.0.0.1:4890 · nenhum documento sai desta máquina · MIT allyxzs</footer>
<script>
"use strict";
const $ = id => document.getElementById(id);
function esc(s){ return String(s).replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c])); }
function mostrar(html){ const d = $("despacho"); d.innerHTML = html; d.style.display = "block"; d.scrollIntoView({behavior:"smooth", block:"nearest"}); }
async function conferir(){
  const valor = $("valor").value.trim();
  if(!valor){ mostrar("<h3>Despacho</h3><p class='linha'>Nenhum documento foi passado pela abertura.</p>"); return; }
  const r = await fetch("/api/validar", {method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify({tipo: $("tipo").value, valor})});
  const d = await r.json();
  if(!r.ok){ mostrar("<h3>Despacho</h3><p class='linha'>" + esc(d.erro || "erro") + "</p>"); return; }
  mostrar(
    "<div class='carimbo " + (d.valido ? "ok" : "erro") + "'>" + esc(d.carimbo) + "</div>" +
    "<h3>Despacho — " + esc(d.rotulo) + "</h3>" +
    "<p class='linha'>apresentado: " + esc(d.entrada) + "</p>" +
    (d.formatado ? "<p class='linha'>formatado:&nbsp;&nbsp; " + esc(d.formatado) + "</p>" : "") +
    "<p class='linha'>parecer: " + esc(d.motivo) + "</p>" +
    "<ul>" + d.detalhes.map(x => "<li>" + esc(x) + "</li>").join("") + "</ul>");
}
async function conferirLote(){
  const linhas = $("lote").value;
  const r = await fetch("/api/lote", {method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify({tipo: $("tipo").value, linhas})});
  const d = await r.json();
  if(!r.ok){ mostrar("<h3>Despacho do maço</h3><p class='linha'>" + esc(d.erro || "erro") + "</p>"); return; }
  const linhasHtml = d.resultados.map(x =>
    "<tr><td>" + esc(x.rotulo) + "</td><td>" + esc(x.entrada) + "</td><td>" +
    esc(x.formatado || "—") + "</td><td class='" + (x.valido ? "v" : "i") + "'>" + esc(x.carimbo) + "</td></tr>").join("");
  mostrar("<h3>Despacho do maço</h3><p class='linha'>" + d.total + " documentos · " +
    d.validos + " VÁLIDOS · " + d.invalidos + " INVÁLIDOS</p>" +
    "<table><tr><th>tipo</th><th>apresentado</th><th>formatado</th><th>carimbo</th></tr>" + linhasHtml + "</table>");
}
$("conferir").addEventListener("click", conferir);
$("conferirLote").addEventListener("click", conferirLote);
$("valor").addEventListener("keydown", e => { if(e.key === "Enter") conferir(); });
fetch("/api/exemplos").then(r => r.json()).then(d => {
  $("fichas").innerHTML = d.exemplos.map((e,i) =>
    "<span class='ficha' data-i='" + i + "'>" + esc(e.valor) + "</span>").join("");
  document.querySelectorAll(".ficha").forEach(f => f.addEventListener("click", () => {
    const e = d.exemplos[Number(f.dataset.i)];
    $("tipo").value = e.tipo; $("valor").value = e.valor; conferir();
  }));
}).catch(() => {});
</script>
</body>
</html>
`
