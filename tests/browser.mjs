import {previewPage} from './preview-page.mjs';
import {createServer} from 'node:http';
import {chromium,firefox,webkit} from 'playwright';
import assert from 'node:assert/strict';
import {mkdir,writeFile,readFile} from 'node:fs/promises';
const engine=process.env.ENGINE||'chromium';
const browser=await ({chromium,firefox,webkit})[engine].launch(engine==='chromium'?{args:['--enable-unsafe-swiftshader']}: {});
const url=process.env.URL||'http://127.0.0.1:18767/';
const errors=[];
try {
  const page=await previewPage(browser);
  page.on('pageerror',e=>{errors.push(e.message);console.error(e.message)});
  page.on('request',req=>assert(![req.url(),req.postData()].join('').includes('SENSITIVE_FIXTURE')));
  page.on('console',msg=>assert(!msg.text().includes('SENSITIVE_FIXTURE')));
  await page.goto(url);

  await page.waitForSelector('[data-fps]');
  await page.setInputFiles('#file',{name:'count.json',mimeType:'application/json',buffer:Buffer.from('{"total_tokens":42,"secret":"SENSITIVE_FIXTURE"}')});
  await page.waitForFunction(()=>document.querySelector('arc-reactor').getAttribute('tokens')==='42');
  await page.setInputFiles('#file',{name:'broken.json',mimeType:'application/json',buffer:Buffer.from('{')});
  await page.waitForFunction(()=>!document.querySelector('arc-reactor').hasAttribute('tokens'));
  const claude=JSON.stringify({type:'assistant',message:{id:'SENSITIVE_FIXTURE',usage:{input_tokens:5,output_tokens:4}}});
  await page.setInputFiles('#file',{name:'claude.jsonl',mimeType:'text/plain',buffer:Buffer.from(claude+'\n'+claude)});
  await page.waitForFunction(()=>document.querySelector('arc-reactor').getAttribute('tokens')==='9');
  const snapshot=JSON.stringify({payload:{type:'token_count',info:{last_token_usage:{total_tokens:17},total_token_usage:{total_tokens:54}}}});
  await page.setInputFiles('#file',{name:'usage.jsonl',mimeType:'text/plain',buffer:Buffer.from(' '.repeat(4194305)+'\n'+snapshot+'\n{')});
  await page.waitForFunction(()=>document.querySelector('arc-reactor').getAttribute('tokens')==='54');
  await page.check('#turn');
  await page.waitForFunction(()=>document.querySelector('arc-reactor').getAttribute('tokens')==='17');
  await page.uncheck('#turn');
  await page.waitForFunction(()=>document.querySelector('arc-reactor').getAttribute('tokens')==='54');
  assert(!await page.evaluate(()=>JSON.stringify([localStorage,sessionStorage,document.body.innerText]).includes('SENSITIVE_FIXTURE')));
  await page.setInputFiles('#presetFile',{name:'x.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify({version:1,attributes:{variant:'nova',fps:'30',state:'success',view:'3 4'}}))});
  await page.getByText('Preset applied').waitFor();
  const code=await page.locator('main pre code').first().textContent();
  assert(code.includes('fps="30"') && !code.includes('tokens='));
  const copy=await previewPage(browser);
  await copy.setViewportSize({width:200,height:480});
  const server=createServer((req,res)=>{res.setHeader('Content-Type','text/html');res.end(code)});
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
  try { await copy.goto('http://127.0.0.1:'+server.address().port+'/'); }
  finally {server.close();}
  await copy.waitForSelector('arc-reactor canvas:visible,arc-reactor img:visible',{timeout:45000});
  assert.equal(await copy.locator('arc-reactor').getAttribute('variant'),'nova');
  for (const gauge of [false,true]) for(const percentage of [false,true]) {
    for (const [selector,on] of [['[data-gauge]',gauge],['[data-reading]',percentage]]) {
      const button=page.locator(selector);
      if((await button.getAttribute('aria-pressed'))!==String(on))await button.click();
    }
    const snippet=await page.locator('main pre code').first().textContent();
    await copy.evaluate(html=>{
      const template=document.createElement('template');
      template.innerHTML=html;
      document.body.replaceChildren(template.content.querySelector('arc-reactor'));
    },snippet);
    const actual=await copy.locator('arc-reactor').evaluate(el=>[
      el.hasAttribute('tokens')&&!el.hasAttribute('no-gauge'),!!el.shadowRoot.querySelector('output').textContent,
      el.getAttribute('tokens')]);
    assert.deepEqual(actual,[gauge,percentage,gauge||percentage?'54':null]);
  }
  await copy.close();
  await page.setViewportSize({width:375,height:780});
  await page.locator('arc-reactor').evaluate(el=>el.style.width='100%');
  assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
  await page.locator('arc-reactor').evaluate(el=>el.style.removeProperty('width'));
  await page.setViewportSize({width:1200,height:900});
  const mode=await page.evaluate(async()=>{
    const el=document.querySelector('arc-reactor');
    el.setUsage(42,100);el.toggleAttribute('show-usage',true);
    for (const bad of ['', '-1','0']) {
      el.setAttribute('limit',bad);
      if (el.shadowRoot.querySelector('output').textContent) throw Error('stale');
    }
    for (const key of ['variant','hide-parts','effect','light','fps','quality']) {
      el.setAttribute(key,'invalid');
      if(el.hasAttribute(key))throw Error('invalid '+key);
    }
    const output=el.shadowRoot.querySelector('output');
    if(output.textContent) throw Error('stale');
    el.setAttribute('limit','100');
    if(output.textContent!=='42.0% USED') throw Error('recovery');
    const {createReactor}=await import('/arc-reactor.js');
    const box=document.createElement('div');
    box.style.cssText='width:64px;height:64px';
    document.body.append(box);
    const native=HTMLCanvasElement.prototype.getContext;
    HTMLCanvasElement.prototype.getContext=()=>null;
    for(let i=0;i<100;i++){
      const r=createReactor(box);
      if(!box.querySelector('img')) throw Error('missing fallback');
      r.destroy();r.destroy();
      if(box.children.length)throw Error('cleanup');
    }
    HTMLCanvasElement.prototype.getContext=native;
    const list=Array.from({length:3},()=>createReactor(box,{static:true}));
    list[1].setState('success');
    list[0].setVariant('delta');
    list[2].setLight([-1,1,3]);
    list[1].destroy();
    if(box.children.length!==2)throw Error('isolation');
    list.forEach(r=>r.destroy());
    box.remove();
    el.removeAttribute('show-usage');
    el.setAttribute('no-gauge','');
    el.setAttribute('fps','30');
    el.setAttribute('static','');
    el.style.cssText='width:280px;height:280px';
    return el.shadowRoot.querySelector('img')?'svg':'webgl';
  });
  console.log(engine,mode);
  if(engine==='chromium'){
    assert.equal(mode,'webgl');
    await page.evaluate(async()=>{
      const canvas=document.querySelector('arc-reactor').shadowRoot.querySelector('canvas');
      const ext=canvas.getContext('webgl').getExtension('WEBGL_lose_context');
      if(!ext)return;
      const event=name=>new Promise(resolve=>canvas.addEventListener(name,resolve,{once:true}));
      let lost=event('webglcontextlost');ext.loseContext();await lost;
      if(!canvas.getRootNode().querySelector('img'))throw Error('lost');
      await new Promise(r=>setTimeout(r,100));
      let restored=event('webglcontextrestored');ext.restoreContext();await restored;
      if(canvas.getRootNode().querySelector('img'))throw Error('restore');
    });
    await page.addStyleTag({content:'figure small,figcaption{visibility:hidden}'});
    await mkdir('tests/baseline',{recursive:true});
    async function snapshot(el,name){
      await page.waitForTimeout(180);
      const png=await el.screenshot();
      const file='tests/baseline/'+name+'.png';
      if(process.env.UPDATE)await writeFile(file,png);
      else {
        const expected=await readFile(file);
        if(png.equals(expected))return;
        // Compare pixels, not PNG encoders. Allow sparse subpixel rasterization differences.
        const diff=await page.evaluate(async urls=>{
          const [a,b]=await Promise.all(urls.map(async url=>{
            const im=new Image();
            im.src=url;
            await im.decode();
            const canvas=document.createElement('canvas');
            canvas.width=im.width;
            canvas.height=im.height;
            const ctx=canvas.getContext('2d');
            ctx.drawImage(im,0,0);
            return ctx.getImageData(0,0,im.width,im.height);
          }));
          if(a.width!==b.width||a.height!==b.height)throw Error('Snapshot size changed');
          let sum=0,outliers=0;
          for(let i=0;i<a.data.length;i++){
            const delta=Math.abs(a.data[i]-b.data[i]);
            sum+=delta;
            if(delta>12)outliers++;
          }
          return {mean:sum/a.data.length,outliers:outliers/a.data.length};
        },[expected,png].map(buf=>'data:image/png;base64,'+buf.toString('base64')));
        assert(diff.mean<0.75 && diff.outliers<0.005,file+' '+JSON.stringify(diff));
      }
    }
    for(const variant of ['classic','tribute','delta','hex','nova','halo'])for(const angle of [0,30]){
      const el=page.locator('arc-reactor');
      await el.evaluate((e,[v,a])=>{e.setAttribute('variant',v);e.setAttribute('view',a+' 0')},[variant,angle]);
      await snapshot(el,variant+'-'+angle);
    }
    const el=page.locator('arc-reactor');
    for(const used of [0,50,100]){
      await el.evaluate((e,n)=>{
        e.removeAttribute('no-gauge');
        e.setUsage(n,100);
        e.toggleAttribute('transparent',true);
        e.setAttribute('variant','classic');
        e.setAttribute('state',n===100?'warning':'default');
        e.style.background=n===50?'white':'black';
        e.setAttribute('light',n===50?'-1 1 3':'1 -1 0');
      },used);
      await snapshot(el,'meter-'+used);
    }
    await el.evaluate(async e=>{
      const {effects}=await import('/arc-reactor.js');
      e.setAttribute('effect',effects.slice(1).join(' '));
      e.setAttribute('variant','tribute');
      e.style.width=e.style.height='240px';
    });
    await snapshot(el,'all-effects');
  }
  assert.deepEqual(errors,[]);
}finally{await browser.close()}
