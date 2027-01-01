import {previewPage} from './preview-page.mjs';
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']});
try{
  const page=await previewPage(browser);
  await page.goto(process.env.URL||'http://127.0.0.1:18767/');
  await page.waitForSelector('[data-fps]');
  const summary=page.locator('#visuals summary');
  await summary.focus();
  await page.keyboard.press('Enter');
  const controls=page.locator('main :is(input,button,select,summary,a):visible:enabled');
  const count=await controls.count();
  assert(count>30);
  const reached=new Set();
  await controls.first().focus();
  for(let i=0;i<count+6;i++){
    const index=await controls.evaluateAll(els=>els.indexOf(document.activeElement));
    if(index>=0)reached.add(index);
    await page.keyboard.press('Tab');
  }
  assert.equal(reached.size,count);
  await page.locator('[data-reading]').focus();
  await page.keyboard.press('Space');
  assert.equal(await page.locator('[data-reading]').getAttribute('aria-pressed'),'true');
  assert.equal(await page.locator('arc-reactor output').textContent(),'62.5% USED');
  await page.locator('#motion').focus();
  await page.keyboard.press('Enter');
  assert.equal(await page.locator('#motion').getAttribute('aria-pressed'),'true');
  console.log(count,'controls reachable');
}finally{await browser.close()}
