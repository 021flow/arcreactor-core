import {previewPage} from './preview-page.mjs';
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
  const page=await previewPage(browser);
  await page.addInitScript(()=>{
    let read=0;
    window.showOpenFilePicker=async()=>[{getFile:async()=>{
      read++;
      if(read===2)throw new DOMException('permission','NotAllowedError');
      if(read===4)throw new DOMException('moved','NotFoundError');
      if(read===6)await new Promise(resolve=>setTimeout(resolve,2500));
      return new File([JSON.stringify({total_tokens:read})],'usage.json',{lastModified:read});
    }}];
  });
  await page.goto(process.env.URL||'http://127.0.0.1:18767/');
  await page.locator('#watch').click();
  for(const n of ['1',null,'3',null,'5']){
    await page.waitForFunction(expected=>document.querySelector('arc-reactor').getAttribute('tokens')===expected,n,{timeout:7500});
  }
  await page.waitForTimeout(3400);
  await page.locator('#watch').click();
  await page.setInputFiles('#file',{name:'new.json',mimeType:'application/json',buffer:Buffer.from('{"total_tokens":99}')});
  await page.waitForTimeout(3500);
  assert.equal(await page.locator('arc-reactor').getAttribute('tokens'),'99');
  console.log('retry, permission, rotation and stale reads OK');
}finally{await browser.close()}
