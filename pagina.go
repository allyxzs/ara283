package main

// Página verde-escuro/branco: grupos em cartões claros, checagem ao lado.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 283 · Saúde em Comunidade</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#eafff5;
background:radial-gradient(900px 520px at 90% -10%,#05966955,transparent),
radial-gradient(760px 460px at -10% 110%,#0d948844,transparent),#06231a}
main{max-width:1140px;margin:0 auto;padding:28px 20px 48px}
.pilulas{display:flex;gap:8px;flex-wrap:wrap}.pilula{padding:7px 14px;border-radius:999px;
border:1px solid #ffffff30;background:#ffffff12;font-size:13px}
.pilula.ativa{background:#ffffff;color:#064e3b;font-weight:700;border-color:transparent}
h1{font-size:42px;margin:14px 0 4px;letter-spacing:-.02em}h1 em{color:#34d399;font-style:normal}
.sub{color:#9fd8c0;margin:0 0 18px}
.ressalva{background:#fef3c7;color:#78350f;border-radius:18px;padding:14px 18px;
font-size:14px;line-height:1.5;margin-bottom:20px}
.numeros{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px}
.num{background:#ffffff;color:#064e3b;border-radius:22px;padding:18px}
.num b{font-size:40px;display:block;line-height:1}.num span{color:#3f7d68;font-size:13px}
.num.alerta b{color:#e11d48}
.colunas{display:grid;grid-template-columns:1fr 1.3fr;gap:16px;margin-top:16px}
@media(max-width:860px){.colunas{grid-template-columns:1fr}}
.painel{background:#ffffff14;border:1px solid #ffffff26;border-radius:24px;padding:20px;
backdrop-filter:blur(10px)}h2{margin:4px 0 14px;font-size:19px}
.grupo{background:#ffffff;color:#064e3b;border-radius:18px;padding:14px 16px;margin-bottom:10px}
.grupo p{margin:4px 0;font-size:16px;font-weight:700}.grupo small{color:#3f7d68}
.tema{font-size:11px;font-weight:800;text-transform:uppercase;letter-spacing:.08em;color:#059669}
.info{border:1px solid #ffffff26;background:#0a3527;border-radius:18px;padding:14px 16px;margin-bottom:10px}
.info p{margin:4px 0 8px;font-size:16px}.info small{color:#9fd8c0;display:block;line-height:1.5}
.selo{float:right;border-radius:999px;padding:3px 11px;font-size:12px;font-weight:800;color:#fff}
.confiavel{background:#059669}.cautela{background:#d97706}.suspeito{background:#e11d48}
.barra{height:9px;background:#ffffff22;border-radius:99px;overflow:hidden;margin:8px 0}
.barra i{display:block;height:100%;border-radius:99px}
textarea{width:100%;min-height:120px;border-radius:16px;border:1px solid #ffffff30;
background:#04170f;color:#eafff5;padding:14px;font-family:ui-monospace,monospace}
button{background:#34d399;color:#04281c;border:0;border-radius:999px;padding:11px 22px;
font-weight:700;cursor:pointer;margin-top:10px}
pre{white-space:pre-wrap;background:#04170f;border-radius:16px;padding:16px;color:#a7f3d0}
footer{color:#9fd8c0;font-size:13px;margin-top:30px}
</style></head><body><main>
<nav class="pilulas"><span class="pilula ativa">Grupos de apoio</span>
<span class="pilula">Checagem de informação</span><span class="pilula">127.0.0.1:2830 · local</span></nav>
<h1>Saúde <em>em Comunidade</em></h1>
<p class="sub">Grupos de apoio e informação confiável, cuidados pela própria comunidade.</p>
<div class="ressalva" id="ressalva"></div>
<section class="numeros" id="numeros"></section>
<div class="colunas">
<section class="painel"><h2>🤝 Grupos de apoio</h2><div id="grupos"></div></section>
<section class="painel"><h2>🔎 Checagem de informação</h2><div id="infos"></div></section>
</div>
<section class="painel" style="margin-top:16px"><h2>Checar a sua comunidade (JSON)</h2>
<textarea id="entrada" aria-label="JSON de grupos e informações"></textarea>
<button id="checar">Checar agora</button>
<pre id="saida">Carregando a demo…</pre></section>
<footer>ARA 283 · triagem de sinais, não é diagnóstico · emergência: 192 (SAMU)</footer>
</main><script>
const esc=s=>String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));
const classe=n=>n==="confiável"?"confiavel":n;
const cor=n=>n==="confiável"?"#34d399":n==="suspeito"?"#f43f5e":"#fbbf24";
function desenha(a){const r=a.resumo;ressalva.textContent=a.ressalva;
 numeros.innerHTML=[[r.grupos,"grupos de apoio",""],[r.membros,"membros",""],
  [r.encontros_na_semana,"encontros nesta semana",""],
  [r.suspeitas,"informações suspeitas","alerta"]].map(
  n=>'<div class="num '+n[2]+'"><b>'+n[0]+'</b><span>'+n[1]+'</span></div>').join("");
 grupos.innerHTML=a.grupos.map(g=>'<article class="grupo"><span class="tema">'+esc(g.tema)+'</span>'+
  '<p>'+esc(g.nome)+'</p><small>'+g.membros+' membros · encontro em '+g.proximo_encontro_dias+'d · '+
  'moderação de '+esc(g.moderador)+' · '+g.vagas+' vagas</small></article>').join("")
  ||"<p>Nenhum grupo cadastrado.</p>";
 infos.innerHTML=a.informacoes.map(i=>'<article class="info">'+
  '<span class="selo '+classe(i.nivel)+'">'+i.pontuacao+'/100 · '+esc(i.nivel)+'</span>'+
  '<p>'+esc(i.titulo)+'</p><div class="barra"><i style="width:'+i.pontuacao+'%;background:'+cor(i.nivel)+'"></i></div>'+
  '<small>'+esc(i.fonte)+' — '+esc(i.afirmacao)+'</small>'+
  i.motivos.map(m=>'<small>· '+esc(m)+'</small>').join("")+'</article>').join("")
  ||"<p>Nenhuma informação para checar.</p>";
}
fetch("/api/demo").then(r=>r.json()).then(a=>{desenha(a);
 saida.textContent="Demo carregada. Cole o JSON da sua comunidade e clique em Checar.";});
checar.onclick=async()=>{try{
 const r=await fetch("/api/checar",{method:"POST",headers:{"Content-Type":"application/json"},
  body:entrada.value||"{}"});const a=await r.json();
 if(!r.ok)throw new Error(a.erro||r.status);desenha(a);
 saida.textContent=JSON.stringify(a.resumo,null,2);
}catch(e){saida.textContent="Erro: "+e.message;}};
</script></body></html>
`
