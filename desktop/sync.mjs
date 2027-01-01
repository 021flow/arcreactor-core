import {copyFile} from 'node:fs/promises';
await copyFile('../graphics/arc-reactor.js','arc-reactor.js');
await copyFile('../graphics/controls.js','controls.js');
await copyFile('../graphics/arc-reactor.js','arc-reactor.mjs');
await copyFile('../LICENSE','LICENSE-ARC-REACTOR');
await copyFile('../NOTICE.md','NOTICE.md');
