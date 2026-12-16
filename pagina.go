package main

// UI-objeto do ARA 840: a mesa de animação — tampo de madeira, cenário
// de papelão pintado, boneco de massinha com fantasmas de onion skin,
// câmera em tripé com REC piscando e claquete. O boneco anda de
// verdade, quadro a quadro (sem interpolação suave: é stop motion).

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 840 · Stop Motion — mesa de animação</title>
<style>
*{box-sizing:border-box}
body{margin:0;min-height:100vh;font-family:Georgia,'Times New Roman',serif;color:#2b2620;
 background:#241a12;padding:22px 14px 36px}
h1{color:#f4ecd8;text-align:center;margin:0;font-size:29px}
.sub{color:#c9b98f;text-align:center;font-style:italic;margin:5px 0 18px}
.mesa{max-width:980px;margin:0 auto;background:repeating-linear-gradient(90deg,#8a6844 0 130px,#7d5f3d 130px 134px);
 border:5px solid #4a3520;border-radius:10px;padding:22px 22px 18px;
 box-shadow:0 24px 48px #000c;position:relative}
.palco{display:flex;gap:18px;align-items:flex-end}
.cenario{flex:1;position:relative;height:400px;background:linear-gradient(180deg,#cfe0e8 0 62%,#a87c50 62% 100%);
 border:3px solid #4a3520;overflow:hidden;box-shadow:inset 0 0 26px #0005}
.cenario::before{content:"";position:absolute;inset:0;background:#7d9b76;
 clip-path:polygon(0 62%,30% 30%,62% 52%,100% 62%,100% 82%,0 82%)}
.sol{position:absolute;right:9%;top:8%;width:52px;height:52px;border-radius:50%;background:#f2c44c}
.fita{position:absolute;bottom:15%;width:34px;height:9px;background:#f4ecd8;opacity:.85;
 transform:rotate(-4deg);border:1px solid #c9b98f}
/* boneco de massinha */
.boneco{position:absolute;width:64px;height:118px;left:8%;bottom:14%;transform-origin:50% 100%}
.boneco .cabeca{position:absolute;left:13px;top:0;width:38px;height:38px;border-radius:50%;background:#f0b48a}
.boneco .cabeca::before{content:"";position:absolute;left:2px;top:-7px;width:34px;height:17px;
 border-radius:50%;background:#ce4030}
.boneco .cabeca::after{content:"";position:absolute;right:9px;top:15px;width:5px;height:5px;
 border-radius:50%;background:#2b2620;box-shadow:-13px 7px 0 -1px #2b2620}
.boneco .tronco{position:absolute;left:10px;top:40px;width:44px;height:56px;
 border-radius:46% 46% 40% 40%;background:#3a6ea8}
.boneco .braco{position:absolute;top:48px;width:11px;height:46px;border-radius:6px;
 background:#3a6ea8;transform-origin:50% 4px}
.boneco .braco.esq{left:2px}.boneco .braco.dir{right:2px}
.boneco .perna{position:absolute;top:92px;width:13px;height:26px;border-radius:6px;background:#2e4a6b}
.boneco .perna.esq{left:15px}.boneco .perna.dir{right:15px}
.fantasma{opacity:.28;filter:saturate(.4)}
/* câmera em tripé */
.camera{width:150px;text-align:center;flex:none}
.corpo-cam{position:relative;width:118px;height:76px;margin:0 auto;background:#2b2620;
 border-radius:10px;box-shadow:inset 0 0 0 3px #45403a}
.corpo-cam::before{content:"";position:absolute;left:-30px;top:20px;width:32px;height:36px;
 background:#171310;border-radius:6px 0 0 6px;box-shadow:inset 0 0 0 5px #3a6ea8}
.rec{position:absolute;right:10px;top:9px;color:#ff5a4a;font-size:12px;font-weight:bold;
 animation:pisca 1.1s steps(2) infinite}
@keyframes pisca{50%{opacity:.15}}
.visor{position:absolute;left:14px;top:12px;width:52px;height:38px;background:#101820;
 border:2px solid #45403a;border-radius:4px;color:#8fc3dd;font-size:11px;
 display:grid;place-items:center;font-family:monospace}
.tripe{width:110px;height:120px;margin:-2px auto 0;position:relative}
.tripe::before,.tripe::after,.tripe i{content:"";position:absolute;top:0;width:7px;height:124px;
 background:#45403a;border-radius:3px;transform-origin:50% 0}
.tripe::before{left:52px;transform:rotate(21deg)}
.tripe::after{left:52px;transform:rotate(-21deg)}
.tripe i{left:52px}
.flash{position:absolute;inset:0;background:#fff;opacity:0;pointer-events:none}
.flash.ativo{animation:flash .28s ease-out}
@keyframes flash{0%{opacity:.85}100%{opacity:0}}
/* claquete + prancheta */
.linha{display:flex;gap:16px;flex-wrap:wrap;margin-top:18px;align-items:stretch}
.claquete{flex:none;width:230px;background:#171310;color:#f4ecd8;border-radius:6px;
 padding:10px 14px 12px;transform:rotate(-1.6deg);box-shadow:0 8px 18px #0009;font-family:monospace}
.claquete .topo{height:20px;margin:-10px -14px 9px;border-radius:6px 6px 0 0;
 background:repeating-linear-gradient(55deg,#f4ecd8 0 18px,#171310 18px 36px)}
.claquete b{font-size:15px}
.prancheta{flex:1;min-width:280px;background:#fffdf4;border:1.5px solid #c9b98f;border-radius:4px;
 padding:12px 16px;box-shadow:0 6px 14px #0007;transform:rotate(.4deg);font-size:14.5px}
.prancheta b{color:#8c2a1e}
.controles{display:flex;gap:13px;flex-wrap:wrap;align-items:end;margin-top:16px;
 background:#00000033;border-radius:8px;padding:14px 16px}
.controles label{display:flex;flex-direction:column;gap:4px;font-size:13px;color:#f4ecd8}
select,input{font:inherit;background:#fffdf4;border:1.5px solid #4a3520;border-radius:5px;padding:6px}
button{font:inherit;font-weight:bold;background:#ce4030;color:#fff8ec;border:2px solid #8c2a1e;
 border-radius:8px;padding:10px 16px;cursor:pointer;box-shadow:0 4px 0 #8c2a1e}
button.secundario{background:#f4ecd8;color:#2b2620;border-color:#4a3520;box-shadow:0 4px 0 #4a3520}
button:active{transform:translateY(3px);box-shadow:0 1px 0 #8c2a1e}
.rodape{color:#c9b98f;text-align:center;font-style:italic;margin-top:16px;font-size:13.5px}
</style></head><body>
<h1>🎬 Mesa de Animação · ARA 840</h1>
<p class="sub">Stop Motion — quadro a quadro, com objetos reais · 127.0.0.1:8400</p>
<div class="mesa">
 <div class="palco">
  <div class="cenario" id="cenario">
    <div class="sol"></div>
    <div class="fita" style="left:10%"></div>
    <div class="fita" style="right:10%"></div>
    <div class="boneco fantasma" id="fantasma2"></div>
    <div class="boneco fantasma" id="fantasma1"></div>
    <div class="boneco" id="boneco"></div>
    <div class="flash" id="flash"></div>
  </div>
  <div class="camera">
    <div class="corpo-cam"><div class="visor" id="visor">Q 0/48</div>
      <div class="rec">● REC</div></div>
    <div class="tripe"><i></i></div>
  </div>
 </div>
 <div class="linha">
  <div class="claquete"><div class="topo"></div>
    <b id="claquete-titulo">O boneco atravessa a mesa</b><br>
    <span id="claquete-info">cena 1 · 12 fps · câmera fixa</span></div>
  <div class="prancheta" id="prancheta">preparando a mesa…</div>
 </div>
 <div class="controles">
  <label>ação <select id="acao">
    <option value="caminhar">caminhar</option><option value="pular">pular</option>
    <option value="dancar">dançar</option><option value="voar">voar</option></select></label>
  <label>duração (s) <span id="d-val">4</span>
    <input id="duracao" type="range" min="2" max="10" step="1" value="4"></label>
  <label>fps <span id="f-val">12</span>
    <input id="fps" type="range" min="6" max="24" step="2" value="12"></label>
  <label>onion skin <span id="o-val">2</span>
    <input id="onion" type="range" min="0" max="2" step="1" value="2"></label>
  <button id="capturar">📸 CAPTURAR QUADRO</button>
  <button id="tocar" class="secundario">▶ TOCAR A CENA</button>
 </div>
</div>
<p class="rodape">storyboard e plano completo pela CLI:
<code>ara840 storyboard exemplo/cena.json storyboard.svg</code></p>
<script>
const $=id=>document.getElementById(id);
for(const id of ["boneco","fantasma1","fantasma2"])
  $(id).innerHTML='<div class="cabeca"></div><div class="tronco"></div>'+
   '<div class="braco esq"></div><div class="braco dir"></div>'+
   '<div class="perna esq"></div><div class="perna dir"></div>';
let plano=null,quadro=0,timer=null;
function poseLocal(acao,p){
  // espelha as poses do núcleo Go (mesmas fórmulas)
  if(acao==="pular")return{x:14+72*p,y:78-46*Math.sin(Math.PI*p),
    rot:14*Math.sin(2*Math.PI*p),esc:1-.32*Math.pow(Math.abs(Math.cos(Math.PI*p)),6),
    braco:-120*Math.sin(Math.PI*p)};
  if(acao==="dancar")return{x:50+19*Math.sin(4*Math.PI*p),
    y:78-9*Math.abs(Math.sin(6*Math.PI*p)),rot:17*Math.sin(4*Math.PI*p),
    esc:1-.14*Math.abs(Math.cos(6*Math.PI*p)),braco:80*Math.sin(6*Math.PI*p)};
  if(acao==="voar")return{x:8+84*p,y:72-40*Math.sin(Math.PI*p),
    rot:-16+26*p,esc:1,braco:-70+24*Math.sin(8*Math.PI*p)};
  const passos=Math.max(2,Math.round(plano.duracao_s*2));
  return{x:8+84*(p*p*(3-2*p)),y:78-2.4*Math.abs(Math.sin(Math.PI*passos*p)),
    rot:4.5*Math.sin(2*Math.PI*passos*p),esc:1-.06*Math.abs(Math.cos(Math.PI*passos*p)),
    braco:42*Math.sin(2*Math.PI*passos*p)};
}
function desenhar(el,q){
  const total=plano.quadros,p=total>1?q/(total-1):0,pose=poseLocal(plano.acao,p);
  el.style.left="calc("+pose.x+"% - 32px)";
  el.style.bottom="calc("+(100-pose.y)+"% - 6px)";
  el.style.transform="rotate("+pose.rot+"deg) scaleY("+pose.esc+")";
  el.querySelector(".braco.dir").style.transform="rotate("+pose.braco+"deg)";
  el.querySelector(".braco.esq").style.transform="rotate("+(-pose.braco)+"deg)";
}
function mostrar(){
  desenhar($("boneco"),quadro);
  const onion=+$("onion").value;
  $("fantasma1").style.display=onion>=1&&quadro>=1?"":"none";
  $("fantasma2").style.display=onion>=2&&quadro>=2?"":"none";
  if(quadro>=1)desenhar($("fantasma1"),quadro-1);
  if(quadro>=2)desenhar($("fantasma2"),quadro-2);
  $("visor").textContent="Q "+quadro+"/"+(plano.quadros-1);
}
function flash(){const f=$("flash");f.classList.remove("ativo");
  void f.offsetWidth;f.classList.add("ativo");}
async function planejar(){
  const corpo={titulo:"O boneco atravessa a mesa",acao:$("acao").value,
    duracao_segundos:+$("duracao").value,fps:+$("fps").value,largura:1280,altura:720,
    onion_skin:+$("onion").value,camera:"fixa",segundos_por_quadro:40};
  const r=await fetch("/api/plano",{method:"POST",
    headers:{"Content-Type":"application/json"},body:JSON.stringify(corpo)});
  const d=await r.json();
  if(d.erro){$("prancheta").textContent="ops: "+d.erro;return;}
  plano=d;quadro=0;parar();mostrar();
  $("claquete-info").textContent="cena 1 · "+d.fps+" fps · câmera "+d.camera;
  $("prancheta").innerHTML="<b>Plano de captura:</b> "+d.quadros+" quadros a "+
    d.fps+" fps ("+d.duracao_s+" s de filme) · continuidade <b>"+d.continuidade+
    "</b> (máx. "+d.deslocamento_max_pct_por_quadro+"% da tela por quadro) · "+
    "tempo de mesa estimado <b>"+d.tempo_captura_texto+"</b> a 40 s por quadro"+
    (d.avisos.length?"<br>⚠ "+d.avisos.join("; "):"")+
    "<br><i>"+d.checklist[0]+"</i>";
}
function parar(){if(timer){clearInterval(timer);timer=null;$("tocar").textContent="▶ TOCAR A CENA";}}
$("capturar").onclick=()=>{parar();flash();
  quadro=Math.min(quadro+1,plano.quadros-1);mostrar();};
$("tocar").onclick=()=>{
  if(timer){parar();return;}
  quadro=0;$("tocar").textContent="■ PARAR";
  timer=setInterval(()=>{quadro++;if(quadro>=plano.quadros){parar();quadro=plano.quadros-1;}
    mostrar();},1000/plano.fps);};
for(const id of ["acao","duracao","fps","onion"])
  $(id).addEventListener("change",()=>{
    $("d-val").textContent=$("duracao").value;$("f-val").textContent=$("fps").value;
    $("o-val").textContent=$("onion").value;planejar();});
(async()=>{plano=await (await fetch("/api/demo")).json();
  quadro=0;mostrar();
  $("prancheta").innerHTML="<b>Plano de captura:</b> "+plano.quadros+" quadros a "+
    plano.fps+" fps · continuidade <b>"+plano.continuidade+"</b> · tempo de mesa "+
    "<b>"+plano.tempo_captura_texto+"</b>. Aperte CAPTURAR QUADRO e mova o boneco um pouquinho.";})();
</script></body></html>
`
