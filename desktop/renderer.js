import {mountControls} from './controls.js';
import {defineReactor,states,effects} from './arc-reactor.js';
defineReactor();
const core=document.querySelector('arc-reactor');
const $=id=>document.getElementById(id);
for (const [id,values] of Object.entries({variant:['tribute','classic','delta','hex','halo','nova'],state:['default',...states.filter(s=>s!=='default')]})) {
  const field=$(id);
  for (const value of values) field.add(new Option(value,value));
  if (values.includes(localStorage[id])) field.value=localStorage[id];
  field.onchange=()=>{
    core.setAttribute(id,field.value);
    localStorage[id]=field.value;
    document.body.classList.toggle('case',core.getAttribute('variant')==='tribute');
    $('stand').hidden=document.body.classList.contains('case');
  };
  field.onchange();
}
for(const [id,key] of [['pause','static'],['stand','stand']]){
  const button=$(id);
  function apply(on){
    core.toggleAttribute(key,on);
    button.setAttribute('aria-pressed',String(on));
    if(id==='pause')button.textContent=on?'▶':'Ⅱ';
    localStorage[key]=String(on);
  }
  button.onclick=()=>apply(!core.hasAttribute(key));
  apply(localStorage[key]==='true');
}
$('menu').onclick=()=>window.widget.controls();
$('quit').onclick=()=>window.widget.quit();
const budget=document.querySelector('input');
budget.value=localStorage.limit||'100000';
let used=null;
function meter(){
  const limit=budget.valueAsNumber;
  if(!Number.isSafeInteger(limit)||limit<1){
    core.setUsage(null);
    document.querySelector('main > output').textContent='Invalid budget';
    return;
  }
  localStorage.limit=String(limit);
  core.setUsage(used===-1?null:used,limit);
  document.querySelector('main > output').textContent=used===-1?'Usage unavailable':'';
}
budget.oninput=meter;
window.widget.onCount(n=>{used=n;meter();});

const panel = $('visuals');
core.toggleAttribute('no-gauge',localStorage.gauge !== 'on');
core.toggleAttribute('show-usage',localStorage.percentage === 'on');
for (const key of ['quality','fps','effect','view','light','hide-parts']) {
  const value = localStorage[key] ?? (key === 'effect' ? 'crackle' : null);
  if (value) core.setAttribute(key,value);
}
mountControls(panel,core,effects,()=>{
  localStorage.gauge = core.hasAttribute('no-gauge') ? 'off' : 'on';
  localStorage.percentage = core.hasAttribute('show-usage') ? 'on' : 'off';
  for (const key of ['quality','fps','effect','view','light','hide-parts']) {
    if (core.hasAttribute(key)) localStorage[key]=core.getAttribute(key);
    else localStorage.removeItem(key);
  }
});
$('fx').onclick=()=>{
  panel.hidden=!panel.hidden;
  $('fx').setAttribute('aria-pressed',String(!panel.hidden));
};
document.addEventListener('keydown',e=>{
  if(e.key==='Escape' && !panel.hidden) $('fx').click();
});
