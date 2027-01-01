// Shared by the playground and the local desktop widget.
export function mountControls(panel, core, effects, onChange) {
  core.style.touchAction = 'none';
  core.style.cursor = 'grab';
  core.title = 'Drag to rotate';
  let drag;
  core.addEventListener('pointerdown', event => {
    if (!event.isPrimary || event.button !== 0) return;
    event.preventDefault();
    core.setPointerCapture(event.pointerId);
    core.style.cursor = 'grabbing';
    drag = {x:event.clientX, y:event.clientY, yaw:inputs[0].valueAsNumber, pitch:inputs[1].valueAsNumber};
  });
  core.addEventListener('lostpointercapture', () => {
    drag = null;
    core.style.cursor = 'grab';
  });
  core.addEventListener('pointermove',event=>{
    if (!drag || !core.hasPointerCapture(event.pointerId)) return;
    const scale = 110 / Math.max(1,core.clientWidth);
    inputs[0].value = drag.yaw + (event.clientX-drag.x)*scale;
    inputs[1].value = drag.pitch - (event.clientY-drag.y)*scale;
    inputs[0].oninput();
  });
  const defaults = () => core.getAttribute('variant') === 'tribute' ? '14 9' : '0 0';
  const choices = effects.filter(name => name !== 'normal');
  panel.innerHTML = `
    <div class="toolbar"><strong>DISPLAY PARTS</strong><button data-only>Core only</button><button data-all>Show all</button></div>
    <div class="layers parts" role="group" aria-label="Display parts"></div>
    <div class="toolbar usage"><strong>TOKEN OVERLAY</strong>
      <button data-gauge>Gauge</button><button data-reading>Percentage</button>
    </div>
    <div class="toolbar"><strong>LIGHT EFFECTS</strong><button data-clear>All off</button></div>
    <div class="layers lights"></div>
    <div class="toolbar"><label>Quality <select data-quality><option>auto</option><option>low</option><option>high</option></select></label>
      <label>FPS <select data-fps><option>60</option><option>30</option><option>15</option></select></label></div>
    <details><summary>View &amp; lighting</summary>
      <div class="presets"><button data-view="0 0">Front</button><button data-view="-32 12">Left</button><button data-view="32 12">Right</button><button data-reset>Reset</button></div>
      <div class="sliders"></div>
    </details>`;
  const names = {glass:'Glass',edges:'Edges',ring:'Ring',engraving:'Engraving',post:'Support',base:'Base'};
  const hidden = new Set((core.getAttribute('hide-parts') || '').split(' ').filter(Boolean));
  for (const [name,label] of Object.entries(names)) {
    const item = document.createElement('button');
    item.dataset.part = name;
    item.textContent = label;
    panel.querySelector('.parts').append(item);
  }
  const layers = panel.querySelector('.lights');
  const active = new Set((core.getAttribute('effect') || '').split(' '));
  for (const name of choices) {
    const button = document.createElement('button');
    button.textContent = name;
    button.dataset.effect = name;
    button.setAttribute('aria-pressed', String(active.has(name)));
    layers.append(button);
  }
  const sliders = panel.querySelector('.sliders');
  const fields = [
    ['Yaw', -55, 55, 0], ['Pitch', -40, 40, 0],
    ['Light X', -100, 100, -42], ['Light Y', -100, 100, 62], ['Intensity', 0, 300, 105]
  ];
  const inputs = fields.map(([name,min,max,initial],i) => {
    const label = document.createElement('label');
    label.innerHTML = `<span>${name}</span><input type="range" min="${min}" max="${max}" value="${initial}"><output></output>`;
    sliders.append(label);
    const input = label.querySelector('input');
    input.oninput = () => {
      const key = i < 2 ? 'view' : 'light';
      const values = i < 2 ? inputs.slice(0,2).map(x => x.value) : inputs.slice(2).map(x => x.valueAsNumber / 100);
      core.setAttribute(key,values.join(' '));
      sync();
    };
    return input;
  });
  for (const key of ['quality','fps']) {
    const select = panel.querySelector('[data-'+key+']');
    select.onchange = () => { core.setAttribute(key,select.value); sync(); };
  }
  function sync() {
    panel.querySelector('[data-quality]').value = core.getAttribute('quality') || 'auto';
    panel.querySelector('[data-fps]').value = core.getAttribute('fps') || '60';
    panel.querySelector('[data-gauge]').setAttribute('aria-pressed',String(!core.hasAttribute('no-gauge')));
    panel.querySelector('[data-reading]').setAttribute('aria-pressed',String(core.hasAttribute('show-usage')));
    const tribute = core.getAttribute('variant') === 'tribute';
    for (const button of panel.querySelectorAll('[data-part]')) {
      const key = button.dataset.part;
      button.hidden = !tribute && (key === 'post' || key === 'base' ? !core.hasAttribute('stand') : key !== 'ring');
      button.disabled = key === 'engraving' && hidden.has('ring');
      button.setAttribute('aria-pressed', String(!hidden.has(key) && !button.disabled));
    }
    const values = (core.getAttribute('view') || defaults()).split(' ').map(Number)
      .concat((core.getAttribute('light') || '-.42 .62 1.05').split(' ').map(x => Math.round(Number(x)*100)));
    inputs.forEach((input,i) => {
      input.value = values[i];
      input.nextElementSibling.textContent = values[i] + (i < 2 ? '°' : '%');
    });
    onChange();
  }
  const observer = new MutationObserver(sync);
  observer.observe(core,{attributes:true,attributeFilter:['variant','stand']});
  panel.onclick = event => {
    const button = event.target.closest('button');
    if (!button) return;
    const data = button.dataset;
    if ('gauge' in data) core.toggleAttribute('no-gauge');
    else if ('reading' in data) core.toggleAttribute('show-usage');
    else if ('part' in data || 'only' in data || 'all' in data) {
      if ('all' in data) hidden.clear();
      else if ('only' in data) Object.keys(names).forEach(key=>hidden.add(key));
      else if (!hidden.delete(data.part)) hidden.add(data.part);
      if (hidden.size) core.setAttribute('hide-parts', [...hidden].join(' '));
      else core.removeAttribute('hide-parts');
    } else if ('effect' in data || 'clear' in data) {
      if ('clear' in data) active.clear();
      else if (active.has(data.effect)) active.delete(data.effect);
      else active.add(data.effect);
      for (const item of layers.children) item.setAttribute('aria-pressed',String(active.has(item.dataset.effect)));
      core.setAttribute('effect', choices.filter(name => active.has(name)).join(' ') || 'normal');
    } else if ('view' in data) core.setAttribute('view',data.view);
    else if ('reset' in data) {
      core.removeAttribute('view');
      core.removeAttribute('light');
    }
    sync();
  };
  sync();
  return () => {
    active.clear();
    hidden.clear();
    for (const key of ['effect','hide-parts']) {
      const set = key === 'effect' ? active : hidden;
      for (const name of (core.getAttribute(key) || '').split(/[ ,]+/).filter(Boolean)) set.add(name);
    }
    for (const item of layers.children) item.setAttribute('aria-pressed',String(active.has(item.dataset.effect)));
    sync();
  };
}
