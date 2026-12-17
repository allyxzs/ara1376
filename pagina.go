package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1376 — Folklore Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 14% -10%,#7c2d12,transparent),radial-gradient(800px 500px at 112% 112%,#7c2d12,transparent),#160a02;color:#fff7ed}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fff7ed;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fb923c,#facc15);color:#111}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#e7c9a9;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);margin-top:18px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:clamp(24px,4vw,38px);display:block;overflow-wrap:anywhere}.kpi span{color:#e7c9a9;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.item strong{font-size:19px;display:block;overflow-wrap:anywhere}.item .meta{color:#e7c9a9;display:block;margin:6px 0;overflow-wrap:anywhere}
.bar{height:11px;border-radius:99px;background:rgba(255,255,255,.15);margin-top:10px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,#fb923c,#facc15)}
.chip{display:inline-block;border:1px solid #fb923c;color:#fb923c;border-radius:999px;padding:3px 12px;font-weight:700;font-size:13px}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#fff7ed;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fb923c,#facc15);color:#111;cursor:pointer;margin-top:12px}
.note{color:#e7c9a9;font-size:14px;line-height:1.55;margin-top:16px}
.items{position:relative;margin-left:18px;padding-left:34px;border-left:3px dashed #fb923c}.item{position:relative;padding:14px 18px;margin:14px 0;border-radius:18px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14)}.item:before{content:'';position:absolute;left:-46px;top:20px;width:20px;height:20px;border-radius:50%;background:radial-gradient(circle,#fff,#fb923c);box-shadow:0 0 22px #fb923c}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1376</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><div class="kpis">
<div class="kpi"><span data-i18n="k1"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="k2"></span><b id="k-mean">–</b></div>
<div class="kpi"><span data-i18n="k3"></span><b id="k-top">–</b></div>
<div class="kpi"><span data-i18n="k4"></span><b id="k-flag">–</b></div></div></section>
<section class="card"><h2 data-i18n="hero"></h2><div class="items" id="items"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en":{"title":"Folklore Guide","subtitle":"Tell folklore stories as a guided trail — timed, age-checked, on your machine only.","hero":"Story trail","k1":"Stops","k2":"Total minutes","k3":"Climax story","k4":"Warnings","list":"Ranking","try":"Try your own data","tryhint":"Paste JSON like the example ({\"stories\":[...]}) and run it locally.","run":"Run","limits":"A local storytelling planner based on stories you provide. It does not replace community storytellers or cultural mediators; respect the origin communities and adapt tales with care.","ok":"Updated.","err":"Invalid JSON or data.","score":"score","opening":"opening","middle":"middle","climax":"climax","closing":"closing"},"pt":{"title":"Guia de Folclore","subtitle":"Conte histórias de folclore como uma trilha guiada — com tempo e idade conferidos, só na sua máquina.","hero":"Trilha de contos","k1":"Paradas","k2":"Minutos no total","k3":"História do clímax","k4":"Avisos","list":"Classificação","try":"Teste seus próprios dados","tryhint":"Cole JSON como o exemplo ({\"stories\":[...]}) e rode localmente.","run":"Executar","limits":"Planejador local de contação a partir de histórias que você fornece. Não substitui contadores de histórias das comunidades nem mediadores culturais; respeite as comunidades de origem e adapte os contos com cuidado.","ok":"Atualizado.","err":"JSON ou dados inválidos.","score":"pontos","opening":"abertura","middle":"meio","climax":"clímax","closing":"fechamento"},"es":{"title":"Guía de Folclore","subtitle":"Cuenta historias de folclore como un sendero guiado — con tiempo y edad verificados, solo en tu máquina.","hero":"Sendero de cuentos","k1":"Paradas","k2":"Minutos en total","k3":"Historia del clímax","k4":"Avisos","list":"Clasificación","try":"Prueba tus propios datos","tryhint":"Pega JSON como el ejemplo ({\"stories\":[...]}) y ejecútalo localmente.","run":"Ejecutar","limits":"Planificador local de narración a partir de historias que aportas. No sustituye a narradores de las comunidades ni a mediadores culturales; respeta a las comunidades de origen y adapta los cuentos con cuidado.","ok":"Actualizado.","err":"JSON o datos no válidos.","score":"puntos","opening":"apertura","middle":"medio","climax":"clímax","closing":"cierre"}};
let lang=localStorage.getItem("ara1376-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang],d=data;
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-mean").textContent=Number(d.mean_score).toFixed(1);
 document.getElementById("k-top").textContent=d.top;
 document.getElementById("k-flag").textContent=d.flagged;
 document.getElementById("items").innerHTML=d.items.map(i=>'<div class="item"><strong>'+i.name+'</strong><span class="meta">'+i.meta+'</span><span class="chip">'+(t[i.status]||i.status)+'</span><div class="bar"><i style="width:'+Math.min(100,Math.max(0,i.score))+'%"></i></div><span class="meta">'+t.score+' '+Number(i.score).toFixed(1)+'</span></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1376-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/route",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value="{\"audience_age\": 10, \"budget_minutes\": 60, \"stories\": [{\"title\": \"The Firefly Lantern\", \"region\": \"Atlantic Forest\", \"minutes\": 8, \"min_age\": 5, \"intensity\": 4}, {\"title\": \"Saci's Whirlwind\", \"region\": \"Southeast\", \"minutes\": 10, \"min_age\": 7, \"intensity\": 6}, {\"title\": \"The River Serpent\", \"region\": \"Amazon Basin\", \"minutes\": 14, \"min_age\": 9, \"intensity\": 9}, {\"title\": \"The Headless Mule at Midnight\", \"region\": \"Southeast\", \"minutes\": 12, \"min_age\": 12, \"intensity\": 8}, {\"title\": \"The Talking Drum\", \"region\": \"Northeast\", \"minutes\": 9, \"min_age\": 6, \"intensity\": 5}, {\"title\": \"Stars That Came Down\", \"region\": \"South\", \"minutes\": 7, \"min_age\": 5, \"intensity\": 3}]}";
apply();
</script></body></html>
`
