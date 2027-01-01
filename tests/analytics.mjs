import {chromium} from 'playwright';
import assert from 'node:assert/strict';

const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']});
try {
  const page=await browser.newPage({reducedMotion:'reduce'});
  page.setDefaultTimeout(10000);
  let tags=0;
  await page.route('**/analytics.json',route=>route.fulfill({json:'G-1234567890'}));
  await page.route('https://www.googletagmanager.com/**',route=>{
    tags++;
    return route.fulfill({contentType:'text/javascript',body:'window.tagLoaded=true'});
  });
  await page.goto('http://127.0.0.1:18767/?private=ignore');
  await page.click('#gaNo');
  await page.reload();
  await page.waitForSelector('#gaSettings');
  assert.equal(await page.isVisible('#gaNotice'),false);
  assert.equal(tags,0);
  await page.click('#gaSettings');
  await page.click('#gaYes');
  await page.waitForFunction(()=>window.tagLoaded);
  await page.dispatchEvent('#introVideo','play');
  await page.dispatchEvent('#introVideo','ended');
  const queue=await page.evaluate(()=>window.dataLayer.map(args=>Array.from(args)));
  assert.equal(queue.find(args=>args[0]==='config')[2].page_location,'http://127.0.0.1:18767/');
  assert.deepEqual(queue.filter(args=>args[0]==='event').map(args=>args[1]),['intro_play','intro_complete']);
  assert.equal(tags,1);
  console.log('Analytics consent and event checks passed');
} finally {
  await browser.close();
}
