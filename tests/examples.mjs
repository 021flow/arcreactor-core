import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import assert from 'node:assert/strict';
const files=['/examples/browser/index.html','/graphics/arc-reactor.js','/examples/browser/dist/react.js','/examples/browser/dist/vue.js'];
const server=createServer(async(req,res)=>{
  const path=req.url.split('?')[0];
  if(!files.includes(path)){res.writeHead(404).end();return}
  res.setHeader('Content-Type',path.endsWith('.js')?'text/javascript':'text/html');
  res.end(await readFile('.'+path));
});
const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
  const page=await browser.newPage({reducedMotion:'reduce'});
  for(const name of ['html','react','vue']){
    await page.goto('http://127.0.0.1:'+server.address().port+files[0]+'?'+name);
    const canvas=page.locator('canvas');
    await canvas.waitFor({timeout:10000});
    assert.equal(await canvas.count(),1);
    assert.equal(await canvas.evaluate(el=>el.getContext('webgl').getContextAttributes().alpha),name==='react');
    console.log(name,'OK');
  }
}finally{server.close();await browser.close()}
