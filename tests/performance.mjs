import {chromium} from 'playwright';
const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
  const url=process.env.URL||'http://127.0.0.1:18767/';
  for(const dpr of (process.env.MATRIX?[1,2]:[1])){
    const page=await browser.newPage({deviceScaleFactor:dpr,viewport:{width:2200,height:900}});
    await page.goto(new URL('/healthz',url).href);
    for(const size of (process.env.MATRIX?[360,720]:[360]))for(const count of (process.env.MATRIX?[1,3]:[1])){
      const result=await page.evaluate(async({size,count,seconds})=>{
        const {createReactor}=await import('/arc-reactor.js');
        document.body.replaceChildren();
        document.body.style.display='flex';
        const renders=[];
        const proto=WebGLRenderingContext.prototype;
        const draw=proto.drawArrays;
        proto.drawArrays=function(...args){
          if(this.canvas===document.querySelector('canvas'))renders.push(performance.now());
          return draw.apply(this,args);
        };
        const list=Array.from({length:count},()=>{
          const host=document.createElement('div');
          host.style.cssText='width:'+size+'px;height:'+size+'px';
          document.body.append(host);
          return createReactor(host);
        });
        await new Promise(r=>setTimeout(r,2000));
        renders.length=0;
        const samples=[];
        const start=performance.now();
        const sample=setInterval(()=>samples.push({
          elapsed:Math.round((performance.now()-start)/1000),
          frames:renders.length, heap:performance.memory?.usedJSHeapSize
        }),30000);
        await new Promise(r=>setTimeout(r,seconds*1000));
        clearInterval(sample);
        const gaps=renders.slice(1).map((t,i)=>t-renders[i]).sort((a,b)=>a-b);
        const stats={size,count,seconds,samples,frames:renders.length,p95ms:gaps[Math.floor(gaps.length*.95)]};
        document.body.style.transform='translateY(2000px)';
        await new Promise(r=>setTimeout(r,1200));
        const before=renders.length;
        await new Promise(r=>setTimeout(r,1000));
        stats.offscreen=renders.length-before;
        list.forEach(r=>r.destroy());
        proto.drawArrays=draw;
        document.body.style.transform='';
        return stats;
      },{size,count,seconds:Number(process.env.SECONDS_PER_RUN||60)});
      console.log(JSON.stringify({dpr,...result}));
      if(!result.frames || result.offscreen)process.exitCode=1;
    }
    await page.close();
  }
}finally{await browser.close()}
