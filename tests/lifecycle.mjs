import assert from 'node:assert/strict';
import {chromium} from 'playwright';
const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
  const page=await browser.newPage({reducedMotion:'reduce'});
  const url=process.env.URL||'http://127.0.0.1:18767/';
  await page.goto(new URL('/healthz',url).href);
  const report=await page.evaluate(async()=>{
    const {createReactor,defineReactor}=await import('/arc-reactor.js');
    defineReactor();defineReactor();
    const host=document.createElement('div');
    host.style.cssText='width:32px;height:32px';
    document.body.append(host);
    const live=new Set();
    for(const key of ['ResizeObserver','IntersectionObserver']){
      window[key]=class extends window[key]{
        observe(target){live.add(this);super.observe(target)}
        disconnect(){live.delete(this);super.disconnect()}
      };
    }
    let count=0;
    for(let i=0;i<100;i++){
      const r=createReactor(host,{static:true,quality:'low'});
      const canvas=host.querySelector('canvas');
      if(canvas.getContext('webgl')&&!host.querySelector('img'))count++;
      r.destroy();r.destroy();
      if(host.firstChild||live.size)throw Error('leak');
      await new Promise(resolve=>setTimeout(resolve,10));
    }
    const el=document.createElement('arc-reactor');
    el.setAttribute('variant','delta');
    host.append(el);
    el.remove();
    host.append(el);
    const remounted=el.shadowRoot.querySelectorAll('canvas').length;
    el.remove();
    return {count,observers:live.size,remounted};
  });
  console.log(report);
  assert.deepEqual(report,{count:100,observers:0,remounted:1});
}finally{await browser.close()}
