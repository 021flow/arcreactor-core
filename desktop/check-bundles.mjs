import {extractFile} from '@electron/asar';
import {readFile} from 'node:fs/promises';
import assert from 'node:assert/strict';
for (const path of ['win32-x64/resources','darwin-x64/Arc Reactor.app/Contents/Resources','darwin-arm64/Arc Reactor.app/Contents/Resources']) {
  for (const file of ['arc-reactor.js','arc-reactor.mjs','controls.js']) {
    const bundled=extractFile('out/Arc Reactor-'+path+'/app.asar',file);
    assert(bundled.equals(await readFile('../graphics/'+file.replace('.mjs','.js'))),path+' '+file);
  }
  console.log(path,'OK');
}
