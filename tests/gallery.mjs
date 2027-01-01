// Render actual components at a fixed camera and time for the project overview.
import {chromium} from 'playwright';
import {readFile} from 'node:fs/promises';
import assert from 'node:assert/strict';

const browser = await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
  const page = await browser.newPage({viewport:{width:1440,height:680}, reducedMotion:'reduce'});
  await page.setContent(`<style>
    body{margin:0;display:grid;grid-template-columns:1fr 1fr;align-items:center;justify-items:center;background:#050608}
    arc-reactor{width:640px;height:640px;margin:20px}
  </style>
  <arc-reactor static variant="classic" view="-22 10" light="-.45 .5 1.18"></arc-reactor>
  <arc-reactor static variant="tribute" view="19 10" light="-.46 .62 1.08"></arc-reactor>`);
  await page.evaluate(async source => {
    const module = await import(URL.createObjectURL(new Blob([source],{type:'text/javascript'})));
    module.defineReactor();
    await new Promise(done=>requestAnimationFrame(()=>requestAnimationFrame(done)));
  },await readFile('graphics/arc-reactor.js','utf8'));
  assert.equal(await page.locator('arc-reactor canvas:visible').count(),2);
  await page.screenshot({path:'docs/reactors.png'});
} finally { await browser.close(); }
