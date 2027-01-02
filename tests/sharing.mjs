import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import {previewPage} from './preview-page.mjs';
const url=process.env.URL||'http://127.0.0.1:18767/';
const b=await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
 const page=await previewPage(b);
 const events=[];
 page.on('request',req=>{if(req.url().includes('/events/'))events.push(req.url())});
 await page.addInitScript(()=>{
   Object.defineProperty(navigator,'clipboard',{value:{writeText:async s=>{window.saved=s}}});
   window.open=u=>window.lastURL=u;
 });
 await page.goto(url,{referer:'https://www.reddit.com/r/SideProject/'});
 const copied=page.waitForRequest(req=>req.url().endsWith('/reddit/npm-copy'));
 await page.click('#copyNpm');
 await page.waitForFunction(()=>window.saved==='npm install @021flow/arcreactor-core');
 await copied;
 assert(events.some(e=>e.endsWith('/reddit/npm-copy')));
 await page.goto(url+'?utm_source=threads');
 await page.setViewportSize({width:375,height:850});
 await page.waitForSelector('[data-fps]');
 assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
 await page.click("[data-loop=hex]");
 await page.waitForFunction(()=>window.saved?.includes("/social/hex.gif"));
 assert.match(await page.evaluate(()=>window.saved), /github.com\/021flow\/arcreactor-core\)$/);
 await page.locator('[data-example="delta"]').click();
 const el=page.locator('arc-reactor');
 assert.equal(await el.getAttribute('variant'),'delta');
 assert.equal(await el.getAttribute('state'),'success');
 await el.evaluate(e=>e.setUsage(987654,1000000));
 await page.locator('[data-network="copy"]').click();
 const link=await page.evaluate(()=>window.saved);
 const data=JSON.parse(Buffer.from(link.split('#preset=')[1],'base64url'));
 assert.deepEqual(data.attributes,{variant:'delta',state:'success',effect:'starlight',view:'-18 15',stand:''});
 for(const key of ['x','linkedin','facebook']){
   await page.locator('[data-network="'+key+'"]').click();
   const target=new URL(await page.evaluate(()=>window.lastURL));
   const shared=new URL(target.searchParams.get('url')||target.searchParams.get('u'));
   assert.equal(shared.hash,new URL(link).hash);
   assert.equal(shared.searchParams.get('utm_source'),key);
 }
 assert(events.some(e=>e.endsWith('/threads/gallery')));
 const other=await previewPage(b);
 await other.goto(link);
 await other.getByText('Shared preset loaded').waitFor();
 assert.equal(await other.locator('arc-reactor').getAttribute('variant'),'delta');
 assert.notEqual(await other.locator('arc-reactor').getAttribute('tokens'),'987654');
 await other.goto(url+'#preset=invalid');
 await other.getByText('Invalid preset link').waitFor();
 console.log('Gallery, private preset round-trip, share targets and invalid links OK');
}finally{await b.close()}
