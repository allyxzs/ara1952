package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const page = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Food Truck Menu Planner · ara1952</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 520px at 85% -10%,#4ade8030,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}.num{font-weight:800;color:#4ade80;font-size:15px;letter-spacing:.14em}
h1{margin:2px 0;font-size:clamp(24px,4vw,38px);line-height:1.08}.tag{color:#9fb0c7;max-width:640px}
.langs{display:flex;gap:6px;background:#16202fcc;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;font-weight:700;padding:7px 14px;border-radius:999px;cursor:pointer}
.langs button.on{background:#4ade80;color:#10131a}
main{padding:16px clamp(16px,4vw,44px) 44px;display:grid;gap:18px}
.card{background:linear-gradient(160deg,#1a2740cc,#121b2bcc);border:1px solid #26344c;border-radius:22px;padding:20px;backdrop-filter:blur(8px)}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.stat b{display:block;font-size:clamp(26px,4vw,40px);color:#4ade80;line-height:1.05;overflow-wrap:anywhere}
.stat span{color:#9fb0c7;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
label{display:grid;gap:6px;color:#c6d2e4;font-size:14px;font-weight:600}
input,select,textarea{background:#0e1626;border:1px solid #2b3c5c;color:#e8edf5;border-radius:12px;padding:11px 12px;font:inherit;width:100%}
form{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px;align-items:end}
.go{background:#4ade80;color:#10131a;border:0;border-radius:999px;padding:13px 26px;font-weight:800;font-size:16px;cursor:pointer}
table{width:100%;border-collapse:collapse;font-size:15px}th,td{text-align:left;padding:9px 8px;border-bottom:1px solid #22314e;overflow-wrap:anywhere}
th{color:#9fb0c7;font-size:12px;text-transform:uppercase;letter-spacing:.07em}
.pill{display:inline-block;border:1px solid #4ade80;color:#4ade80;border-radius:999px;padding:2px 10px;font-size:13px;font-weight:700}
.warn{border-left:4px solid #4ade80;padding:8px 12px;color:#f3d9b0;background:#f59e0b14;border-radius:0 12px 12px 0}
h2{margin:0 0 14px;font-size:20px}.mut{color:#9fb0c7}

.window{border:3px solid #4ade80;border-radius:28px;position:relative;background:linear-gradient(180deg,#12241acc,#0e1a24cc)}
.window:before{content:"";position:absolute;top:-3px;left:24px;right:24px;height:26px;border-radius:0 0 14px 14px;background:repeating-linear-gradient(90deg,#4ade80 0 44px,#f0f4f8 44px 88px)}
.ticket{font-family:ui-monospace,monospace;background:#f4f1e6;color:#22251f;border-radius:6px;padding:14px 18px;max-width:340px;transform:rotate(-1.2deg)}
.ticket b{color:#15803d}

</style></head><body>
<header><div class="brand"><div><div class="num">ARA 1952 · 19XX</div><h1>Food Truck Menu Planner</h1>
<div class="tag" data-i18n="tagline"></div></div></div>
<nav class="langs" aria-label="language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main>
<section class="card window"><div style="height:30px"></div>
<div class="ticket">ORDER #1952<br>1× smash burger · 1× lemonade<br><b>prep load checked ✓</b></div></section>
<script>function collect(){let items=[];try{items=JSON.parse(document.getElementById("items").value);}catch(e){}
return{items:items,capacity_min:+document.getElementById("capacity").value,
target_food_cost_pct:+document.getElementById("target").value};}</script>
<section class="card"><h2 data-i18n="formTitle"></h2>
<form id="f"><label><span data-i18n="capacity"></span><input id="capacity" type="number" min="30" max="1440" value="300"></label>
<label><span data-i18n="target"></span><input id="target" type="number" min="5" max="80" value="30"></label>
<label style="grid-column:1/-1"><span data-i18n="itemsJson"></span>
<textarea id="items" rows="9" spellcheck="false">[
 {
  "name": "Smash burger",
  "price": 28,
  "cost": 9.5,
  "prep_min": 6,
  "expected_sales": 60
 },
 {
  "name": "Coxinha (2 pc)",
  "price": 14,
  "cost": 3.2,
  "prep_min": 3,
  "expected_sales": 80
 },
 {
  "name": "A\u00e7a\u00ed bowl",
  "price": 22,
  "cost": 8.8,
  "prep_min": 4,
  "expected_sales": 45
 },
 {
  "name": "Loaded fries",
  "price": 24,
  "cost": 10.5,
  "prep_min": 8,
  "expected_sales": 35
 },
 {
  "name": "Lemonade 500ml",
  "price": 10,
  "cost": 1.8,
  "prep_min": 2,
  "expected_sales": 70
 }
]</textarea></label><button class="go" type="submit" data-i18n="submit"></button></form></section>
<section class="card"><h2 data-i18n="resultTitle"></h2><div id="out" class="mut">…</div></section>
</main>
<script>
const I18N={"en": {"tagline": "Menu costing and prep planning for the truck window: margins, food-cost % and prep load.", "formTitle": "Cost your menu", "submit": "Calculate", "resultTitle": "Service window numbers", "capacity": "Prep capacity (min)", "target": "Target food cost %", "itemsJson": "Items (JSON: name, price, cost, prep_min per batch, batch_size, expected_sales)", "revenue": "Revenue (est.)", "gross": "Gross profit (est.)", "foodCost": "Food cost %", "prepLoad": "Prep load %", "best": "Best contributor", "item": "Item", "price": "Price", "cost": "Cost", "margin": "Margin", "fc": "Food cost %", "sales": "Sales", "contribution": "Contribution", "prep": "Prep (min)", "suggested": "Suggested price", "losing_money": "losing money", "food_cost_high": "food cost high", "prep_bottleneck": "prep bottleneck", "prep_over_capacity": "Prep exceeds capacity — simplify, batch or add hands before service.", "prep_near_capacity": "Prep is near capacity — a rush will hurt; pre-batch what you can.", "menu_food_cost_above_target": "Menu food cost is above target — check suggested prices.", "error": "Check the inputs (valid JSON items) and try again."}, "pt": {"tagline": "Custos de cardápio e planejamento de pré-preparo para a janela do truck: margens, % de custo e carga de preparo.", "formTitle": "Calcule seu cardápio", "submit": "Calcular", "resultTitle": "Números da janela de serviço", "capacity": "Capacidade de preparo (min)", "target": "Meta de custo de ingredientes %", "itemsJson": "Itens (JSON: name, price, cost, prep_min per batch, batch_size, expected_sales)", "revenue": "Receita (est.)", "gross": "Lucro bruto (est.)", "foodCost": "Custo de ingredientes %", "prepLoad": "Carga de preparo %", "best": "Maior contribuidor", "item": "Item", "price": "Preço", "cost": "Custo", "margin": "Margem", "fc": "Custo %", "sales": "Vendas", "contribution": "Contribuição", "prep": "Preparo (min)", "suggested": "Preço sugerido", "losing_money": "dando prejuízo", "food_cost_high": "custo alto", "prep_bottleneck": "gargalo de preparo", "prep_over_capacity": "O preparo passa da capacidade — simplifique, faça lotes ou chame ajuda antes do serviço.", "prep_near_capacity": "Preparo perto da capacidade — o pico vai apertar; adiante o que der.", "menu_food_cost_above_target": "Custo do cardápio acima da meta — veja os preços sugeridos.", "error": "Confira os valores (itens em JSON válido) e tente de novo."}, "es": {"tagline": "Costos de menú y planificación de preparación para la ventana del truck: márgenes, % de costo y carga de preparación.", "formTitle": "Calcula tu menú", "submit": "Calcular", "resultTitle": "Números de la ventana de servicio", "capacity": "Capacidad de preparación (min)", "target": "Meta de costo de ingredientes %", "itemsJson": "Ítems (JSON: name, price, cost, prep_min per batch, batch_size, expected_sales)", "revenue": "Ingresos (est.)", "gross": "Ganancia bruta (est.)", "foodCost": "Costo de ingredientes %", "prepLoad": "Carga de preparación %", "best": "Mayor contribuyente", "item": "Ítem", "price": "Precio", "cost": "Costo", "margin": "Margen", "fc": "Costo %", "sales": "Ventas", "contribution": "Contribución", "prep": "Preparación (min)", "suggested": "Precio sugerido", "losing_money": "perdiendo dinero", "food_cost_high": "costo alto", "prep_bottleneck": "cuello de botella", "prep_over_capacity": "La preparación supera la capacidad: simplifica, haz lotes o suma manos antes del servicio.", "prep_near_capacity": "Preparación cerca de la capacidad: la hora pico apretará; adelanta lo que puedas.", "menu_food_cost_above_target": "El costo del menú supera la meta: revisa los precios sugeridos.", "error": "Revisa los valores (ítems en JSON válido) e inténtalo de nuevo."}};
let lang=localStorage.getItem("ara1952-lang")||"en"; if(!I18N[lang])lang="en";
let last=null;
const t=k=>(I18N[lang]&&I18N[lang][k])||I18N.en[k]||k;
const esc=s=>String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t(e.dataset.i18n));
  document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
  if(last)render(last);
}
document.querySelectorAll(".langs button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1952-lang",lang);applyLang();});
function render(r){ 
  const out=document.getElementById("out");
  if(r.error){out.innerHTML='<p class="warn">'+esc(t("error"))+'</p>';return;}
  out.innerHTML='<div class="grid">'
    +'<div class="stat"><b>'+r.revenue+'</b><span>'+esc(t("revenue"))+'</span></div>'
    +'<div class="stat"><b>'+r.gross_profit+'</b><span>'+esc(t("gross"))+'</span></div>'
    +'<div class="stat"><b>'+r.food_cost_pct+'%</b><span>'+esc(t("foodCost"))+'</span></div>'
    +'<div class="stat"><b>'+r.prep_load_pct+'%</b><span>'+esc(t("prepLoad"))+'</span></div></div>'
    +'<p>'+esc(t("best"))+': <span class="pill">'+esc(r.best_item)+'</span></p>'
    +'<table><tr><th>'+esc(t("item"))+'</th><th>'+esc(t("price"))+'</th><th>'+esc(t("cost"))+'</th><th>'
    +esc(t("margin"))+'</th><th>'+esc(t("fc"))+'</th><th>'+esc(t("sales"))+'</th><th>'
    +esc(t("contribution"))+'</th><th>'+esc(t("prep"))+'</th><th>'+esc(t("suggested"))+'</th></tr>'
    +r.items.map(i=>'<tr><td><b>'+esc(i.name)+'</b> '+i.flags.map(f=>'<span class="pill">'+esc(t(f))+'</span>').join(" ")
      +'</td><td>'+i.price+'</td><td>'+i.cost+'</td><td><b>'+i.margin+'</b></td><td>'+i.food_cost_pct+'%</td><td>'
      +i.expected_sales+'</td><td>'+i.contribution_total+'</td><td>'+i.prep_total_min+'</td><td>'
      +i.suggested_price+'</td></tr>').join("")+'</table>'
    +r.warnings.map(w=>'<p class="warn">'+esc(t(w))+'</p>').join("");
 }
async function load(){ const r=await fetch("/api/demo"); last=await r.json(); applyLang(); }
document.getElementById("f").addEventListener("submit",async e=>{
  e.preventDefault();
  const body=collect();
  const r=await fetch("/api/menu",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
  last=await r.json(); render(last);
});
load();
</script></body></html>
`
