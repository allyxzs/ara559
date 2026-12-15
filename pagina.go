package main

// UI-objeto: a carteirinha de vacinação do pet — cartão creme de papel com
// borda picotada, coleira vermelha com plaquinha no topo e patinhas
// carimbadas pelas margens. Nada de painel genérico.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 559 — Pet Shops &amp; Veterinárias · carteirinha</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;
background:repeating-linear-gradient(45deg,#7a9b76 0 26px,#72916d 26px 52px);
color:#43331f;min-height:100vh;padding:34px 14px 46px}
h1{color:#fdf6e3;text-align:center;margin:0;font-size:30px;text-shadow:2px 2px 0 rgba(0,0,0,.25)}
.sub{color:#eef3df;text-align:center;margin:6px 0 26px;font-style:italic}
.coleira{max-width:820px;margin:0 auto;height:34px;background:#b03a2e;border:3px solid #7e271e;
border-radius:17px;position:relative;box-shadow:0 4px 10px rgba(0,0,0,.35);
background-image:radial-gradient(circle at 12px 50%,#e8c87a 5px,transparent 6px);
background-size:44px 100%}
.plaquinha{position:absolute;left:50%;top:26px;transform:translateX(-50%);
width:64px;height:64px;border-radius:50%;background:radial-gradient(circle at 35% 30%,#f4dc9a,#c9a24b);
border:3px solid #8a6d2a;display:flex;align-items:center;justify-content:center;
font-weight:bold;font-size:17px;color:#5d4712;box-shadow:0 4px 8px rgba(0,0,0,.3);z-index:2}
.carteirinha{max-width:820px;margin:44px auto 0;background:#fdf6e3;border:3px dashed #b08d57;
border-radius:14px;padding:52px 34px 26px;position:relative;box-shadow:0 16px 36px rgba(0,0,0,.4)}
.carteirinha:before{content:"🐾 🐾 🐾";position:absolute;top:12px;left:22px;opacity:.35;letter-spacing:18px}
.carteirinha:after{content:"🐾 🐾";position:absolute;bottom:10px;right:22px;opacity:.3;letter-spacing:18px}
h2{font-variant:small-caps;letter-spacing:2px;border-bottom:2px solid #d9c49a;
padding-bottom:5px;margin:22px 0 10px;font-size:19px;color:#7e4a1e}
.linha{display:flex;justify-content:space-between;gap:14px;padding:6px 2px;
border-bottom:1px dotted #cbb27f;font-size:15px}
.selo{display:inline-block;border:2px solid #2e7d5b;color:#2e7d5b;border-radius:4px;
padding:0 7px;font-size:12px;font-weight:bold;transform:rotate(-2deg)}
.selo.alerta{border-color:#b03a2e;color:#b03a2e}
.selo.aviso{border-color:#b07d2b;color:#8a5f14}
.foto{float:right;width:118px;height:118px;border:3px solid #b08d57;border-radius:8px;
background:#f3e5c3;display:flex;flex-direction:column;align-items:center;justify-content:center;
font-size:52px;margin:0 0 10px 16px;transform:rotate(2deg)}
.foto small{font-size:11px;letter-spacing:2px;color:#8a6d3a}
textarea{width:100%;height:150px;font:13px/1.5 monospace;padding:10px;
border:2px solid #cbb27f;border-radius:8px;background:#fffdf4}
button{font:inherit;font-size:15px;padding:8px 20px;margin-top:10px;cursor:pointer;
background:#b03a2e;color:#fdf6e3;border:2px solid #7e271e;border-radius:20px}
.rodape{text-align:center;color:#eef3df;margin-top:22px;font-size:13px;font-style:italic;max-width:760px;margin-left:auto;margin-right:auto}
</style></head><body>
<h1>ARA 559 — Pet Shops &amp; Veterinárias</h1>
<p class="sub">banho, tosa, consultas e a carteirinha dos pets · 100% local</p>
<div class="coleira"><div class="plaquinha">559</div></div>
<div class="carteirinha">
<div class="foto">🐶<small>FOTO DO PET</small></div>
<div id="conteudo">abrindo a carteirinha…</div>
<h2>Analisar os seus dados (JSON)</h2>
<textarea id="entrada" aria-label="JSON com pets, agendamentos e vacinas"></textarea>
<button id="analisar">Carimbar na carteirinha</button>
</div>
<p class="rodape">não orienta cuidado veterinário: só organiza a agenda e as datas
informadas na carteirinha — diagnóstico e conduta são do veterinário</p>
<script>
const $=id=>document.getElementById(id);
const brl=v=>"R$ "+v.toFixed(2).replace(".",",");
function selo(s){const c=s==="vencida"?"alerta":(s==="em dia"?"":"aviso");
return '<span class="selo '+c+'">'+s+"</span>"}
function mostrar(r){
  let h="<h2>Próximos agendamentos</h2>";
  h+=r.proximos.map(a=>'<div class="linha"><span>'+a.data+" "+a.hora+" · <b>"+a.pet+"</b> — "+a.servico+"</span><b>"+brl(a.valor)+"</b></div>").join("");
  h+='<div class="linha"><span>receita prevista da agenda</span><b>'+brl(r.receitaPrevista)+"</b></div>";
  h+="<h2>Carteirinha de vacinação (datas informadas)</h2>";
  h+=r.vacinas.map(v=>'<div class="linha"><span><b>'+v.pet+"</b> · "+v.vacina+" vence "+v.vencimento+"</span>"+selo(v.situacao)+"</div>").join("");
  h+="<h2>Pets frequentes</h2>";
  h+=r.frequentes.map(f=>'<div class="linha"><span>🐾 '+f.pet+"</span><b>"+f.total+" visitas</b></div>").join("");
  $("conteudo").innerHTML=h;
}
async function carregar(){
  const r=await (await fetch("/api/demo")).json();
  mostrar(r);
  $("entrada").value=JSON.stringify({pets:[{nome:"Bidu",especie:"cachorro",dono:"Marina"}],
    agendamentos:[{pet:"Bidu",servico:"banho",data:"2026-12-16",hora:"09:00",valor:60,status:"agendado"}],
    vacinas:[{pet:"Bidu",vacina:"V10",vencimento:"2027-03-10"}]},null,2);
}
$("analisar").onclick=async()=>{
  try{
    const dados=JSON.parse($("entrada").value);
    const r=await (await fetch("/api/analisar",{method:"POST",
      headers:{"Content-Type":"application/json"},
      body:JSON.stringify({dados:dados})})).json();
    if(r.erro){alert(r.erro);return}
    mostrar(r);
  }catch(e){alert("JSON inválido: "+e.message)}
};
carregar();
</script></body></html>`
