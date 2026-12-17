package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1068 — Public Transport Guardian</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#4a2a08,transparent),radial-gradient(820px 520px at 112% 112%,#3a1c04,transparent),#120b05;color:#fff3e6}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,159,67,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ffe4c7;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ff9f43,#ff7b2e);color:#2a1502}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#e8c39a;max-width:760px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:20px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,159,67,.28);border-radius:20px;padding:16px;backdrop-filter:blur(12px)}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere}.kpi span{color:#e8c39a;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.grid{display:grid;grid-template-columns:minmax(0,1.9fr) minmax(260px,1fr);gap:18px;margin-top:18px;align-items:start}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,159,67,.3);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.scroll{overflow-x:auto}
.matrix{min-width:560px}
.mrow{display:grid;grid-template-columns:minmax(150px,1.5fr) repeat(4,minmax(76px,.75fr)) minmax(104px,.9fr);gap:8px;align-items:center;padding:11px 12px;border-radius:16px;margin-top:8px}
.mhead{color:#ffcf9e;font-size:12px;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
button.mrow{width:100%;text-align:left;border:1px solid rgba(255,255,255,.1);background:rgba(255,255,255,.05);color:inherit;cursor:pointer;font:inherit}
button.mrow:hover{border-color:rgba(255,159,67,.7)}
button.mrow.sel{border-color:#ff9f43;background:rgba(255,159,67,.14);box-shadow:0 0 0 1px #ff9f43,0 10px 28px rgba(255,123,46,.18)}
.cell{display:flex;align-items:center;gap:7px;font-weight:700}
.dot{width:15px;height:15px;border-radius:50%;flex:none;box-shadow:0 0 10px currentColor}
.g{color:#22c55e;background:#22c55e}.y{color:#facc15;background:#facc15}.o{color:#ff9f43;background:#ff9f43}.r{color:#ef4444;background:#ef4444}
.lvl{border-radius:999px;padding:5px 11px;font-size:12px;font-weight:800;text-transform:uppercase;letter-spacing:.05em;text-align:center}
.lvl.low{background:rgba(34,197,94,.2);color:#86efac}.lvl.moderate{background:rgba(250,204,21,.2);color:#fde68a}
.lvl.high{background:rgba(255,159,67,.25);color:#ffcf9e}.lvl.critical{background:rgba(239,68,68,.28);color:#fca5a5}
.big{font-size:64px;font-weight:800;line-height:1;color:#ff9f43}
.plan ol{padding-left:22px;line-height:1.65}.plan li{margin:10px 0}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,159,67,.35);background:#1a0f05;color:#fff3e6;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#ff9f43,#ff7b2e);color:#2a1502;cursor:pointer;margin-top:12px}
.note{color:#d9b48c;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1068 · 127.0.0.1:10680</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis">
<div class="kpi"><span data-i18n="lines"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="meanrisk"></span><b id="k-mean">–</b></div>
<div class="kpi"><span data-i18n="highcritical"></span><b id="k-hc">–</b></div>
<div class="kpi"><span data-i18n="worst"></span><b id="k-worst">–</b></div></div>
<div class="grid">
<section class="card"><h2 data-i18n="matrix"></h2><p class="note" data-i18n="weights"></p>
<div class="scroll"><div class="matrix" id="matrix"></div></div></section>
<section class="card plan"><h2 data-i18n="plan"></h2>
<div class="big" id="p-risk">–</div>
<p><strong id="p-line">–</strong> · <span class="lvl high" id="p-level">–</span></p>
<p><span data-i18n="dominant"></span>: <strong id="p-dom">–</strong></p>
<h3 data-i18n="actions"></h3><ol id="p-actions"></ol></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="assess"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Public Transport Guardian",subtitle:"A local risk matrix for public transport lines: crowding, maintenance, safety and punctuality scores (0–10, higher = worse), with a preventive action plan per line — private and offline.",matrix:"Risk matrix by line",weights:"Overall risk = 0.30·crowding + 0.30·maintenance + 0.25·safety + 0.15·punctuality. Tap a line to see its plan.",plan:"Action plan",overall:"Overall",dominant:"Dominant factor",actions:"Preventive actions",lines:"Lines",meanrisk:"Mean risk",highcritical:"High / critical",worst:"Worst line",crowding:"Crowding",maintenance:"Maintenance",safety:"Safety",punctuality:"Punctuality",low:"low",moderate:"moderate",high:"high",critical:"critical",try:"Assess your lines",tryhint:"Paste JSON like the example ({\"lines\":[...]}) with scores from 0 to 10 and assess locally.",assess:"Assess",limits:"Honest limits: a local organizer of scores you provide. It does not replace the transport operator, official agencies or a safety inspection; in an emergency use the official channels.",ok:"Assessment updated.",err:"Invalid JSON or scores.",act_add_capacity:"Add capacity at peak hours (extra vehicles / shorter headways).",act_stagger_demand:"Stagger demand with off-peak incentives and school/work schedule agreements.",act_platform_flow:"Organize platform flow: markings, staff at doors, one-way circulation.",act_inspect_fleet:"Inspect the fleet now and pull unsafe vehicles out of service.",act_schedule_overhaul:"Schedule preventive overhaul before failures pile up.",act_spare_vehicles:"Keep spare vehicles ready to swap in without cancelling trips.",act_lighting_cctv:"Fix lighting and cameras at stations and inside vehicles.",act_staff_presence:"Increase staff/security presence at critical points and times.",act_incident_review:"Review recent incidents and publish corrective measures.",act_headway_control:"Control headways actively to avoid bunching and long gaps.",act_signal_priority:"Give vehicles signal priority at the worst intersections.",act_buffer_time:"Add buffer time at terminals to absorb delays."},
pt:{title:"Guardião de Transporte Público",subtitle:"Matriz local de riscos das linhas de transporte público: notas de lotação, manutenção, segurança e pontualidade (0–10, maior = pior), com plano de ações preventivas por linha — privado e offline.",matrix:"Matriz de riscos por linha",weights:"Risco geral = 0,30·lotação + 0,30·manutenção + 0,25·segurança + 0,15·pontualidade. Toque numa linha para ver o plano.",plan:"Plano de ações",overall:"Geral",dominant:"Fator dominante",actions:"Ações preventivas",lines:"Linhas",meanrisk:"Risco médio",highcritical:"Alto / crítico",worst:"Pior linha",crowding:"Lotação",maintenance:"Manutenção",safety:"Segurança",punctuality:"Pontualidade",low:"baixo",moderate:"moderado",high:"alto",critical:"crítico",try:"Avalie suas linhas",tryhint:"Cole JSON como o exemplo ({\"lines\":[...]}) com notas de 0 a 10 e avalie localmente.",assess:"Avaliar",limits:"Limites honestos: organizador local das notas que você fornece. Não substitui a operadora de transporte, órgãos oficiais nem inspeção de segurança; em emergência use os canais oficiais.",ok:"Avaliação atualizada.",err:"JSON ou notas inválidas.",act_add_capacity:"Aumentar a capacidade no pico (veículos extras / intervalos menores).",act_stagger_demand:"Escalonar a demanda com incentivos fora do pico e acordos de horários.",act_platform_flow:"Organizar o fluxo na plataforma: marcações, equipe nas portas, circulação em mão única.",act_inspect_fleet:"Inspecionar a frota agora e retirar veículos inseguros de circulação.",act_schedule_overhaul:"Programar revisão preventiva antes que as falhas se acumulem.",act_spare_vehicles:"Manter veículos reserva prontos para troca sem cancelar viagens.",act_lighting_cctv:"Corrigir iluminação e câmeras nas estações e dentro dos veículos.",act_staff_presence:"Aumentar presença de equipe/segurança nos pontos e horários críticos.",act_incident_review:"Revisar incidentes recentes e publicar medidas corretivas.",act_headway_control:"Controlar os intervalos ativamente para evitar comboios e buracos longos.",act_signal_priority:"Dar prioridade semafórica aos veículos nos piores cruzamentos.",act_buffer_time:"Adicionar folga de tempo nos terminais para absorver atrasos."},
es:{title:"Guardián de Transporte Público",subtitle:"Matriz local de riesgos de las líneas de transporte público: notas de ocupación, mantenimiento, seguridad y puntualidad (0–10, mayor = peor), con plan de acciones preventivas por línea — privado y sin conexión.",matrix:"Matriz de riesgos por línea",weights:"Riesgo general = 0,30·ocupación + 0,30·mantenimiento + 0,25·seguridad + 0,15·puntualidad. Toca una línea para ver su plan.",plan:"Plan de acciones",overall:"General",dominant:"Factor dominante",actions:"Acciones preventivas",lines:"Líneas",meanrisk:"Riesgo medio",highcritical:"Alto / crítico",worst:"Peor línea",crowding:"Ocupación",maintenance:"Mantenimiento",safety:"Seguridad",punctuality:"Puntualidad",low:"bajo",moderate:"moderado",high:"alto",critical:"crítico",try:"Evalúa tus líneas",tryhint:"Pega JSON como el ejemplo ({\"lines\":[...]}) con notas de 0 a 10 y evalúa localmente.",assess:"Evaluar",limits:"Límites honestos: organizador local de las notas que aportas. No sustituye al operador de transporte, a los organismos oficiales ni a una inspección de seguridad; en una emergencia usa los canales oficiales.",ok:"Evaluación actualizada.",err:"JSON o notas no válidos.",act_add_capacity:"Aumentar la capacidad en hora pico (vehículos extra / intervalos menores).",act_stagger_demand:"Escalonar la demanda con incentivos fuera de pico y acuerdos de horarios.",act_platform_flow:"Organizar el flujo en el andén: marcas, personal en puertas, circulación en un sentido.",act_inspect_fleet:"Inspeccionar la flota ahora y retirar vehículos inseguros de circulación.",act_schedule_overhaul:"Programar revisión preventiva antes de que se acumulen las fallas.",act_spare_vehicles:"Mantener vehículos de reserva listos para cambiar sin cancelar viajes.",act_lighting_cctv:"Corregir iluminación y cámaras en estaciones y dentro de los vehículos.",act_staff_presence:"Aumentar presencia de personal/seguridad en puntos y horarios críticos.",act_incident_review:"Revisar incidentes recientes y publicar medidas correctivas.",act_headway_control:"Controlar los intervalos activamente para evitar convoyes y huecos largos.",act_signal_priority:"Dar prioridad semafórica a los vehículos en los peores cruces.",act_buffer_time:"Añadir margen de tiempo en terminales para absorber retrasos."}};
let lang=localStorage.getItem("ara1068-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,selected=0;
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function dot(v){const c=v>=7.5?"r":v>=5.5?"o":v>=3?"y":"g";return '<span class="cell"><span class="dot '+c+'"></span>'+v.toFixed(1)+"</span>";}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-mean").textContent=d.mean_risk.toFixed(2);
 document.getElementById("k-hc").textContent=d.high_critical_count;
 document.getElementById("k-worst").textContent=d.worst_line;
 let html='<div class="mrow mhead"><span></span><span>'+t.crowding+'</span><span>'+t.maintenance+'</span><span>'+t.safety+'</span><span>'+t.punctuality+'</span><span>'+t.overall+'</span></div>';
 html+=d.ranking.map((r,i)=>'<button class="mrow'+(i===selected?" sel":"")+'" data-idx="'+i+'"><strong>'+esc(r.line)+'</strong>'+dot(r.crowding)+dot(r.maintenance)+dot(r.safety)+dot(r.punctuality)+'<span class="cell">'+r.risk.toFixed(2)+' <span class="lvl '+r.level+'">'+t[r.level]+'</span></span></button>').join("");
 document.getElementById("matrix").innerHTML=html;
 document.querySelectorAll("[data-idx]").forEach(b=>b.onclick=()=>{selected=+b.dataset.idx;render();});
 const r=d.ranking[Math.min(selected,d.ranking.length-1)];
 document.getElementById("p-risk").textContent=r.risk.toFixed(2);
 document.getElementById("p-line").textContent=r.line;
 const lv=document.getElementById("p-level");lv.textContent=t[r.level];lv.className="lvl "+r.level;
 document.getElementById("p-dom").textContent=t[r.dominant];
 document.getElementById("p-actions").innerHTML=r.actions.map(a=>"<li>"+esc(t["act_"+a]||a)+"</li>").join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1068-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/assess",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); selected=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({lines:[{line:"Line 5 · Airport Link",crowding:9.5,maintenance:9,safety:8.5,punctuality:9},{line:"Line 4 · University",crowding:3,maintenance:2.5,safety:2,punctuality:3.5}]},null,2);
apply();
</script></body></html>`
