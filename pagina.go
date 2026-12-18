package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1740 · Badminton Footwork Planner</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:radial-gradient(1100px 600px at 85% -10%,#4ade8033,transparent),#0a0e14;color:#e8eef6}
.wrap{max-width:1120px;margin:0 auto;padding:22px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}.badge{background:#4ade80;color:#10131a;font-weight:800;border-radius:999px;padding:6px 14px}
h1{font-size:clamp(26px,4.5vw,42px);margin:0;line-height:1.05}.tag{color:#a9b8ca;margin:6px 0 0;max-width:620px}
.lang{display:flex;gap:6px}.lang button{background:rgba(255,255,255,.06);color:#e8eef6;border:1px solid rgba(255,255,255,.18);border-radius:999px;padding:7px 14px;cursor:pointer;font-weight:700}
.lang button.on{background:#4ade80;color:#10131a;border-color:#4ade80}
.grid{display:grid;gap:18px;margin-top:22px}.layout-side{grid-template-columns:minmax(260px,1fr) 1.4fr}.layout-top{grid-template-columns:1fr}.layout-columns{grid-template-columns:1fr}
@media(max-width:760px){.layout-side{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.12);border-radius:22px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.hero-svg{width:100%;height:auto;display:block}.scorecard{display:grid;grid-template-columns:repeat(9,1fr);gap:8px}
.sc-col{background:rgba(255,255,255,.06);border-top:4px solid #4ade80;border-radius:12px;padding:14px 4px;text-align:center}.sc-col span{display:block;color:#93a5bb;font-size:12px}.sc-col b{font-size:26px}
.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-top:16px}
.metric{background:linear-gradient(150deg,#4ade802e,rgba(255,255,255,.04));border:1px solid #4ade8066;border-radius:18px;padding:16px}
.metric small{color:#a9b8ca;display:block;overflow-wrap:anywhere}.metric b{font-size:clamp(26px,4vw,38px);color:#4ade80;overflow-wrap:anywhere}
button.act{background:#4ade80;color:#10131a;border:0;border-radius:999px;padding:11px 20px;font-weight:800;cursor:pointer;margin:6px 8px 6px 0}
button.ghost{background:transparent;color:#e8eef6;border:1px solid rgba(255,255,255,.3)}
textarea{width:100%;min-height:170px;background:#0d1219;color:#dbe7f5;border:1px solid rgba(255,255,255,.16);border-radius:14px;padding:12px;font-family:ui-monospace,monospace;font-size:13px}
table{width:100%;border-collapse:collapse}td,th{padding:8px 6px;border-bottom:1px solid rgba(255,255,255,.09);text-align:left;overflow-wrap:anywhere}
.bar{height:9px;background:rgba(255,255,255,.1);border-radius:99px;min-width:70px}.bar i{display:block;height:100%;background:#4ade80;border-radius:99px}
.pill{display:inline-block;border:1px solid #4ade80;color:#4ade80;border-radius:999px;padding:3px 11px;font-size:12px;font-weight:700}
.muted{color:#93a5bb}.warn{color:#ffd479}h2{margin:4px 0 12px;font-size:20px}
</style></head><body><div class="wrap">
<header><div class="brand"><span class="badge">ARA 1740</span><div><h1>Badminton Footwork Planner</h1><p class="tag" data-i="tagline"></p></div></div>
<nav class="lang" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<p><span class="pill" data-i="local"></span> <span class="muted">127.0.0.1:17400</span></p>
<div class="grid layout-top">
<section class="card"><svg viewBox="0 0 640 240" class="hero-svg wide" aria-hidden="true"><rect x="70" y="25" width="500" height="190" rx="8" fill="rgba(255,255,255,.04)" stroke="#4ade80" stroke-width="3"/><line x1="320" y1="25" x2="320" y2="215" stroke="#fff" stroke-width="3"/><line x1="70" y1="120" x2="570" y2="120" stroke="#4ade80" opacity=".45"/><circle cx="320" cy="120" r="10" fill="#fff"/><circle cx="110" cy="55" r="17" fill="#4ade80" opacity=".85"/><path d="M320 120 L110 55" stroke="#4ade80" stroke-dasharray="5 6" opacity=".6"/><circle cx="320" cy="45" r="17" fill="#4ade80" opacity=".85"/><path d="M320 120 L320 45" stroke="#4ade80" stroke-dasharray="5 6" opacity=".6"/><circle cx="530" cy="55" r="17" fill="#4ade80" opacity=".85"/><path d="M320 120 L530 55" stroke="#4ade80" stroke-dasharray="5 6" opacity=".6"/><circle cx="110" cy="185" r="17" fill="#4ade80" opacity=".85"/><path d="M320 120 L110 185" stroke="#4ade80" stroke-dasharray="5 6" opacity=".6"/><circle cx="320" cy="195" r="17" fill="#4ade80" opacity=".85"/><path d="M320 120 L320 195" stroke="#4ade80" stroke-dasharray="5 6" opacity=".6"/><circle cx="530" cy="185" r="17" fill="#4ade80" opacity=".85"/><path d="M320 120 L530 185" stroke="#4ade80" stroke-dasharray="5 6" opacity=".6"/></svg><div class="metrics">
<div class="metric"><small data-i="m1"></small><b id="v1">–</b></div>
<div class="metric"><small data-i="m2"></small><b id="v2">–</b></div>
<div class="metric"><small data-i="m3"></small><b id="v3">–</b></div></div>
<p id="headline" class="muted"></p></section>
<section class="card"><h2 data-i="input"></h2><p class="muted" data-i="inputLabel"></p>
<textarea id="inp" spellcheck="false">{
 "drills": [
  {
   "corner": "front-left",
   "sets": 4,
   "reps": 12,
   "seconds": 30,
   "rest": 20
  },
  {
   "corner": "front-right",
   "sets": 4,
   "reps": 12,
   "seconds": 30,
   "rest": 20
  },
  {
   "corner": "mid-left",
   "sets": 3,
   "reps": 14,
   "seconds": 35,
   "rest": 25
  },
  {
   "corner": "mid-right",
   "sets": 3,
   "reps": 14,
   "seconds": 35,
   "rest": 25
  },
  {
   "corner": "back-left",
   "sets": 4,
   "reps": 10,
   "seconds": 40,
   "rest": 30
  },
  {
   "corner": "back-right",
   "sets": 4,
   "reps": 10,
   "seconds": 40,
   "rest": 30
  }
 ]
}</textarea>
<div><button class="act" id="run" data-i="analyze"></button><button class="act ghost" id="demo" data-i="runDemo"></button></div>
<h2 data-i="result"></h2><h3 data-i="rows"></h3><div id="rows"></div>
<h3 data-i="warnings"></h3><ul id="warn" class="warn"></ul></section></div>
<footer class="card" style="margin-top:18px"><p data-i="privacy"></p><p class="muted" data-i="limits"></p></footer></div>
<script>
const I18N={"en": {"runDemo": "Run demo", "analyze": "Analyze my data", "input": "Your data (JSON)", "result": "Result", "rows": "Breakdown", "warnings": "Notes & warnings", "privacy": "Local & private: runs only on 127.0.0.1, no cloud, no telemetry, zero dependencies.", "limits": "Honest limits: planning aid with fixed formulas — it does not replace a coach, official rules, or medical advice. Stop and seek professional care if you feel pain.", "local": "local-first · offline demo", "tagline": "Six corners, one base: balance the footwork load.", "inputLabel": "Drills: corner, sets, reps, seconds, rest", "m1": "Work time (s)", "m2": "Corners covered", "m3": "Left/right balance"}, "pt": {"runDemo": "Rodar demo", "analyze": "Analisar meus dados", "input": "Seus dados (JSON)", "result": "Resultado", "rows": "Detalhamento", "warnings": "Notas e avisos", "privacy": "Local e privado: roda só em 127.0.0.1, sem nuvem, sem telemetria, zero dependências.", "limits": "Limites honestos: apoio de planejamento com fórmulas fixas — não substitui treinador, regras oficiais nem orientação médica. Pare e procure cuidado profissional se sentir dor.", "local": "local-first · demo offline", "tagline": "Seis cantos, uma base: equilibre a carga do footwork.", "inputLabel": "Exercícios: canto, séries, reps, segundos, descanso", "m1": "Tempo de trabalho (s)", "m2": "Cantos cobertos", "m3": "Equilíbrio esq/dir"}, "es": {"runDemo": "Ejecutar demo", "analyze": "Analizar mis datos", "input": "Tus datos (JSON)", "result": "Resultado", "rows": "Desglose", "warnings": "Notas y avisos", "privacy": "Local y privado: funciona solo en 127.0.0.1, sin nube, sin telemetría, cero dependencias.", "limits": "Límites honestos: ayuda de planificación con fórmulas fijas; no sustituye a un entrenador, las reglas oficiales ni el consejo médico. Detente y busca atención profesional si sientes dolor.", "local": "local-first · demo sin conexión", "tagline": "Seis esquinas, una base: equilibra la carga de desplazamiento.", "inputLabel": "Ejercicios: esquina, series, reps, segundos, descanso", "m1": "Tiempo de trabajo (s)", "m2": "Esquinas cubiertas", "m3": "Equilibrio izq/der"}};
let lang=localStorage.getItem("ara1740-lang")||"en"; if(!I18N[lang])lang="en";
function applyLang(l){lang=l;localStorage.setItem("ara1740-lang",l);document.documentElement.lang=l==="pt"?"pt-BR":l;
document.querySelectorAll("[data-i]").forEach(e=>{e.textContent=I18N[l][e.dataset.i]||e.textContent});
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===l));}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>applyLang(b.dataset.lang));
function render(r){document.getElementById("v1").textContent=r.metrics.m1;document.getElementById("v2").textContent=r.metrics.m2;
document.getElementById("v3").textContent=r.metrics.m3;document.getElementById("headline").textContent=r.headline;
const mx=Math.max(1,...r.rows.map(x=>Math.abs(x.value)));
document.getElementById("rows").innerHTML="<table>"+r.rows.map(x=>"<tr><td>"+x.label+"</td><td><b>"+x.value+"</b></td><td>"+(x.note||"")+"</td><td><div class='bar'><i style='width:"+Math.round(Math.abs(x.value)/mx*100)+"%'></i></div></td></tr>").join("")+"</table>";
document.getElementById("warn").innerHTML=(r.warnings||[]).map(w=>"<li>"+w+"</li>").join("");}
async function demo(){const r=await fetch("/api/demo");render(await r.json());}
document.getElementById("demo").onclick=demo;
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("inp").value});
const j=await r.json(); if(j.error){document.getElementById("warn").innerHTML="<li>"+j.error+"</li>";return;} render(j);}catch(e){document.getElementById("warn").innerHTML="<li>"+e+"</li>";}};
applyLang(lang); demo();
</script></body></html>`
