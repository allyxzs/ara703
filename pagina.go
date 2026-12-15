package main

import (
	"fmt"
	"html"
	"strings"
)

// PaginaHTML: mesa de revisor de jornal — prova em papel pautado, régua no
// topo, marcas de lápis vermelho circulando cada achado da demo.
func PaginaHTML() string {
	rel := RelatorioDemo()
	var marcas strings.Builder
	for _, a := range rel.Achados {
		local := a.Arquivo
		if a.Linha > 0 {
			local = fmt.Sprintf("%s:%d", a.Arquivo, a.Linha)
		}
		fmt.Fprintf(&marcas, `<article class="marca sev-%s"><span class="circulo">%s</span>
<h3>%s <small>%s</small></h3><p>%s</p><p class="sugestao">→ %s</p>
<code>%s</code></article>`,
			a.Severidade, a.Severidade, html.EscapeString(a.Regra), html.EscapeString(local),
			html.EscapeString(a.Mensagem), html.EscapeString(a.Sugestao), html.EscapeString(a.Trecho))
	}
	regua := strings.Repeat(`<span class="tick"></span>`, 60)
	return fmt.Sprintf(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 703 — Code Reviewer</title><style>
*{box-sizing:border-box}body{margin:0;background:#4a3826;font-family:Georgia,'Times New Roman',serif;color:#2b2118}
.mesa{max-width:980px;margin:0 auto;padding:18px 14px 40px}
.regua{height:26px;background:linear-gradient(#e8d9ae,#d9c48a);border:1px solid #a98f57;border-radius:3px;display:flex;align-items:flex-start;justify-content:space-between;padding:0 6px;box-shadow:0 3px 8px #0008}
.tick{width:1px;height:9px;background:#6b5b45}.tick:nth-child(5n){height:16px}
.prova{background:repeating-linear-gradient(#f7f0dd,#f7f0dd 27px,#e7dcc0 28px);margin-top:14px;padding:34px 42px 30px;box-shadow:0 10px 30px #000a;transform:rotate(-.3deg)}
.masthead{text-align:center;border-bottom:4px double #2b2118;padding-bottom:10px}
.masthead h1{margin:0;font-size:44px;letter-spacing:2px;text-transform:uppercase}
.masthead p{margin:4px 0;font-style:italic;color:#6b5b45}
.carimbo{display:inline-block;border:3px solid #b3261e;color:#b3261e;border-radius:6px;padding:4px 14px;font-weight:bold;transform:rotate(-4deg);text-transform:uppercase;letter-spacing:1px;margin:14px 0}
.nota{font-size:20px}.nota b{color:#b3261e;font-size:30px}
.marca{position:relative;border-left:3px solid #b3261e;padding:8px 12px;margin:14px 0;background:#fff8}
.marca h3{margin:0 0 4px;font-size:17px}.marca h3 small{color:#6b5b45;font-family:monospace}
.marca p{margin:3px 0}.sugestao{color:#37511f;font-style:italic}
.marca code{display:block;font-family:monospace;font-size:13px;background:#efe6cc;padding:5px 8px;overflow-x:auto;white-space:pre}
.circulo{position:absolute;right:10px;top:8px;border:2px solid #b3261e;color:#b3261e;border-radius:50%%;padding:6px 10px;transform:rotate(6deg);font-size:12px;text-transform:uppercase}
.sev-media{border-color:#d97706}.sev-media .circulo{border-color:#d97706;color:#d97706}
.sev-baixa{border-color:#5b7a3a}.sev-baixa .circulo{border-color:#5b7a3a;color:#5b7a3a}
textarea{width:100%%;min-height:150px;font-family:monospace;background:#fffdf4;border:1px solid #a98f57;padding:10px}
button{background:#b3261e;color:#f7f0dd;border:0;padding:10px 22px;font-family:Georgia,serif;font-size:16px;cursor:pointer;border-radius:3px}
button:hover{background:#8f1d17}footer{text-align:center;color:#d9c48a;margin-top:16px;font-size:13px}
</style></head><body><div class="mesa"><div class="regua">%s</div>
<main class="prova"><header class="masthead"><h1>O Revisor</h1>
<p>ARA 703 · Code Reviewer — revisão de código com contexto e sugestões claras · edição local, só na sua máquina</p></header>
<p><span class="carimbo">%s</span></p>
<p class="nota">Prova da demo: <b>%d/100</b> · %d arquivos · +%d/−%d linhas ·
%d marcas (%d alta, %d média, %d baixa). Segredos aparecem mascarados.</p>
<section id="marcas">%s</section>
<h2>Revisar outro diff</h2>
<p>Cole um <code>git diff</code> — a análise roda aqui, em 127.0.0.1, sem nuvem.</p>
<textarea id="diff" placeholder="diff --git a/... b/..."></textarea>
<p><button id="btn">Marcar de lápis vermelho</button> <span id="resumo"></span></p>
</main><footer>ARA 703 · porta 7030 · nenhum código sai desta mesa</footer></div>
<script>
document.getElementById('btn').onclick=async()=>{
 const r=await fetch('/api/revisar',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({diff:document.getElementById('diff').value})});
 const d=await r.json();
 document.getElementById('resumo').textContent='Nota '+d.nota+'/100 — '+d.veredito+' ('+d.achados.length+' marcas)';
 document.getElementById('marcas').innerHTML=d.achados.map(a=>
  '<article class="marca sev-'+a.severidade+'"><span class="circulo">'+a.severidade+'</span><h3>'+
  a.regra+' <small>'+a.arquivo+(a.linha?':'+a.linha:'')+'</small></h3><p>'+a.mensagem+
  '</p><p class="sugestao">→ '+a.sugestao+'</p><code></code></article>').join('')||'<p>Prova limpa!</p>';
 [...document.querySelectorAll('#marcas code')].forEach((c,i)=>c.textContent=d.achados[i].trecho);
};
</script></body></html>`, regua, rel.Veredito, rel.Nota, len(rel.Arquivos), rel.Adicionadas, rel.Removidas,
		len(rel.Achados), rel.PorSeveridade["alta"], rel.PorSeveridade["media"], rel.PorSeveridade["baixa"], marcas.String())
}
