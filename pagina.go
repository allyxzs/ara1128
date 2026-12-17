package main

const pagina = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1128 · Breathing Support</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 500px at 15% -10%,#c4b5fd33,transparent),radial-gradient(800px 500px at 90% 0%,#f5d0fe22,transparent),#140a24;color:#f1f5f9;min-height:100vh}
.wrap{max-width:1080px;margin:0 auto;padding:22px 18px 40px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(26px,4.5vw,42px);margin:6px 0}.slogan{color:#cbd5e1;max-width:640px;line-height:1.5}
.pill{display:inline-block;padding:6px 12px;border:1px solid #c4b5fd88;border-radius:999px;color:#f5d0fe;font-size:13px}
.langs{display:flex;gap:6px;flex-wrap:wrap}.langs button{background:#ffffff14;color:#e2e8f0;border:1px solid #ffffff33;border-radius:999px;padding:8px 14px;cursor:pointer;font-weight:700}
.langs button.on{background:#c4b5fd;color:#081018;border-color:#c4b5fd}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:16px;margin-top:18px}
.card{background:linear-gradient(160deg,#ffffff14,#ffffff08);border:1px solid #ffffff22;border-radius:22px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 40px #0008}
.big{font-size:56px;font-weight:800;color:#c4b5fd;line-height:1}label{display:block;margin:12px 0 5px;color:#cbd5e1;font-size:14px}
input,select{width:100%;padding:11px 12px;border-radius:12px;border:1px solid #ffffff2e;background:#0b1220cc;color:#f8fafc;font-size:16px}
button.act{margin-top:16px;width:100%;padding:13px;border:0;border-radius:14px;background:linear-gradient(90deg,#c4b5fd,#f5d0fe);color:#081018;font-weight:800;font-size:16px;cursor:pointer}
pre{white-space:pre-wrap;word-break:break-word;background:#02061799;border:1px solid #ffffff1f;border-radius:14px;padding:14px;line-height:1.55;min-height:90px}
.warn{border:1px solid #f59e0b88;background:#f59e0b14;border-radius:16px;padding:14px 16px;line-height:1.55;margin-top:16px;color:#fde68a}
.hero{display:flex;flex-direction:column;align-items:center;justify-content:center;min-height:300px;text-align:center;gap:12px}
@keyframes breathe{0%,100%{transform:scale(.72)}45%{transform:scale(1.08)}}
.circle{width:190px;height:190px;border-radius:50%;background:radial-gradient(circle at 35% 35%,#ecfeff,#c4b5fd 55%,#155e75);box-shadow:0 0 70px #c4b5fd99;animation:breathe 12s ease-in-out infinite}
@keyframes drift{0%{transform:translateX(-14px)}100%{transform:translateX(14px)}}
.waves{width:100%;max-width:420px;animation:drift 5s ease-in-out infinite alternate}
.bars{display:flex;align-items:flex-end;gap:8px;height:180px}.bars i{flex:1;background:linear-gradient(180deg,#f5d0fe,#c4b5fd);border-radius:8px 8px 3px 3px;display:block}
@keyframes float{0%,100%{transform:translateY(8px)}50%{transform:translateY(-14px)}}
.balloon{width:170px;height:205px;border-radius:50% 50% 48% 52%/55% 55% 45% 45%;background:radial-gradient(circle at 32% 28%,#fff,#c4b5fd 60%,#7c3aed);box-shadow:0 0 60px #c4b5fd88;animation:float 6s ease-in-out infinite;position:relative}
.balloon:after{content:'';position:absolute;left:50%;top:100%;width:2px;height:70px;background:#e9d5ff99}
.phase{font-size:24px;font-weight:800;color:#f5d0fe}.muted{color:#94a3b8}img.chart{width:100%;border-radius:14px}
</style></head><body><div class="wrap">
<header><div><span class="pill" data-i18n="local"></span><h1 data-i18n="title"></h1><p class="slogan" data-i18n="slogan"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid"><section class="card hero"><div class="balloon"></div><div class="phase" data-i18n="h4" style="margin-top:64px"></div><p class="muted"><span data-i18n="h5"></span> · <span data-i18n="h6"></span></p></section>
<section class="card"><h2 data-i18n="demo"></h2><div class="big" id="big">—</div><p class="muted" data-i18n="big"></p><pre id="demo">…</pre></section>
<section class="card"><label data-i18n="f1"></label><input id="start" type="number" value="9" min="0" max="23">
<label data-i18n="f2"></label><input id="end" type="number" value="17" min="1" max="24">
<label data-i18n="f3"></label><input id="every" type="number" value="60" min="15" max="240">
<label data-i18n="f4"></label><input id="len" type="number" value="3" min="1" max="30">
<button class="act" id="go" data-i18n="submit"></button><h3 data-i18n="result"></h3><pre id="out">—</pre></section>
<section class="card"><h2 data-i18n="chart"></h2><img class="chart" src="/assets/grafico.svg" alt="chart"><p class="muted" data-i18n="privacy"></p></section></div>
<div class="warn" data-i18n="disclaimer"></div></div>
<script>
const I18N={"en": {"title": "ARA 1128 · Breathing Support", "slogan": "A soft lavender balloon that schedules practical breathing breaks through your day — locally.", "local": "Local & private · 127.0.0.1 only · no account, no telemetry", "demo": "Deterministic demo", "result": "Result", "loading": "Computing locally…", "error": "Please check the values and try again.", "disclaimer": "Honest limits: this is a local routine/guide/diary/support tool, not medical advice, diagnosis or treatment, and it does not measure lung function. If you have shortness of breath, chest pain, lips turning blue, fainting or symptoms that are worsening, seek urgent medical care / emergency services immediately. Follow your clinician's plan for asthma, COPD or any breathing condition.", "big": "Demo headline", "chart": "Chart", "privacy": "Your data never leaves this machine.", "lang": "Language", "f1": "Start hour", "f2": "End hour", "f3": "Break every (min)", "f4": "Break length (min)", "f5": "Plan my pauses", "submit": "Pauses", "h1": "Total pause time", "h2": "Breaths per pause", "h3": "Next pause", "h4": "Breathe slowly", "h5": "Sit tall", "h6": "Relax shoulders"}, "pt": {"title": "ARA 1128 · Apoio de Respiração", "slogan": "Um balão suave lavanda que agenda pausas respiratórias práticas ao longo do seu dia — localmente.", "local": "Local e privado · só 127.0.0.1 · sem conta, sem telemetria", "demo": "Demonstração determinística", "result": "Resultado", "loading": "Calculando localmente…", "error": "Confira os valores e tente de novo.", "disclaimer": "Limites honestos: esta é uma ferramenta local de rotina/guia/diário/apoio, não é aconselhamento médico, diagnóstico nem tratamento, e não mede a função pulmonar. Se houver falta de ar, dor no peito, lábios arroxeados, desmaio ou sintomas piorando, procure atendimento médico urgente / emergência imediatamente. Siga o plano do seu médico para asma, DPOC ou qualquer condição respiratória.", "big": "Destaque da demo", "chart": "Gráfico", "privacy": "Seus dados nunca saem desta máquina.", "lang": "Idioma", "f1": "Hora inicial", "f2": "Hora final", "f3": "Pausa a cada (min)", "f4": "Duração da pausa (min)", "f5": "Planejar minhas pausas", "submit": "Pausas", "h1": "Tempo total de pausa", "h2": "Respirações por pausa", "h3": "Próxima pausa", "h4": "Respire devagar", "h5": "Sente-se ereto", "h6": "Relaxe os ombros"}, "es": {"title": "ARA 1128 · Apoyo de Respiración", "slogan": "Un globo suave lavanda que programa pausas respiratorias prácticas durante tu día — localmente.", "local": "Local y privado · solo 127.0.0.1 · sin cuenta, sin telemetría", "demo": "Demostración determinista", "result": "Resultado", "loading": "Calculando localmente…", "error": "Revisa los valores e inténtalo de nuevo.", "disclaimer": "Límites honestos: es una herramienta local de rutina/guía/diario/apoyo, no es consejo médico, diagnóstico ni tratamiento, y no mide la función pulmonar. Si hay falta de aire, dolor en el pecho, labios azulados, desmayo o síntomas que empeoran, busca atención médica urgente / emergencias de inmediato. Sigue el plan de tu médico para asma, EPOC o cualquier condición respiratoria.", "big": "Destacado de la demo", "chart": "Gráfico", "privacy": "Tus datos nunca salen de esta máquina.", "lang": "Idioma", "f1": "Hora inicial", "f2": "Hora final", "f3": "Pausa cada (min)", "f4": "Duración de la pausa (min)", "f5": "Planificar mis pausas", "submit": "Pausas", "h1": "Tiempo total de pausa", "h2": "Respiraciones por pausa", "h3": "Próxima pausa", "h4": "Respira despacio", "h5": "Siéntate erguido", "h6": "Relaja los hombros"}};let lang=localStorage.getItem('ara1128-lang')||'en';if(!I18N[lang])lang='en';
function t(k){return I18N[lang][k]||k}
function apply(){document.documentElement.lang=lang==='pt'?'pt-BR':lang;document.querySelectorAll('[data-i18n]').forEach(e=>e.textContent=t(e.dataset.i18n));
document.querySelectorAll('[data-lang]').forEach(b=>b.classList.toggle('on',b.dataset.lang===lang));localStorage.setItem('ara1128-lang',lang);if(window.onLang)onLang();}
document.querySelectorAll('[data-lang]').forEach(b=>b.onclick=()=>{lang=b.dataset.lang;apply();loadDemo();});
async function loadDemo(){try{const r=await fetch('/api/demo?lang='+lang);const j=await r.json();document.getElementById('big').textContent=j.headline;document.getElementById('demo').textContent=JSON.stringify(j,null,2);}catch(e){document.getElementById('demo').textContent=t('error');}}
async function post(path,body){const out=document.getElementById('out');out.textContent=t('loading');try{const r=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});const j=await r.json();out.textContent=JSON.stringify(j,null,2);return j;}catch(e){out.textContent=t('error');}}
document.getElementById('go').onclick=()=>post('/api/support',{startHour:+start.value,endHour:+end.value,everyMinutes:+every.value,breakMinutes:+len.value,pattern:[4,2,6],environment:{window:true,water:true,chair:true,quiet:false}});
apply();loadDemo();
</script></body></html>`
