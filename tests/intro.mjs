import {previewPage} from "./preview-page.mjs";
import {chromium} from 'playwright';
import assert from 'node:assert/strict';

const browser = await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
  const page = await previewPage(browser,{locale:'ko-KR', viewport:{width:375,height:800}, reducedMotion:'reduce'});
  const url = process.env.URL || 'http://127.0.0.1:18767/';
  await page.goto(url+'#intro');
  const video = page.locator('#introVideo');
  assert.equal(await video.getAttribute('lang'),'ko');
  assert.ok(await video.evaluate(v=>v.paused));
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
  await page.locator('#chapters button').nth(3).click();
  const ready = paused=>page.waitForFunction(expected=>{
    const v=document.querySelector('#introVideo');
    return v.readyState>=2 && !v.seeking && v.paused===expected && v.currentTime>=9;
  },paused);
  await ready(false);
  const time = await video.evaluate(v=>{v.pause();return v.currentTime});
  await page.click('[data-lang=en]');
  await ready(true);
  assert.ok(Math.abs(await video.evaluate(v=>v.currentTime)-time)<0.1);
  assert.match(await video.getAttribute('src'),/intro-en/);
  await video.evaluate(v=>v.play());
  await page.click('[data-lang=ko]');
  await ready(false);
  await page.setViewportSize({width:1280,height:900});
  await page.goto(url+'?lang=en#intro');
  assert.equal(await video.getAttribute('lang'),'en');
  console.log('Intro playback and language switching passed');
} finally {
  await browser.close();
}
