package main

import "encoding/json"

// PageHTML builds the trilingual wind-tunnel dashboard. English default,
// selector EN/PT/ES, preference in localStorage.
func PageHTML() string {
	dict, _ := json.Marshal(I18N)
	return `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1044 — Wind Energy Lab</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(1000px 500px at 80% -10%,#4c1d95,#120a24 60%);color:#efeaff;min-height:100vh}
.wrap{max-width:1080px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{margin:0;font-size:clamp(26px,4vw,42px)} .sub{color:#c4b5fd;max-width:640px}
.lang{display:flex;gap:6px}.lang button,.pill{background:#ffffff14;border:1px solid #ffffff2b;color:#efeaff;border-radius:999px;padding:8px 14px;cursor:pointer}
.lang button.on,.pill.on{background:#8b5cf6;border-color:#c4b5fd;font-weight:700}
.tunnel{position:relative;overflow:hidden;border:1px solid #ffffff24;border-radius:26px;background:linear-gradient(135deg,#ffffff17,#ffffff05);backdrop-filter:blur(14px);padding:22px;margin:18px 0}
.streak{position:absolute;height:2px;width:180px;background:linear-gradient(90deg,transparent,#c4b5fd,transparent);animation:fly 2.6s linear infinite;opacity:.7}
@keyframes fly{from{left:-200px}to{left:110%}}
.big{font-size:clamp(52px,9vw,96px);font-weight:800;line-height:1;color:#ddd6fe}.big small{font-size:22px;color:#a78bfa}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:14px}
.card{border:1px solid #ffffff22;border-radius:20px;background:#ffffff10;padding:16px}.card b{font-size:28px;display:block}
label{display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;color:#ddd6fe;margin:14px 0 6px}
input[type=range]{width:100%;accent-color:#a78bfa}.pills{display:flex;gap:8px;flex-wrap:wrap}
svg{width:100%;height:auto}.note{color:#b7a8e8;font-size:14px}button.act{background:#8b5cf6;color:white;border:0;border-radius:999px;padding:10px 18px;cursor:pointer;font-weight:700}
</style></head><body><div class="wrap">
<header><div><h1 data-i="title"></h1><p class="sub" data-i="subtitle"></p></div>
<div class="lang" role="group" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></header>

<section class="tunnel" id="tunnel">
<div class="big"><span id="power">–</span> <small>kW</small></div>
<p id="status" style="color:#f0abfc;font-weight:700"></p>
<label><span data-i="wind"></span><span id="windVal"></span></label>
<input id="wind" type="range" min="0" max="25" step="0.5" value="8.5">
<label><span data-i="blades"></span></label>
<div class="pills" id="blades"></div>
<label><span data-i="rotor"></span><span id="rotorVal"></span></label>
<input id="rotor" type="range" min="20" max="180" step="1" value="82">
<label><span data-i="rated"></span><span id="ratedVal"></span></label>
<input id="rated" type="range" min="100" max="6000" step="100" value="2000">
<label><span data-i="hours"></span><span id="hoursVal"></span></label>
<input id="hours" type="range" min="1" max="720" step="1" value="24">
</section>

<section class="card"><h2 data-i="curve"></h2><svg id="curve" viewBox="0 0 720 300" role="img"></svg></section>
<div class="grid" style="margin-top:14px">
<div class="card"><span data-i="energy"></span><b id="energy">–</b>kWh</div>
<div class="card"><span data-i="capacity"></span><b id="capacity">–</b></div>
<div class="card"><span data-i="co2"></span><b id="co2">–</b>kg</div>
</div>
<p class="note" data-i="note"></p>
<p class="note"><span data-i="local"></span> · <button class="act" id="reset" data-i="demo"></button></p>
</div><script>
const I18N=` + string(dict) + `;
let lang=localStorage.getItem('ara1044-lang')||'en'; if(!I18N[lang])lang='en';
let blades=3,last=null;
const $=id=>document.getElementById(id);
for(let i=0;i<7;i++){const s=document.createElement('div');s.className='streak';s.style.top=(8+i*13)+'%';s.style.animationDelay=(i*.37)+'s';$('tunnel').appendChild(s)}
[2,3,4,5].forEach(n=>{const b=document.createElement('button');b.className='pill';b.textContent=n;b.onclick=()=>{blades=n;run()};b.dataset.n=n;$('blades').appendChild(b)});
function applyLang(){document.documentElement.lang=lang==='pt'?'pt-BR':lang;
 document.querySelectorAll('[data-i]').forEach(e=>e.textContent=I18N[lang][e.dataset.i]);
 document.querySelectorAll('[data-lang]').forEach(b=>b.classList.toggle('on',b.dataset.lang===lang));
 localStorage.setItem('ara1044-lang',lang); if(last)render(last)}
document.querySelectorAll('[data-lang]').forEach(b=>b.onclick=()=>{lang=b.dataset.lang;applyLang()});
function fmt(n){return n.toLocaleString(lang==='en'?'en-US':lang==='pt'?'pt-BR':'es-ES',{maximumFractionDigits:1})}
function render(r){last=r;$('power').textContent=fmt(r.power_kw);
 $('status').textContent=I18N[lang]['status_'+r.status];
 $('energy').textContent=fmt(r.energy_kwh);$('capacity').textContent=(r.capacity_factor*100).toFixed(1)+'%';
 $('co2').textContent=fmt(r.co2_avoided_kg_illustrative);
 $('windVal').textContent=fmt(+$('wind').value)+' m/s';$('rotorVal').textContent=$('rotor').value+' m';
 $('ratedVal').textContent=fmt(+$('rated').value)+' kW';$('hoursVal').textContent=$('hours').value+' h';
 document.querySelectorAll('#blades .pill').forEach(b=>b.classList.toggle('on',+b.dataset.n===blades));
 const max=r.scenario.rated_kw,pts=r.curve.map(p=>(40+640*p.wind_ms/25)+','+(260-220*p.power_kw/max)).join(' ');
 const dx=40+640*r.scenario.wind_ms/25,dy=260-220*r.power_kw/max;
 $('curve').innerHTML='<polyline fill="none" stroke="#a78bfa" stroke-width="3" points="'+pts+'"/><circle cx="'+dx+'" cy="'+dy+'" r="7" fill="#f0abfc"/><text x="40" y="290" fill="#b7a8e8">0 m/s</text><text x="620" y="290" fill="#b7a8e8">25 m/s</text>'}
let timer;function run(){clearTimeout(timer);timer=setTimeout(async()=>{
 const body={wind_ms:+$('wind').value,blades,rotor_m:+$('rotor').value,rated_kw:+$('rated').value,hours:+$('hours').value,air_density:1.225};
 const r=await fetch('/api/simulate',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 render(await r.json())},60)}
['wind','rotor','rated','hours'].forEach(id=>$(id).addEventListener('input',run));
$('reset').onclick=()=>{$('wind').value=8.5;$('rotor').value=82;$('rated').value=2000;$('hours').value=24;blades=3;run()};
applyLang();run();
</script></body></html>`
}
