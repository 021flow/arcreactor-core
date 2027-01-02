import { test } from 'node:test';
import assert from 'node:assert/strict';
import { tokenUsage, reactorIcon, createReactor, defineReactor } from '@021flow/arcreactor-core';

test('package imports without a browser and provides distinct SVG states', () => {
  assert.equal(typeof createReactor, 'function');
  assert.equal(typeof defineReactor, 'function');
  const icons = ['default', 'pending', 'success', 'error'].map(state => reactorIcon(state));
  assert.equal(icons[0], reactorIcon());
  assert.equal(new Set(icons).size, 4);
  for (const icon of icons) assert.match(icon, /^<svg .*<\/svg>$/);
});

test('invalid states fail before creating a canvas', () => {
  assert.throws(() => createReactor(null, { state: 'unknown' }), RangeError);
  assert.throws(() => reactorIcon('constructor'), RangeError);
});

test('each design has its own fallback geometry in every state', () => {
  for (const state of ['default', 'pending', 'success', 'error']) {
    const icons = ['classic', 'delta', 'hex', 'halo', 'nova'].map(name => reactorIcon(state, name));
    assert.equal(new Set(icons).size, 5);
    assert.equal(icons[0], reactorIcon(state));
  }
  assert.throws(() => createReactor(null, {variant: 'unknown'}), RangeError);
});

test('usage uses full totals, validates counts and caps the display', () => {
  assert.deepEqual(tokenUsage({usage:{total_tokens:125, input_tokens:100}},100), {used:125,limit:100,ratio:1});
  assert.equal(tokenUsage({input_tokens:6,output_tokens:2,cached_input_tokens:3}, 10).ratio, .8);
  assert.equal(tokenUsage({prompt_tokens:5,completion_tokens:1}, 10).used, 6);
  assert.equal(tokenUsage(0, 1).ratio, 0);
  for (const value of [-1, NaN, 1.1, {}, {input_tokens: -2,output_tokens:3}])
    assert.throws(() => tokenUsage(value, 10));
  assert.throws(() => tokenUsage(3, 0));
});

test('new states and effects are available to browser and desktop consumers', async () => {
  const {states,effects} = await import('@021flow/arcreactor-core');
  assert.equal(new Set(states.map(s => reactorIcon(s,'tribute'))).size, 10);
  assert.equal(effects.length,13);
  assert.deepEqual(effects.slice(-6), ['aurora','starlight','flare','helix','prism','corona']);
  assert.throws(()=>createReactor(null,{effect:'unknown'}),RangeError);
});

test('rejects invalid angles, light and mixed effects before mounting', () => {
  for (const options of [
    { view: [56, 0] }, { view: [-10, NaN] }, { light: [0, 1, 4] },
    { light: [0, 0] }, { effect: ['orbit', 'missing'] }
  ]) assert.throws(() => createReactor(null, options), RangeError);
});

test('exposes display parts and rejects unsupported part names', async () => {
  const {parts} = await import('@021flow/arcreactor-core');
  assert.deepEqual(parts, ['glass','edges','ring','engraving','post','base']);
  assert.throws(() => createReactor(null,{hideParts:['glass','unknown']}),RangeError);
});

import {readUsage, applyPreset, exportPreset} from '@021flow/arcreactor-core';

test('usage ignores cached subcounts, duplicate snapshots and partial trailing writes', () => {
  const usage = {input_tokens:10,cached_input_tokens:8,output_tokens:3};
  assert.equal(readUsage(JSON.stringify({usage})),13);
  const row = JSON.stringify({payload:{type:'token_count',info:{total_token_usage:usage}}});
  assert.equal(readUsage([row,row,'{"payload":'].join('\n'),true),13);
  assert.throws(()=>readUsage('null',true));
  assert.throws(()=>readUsage('{"total_tokens":-1}'));
});

test('presets are visual only and validate before applying', () => {
  const map = new Map([['tokens','34'],['view','1 2'],['onclick','secret']]);
  const el = {hasAttribute:k=>map.has(k),getAttribute:k=>map.get(k),
    setAttribute:(k,v)=>map.set(k,v),removeAttribute:k=>map.delete(k)};
  const preset = exportPreset(el);
  assert.deepEqual(preset,{version:1,attributes:{view:'1 2'}});
  for (const attrs of [{view:'4 5',tokens:'42'},{light:'5 5 5'},{fps:'0'},{quality:'max'},{variant:'constructor'}]) {
    assert.throws(()=>applyPreset(el,{version:1,attributes:attrs}));
    assert.deepEqual(exportPreset(el),preset);
  }
  applyPreset(el,{version:1,attributes:{fps:'30'}});
  assert.equal(map.get('tokens'),'34');
  assert.equal(map.has('view'),false);
});

test('Claude Code usage counts the last complete revision per message, including cache',()=>{
  const line=(id,n)=>JSON.stringify({type:'assistant',message:{id,usage:{
    input_tokens:2,output_tokens:n,cache_creation_input_tokens:4,cache_read_input_tokens:5
  }}});
  assert.equal(readUsage(['{',line('a',1),line('a',3),line('b',2),'{"type":'].join('\n'),true),27);
  assert.throws(()=>readUsage(line('a',-1),true));
  assert.throws(()=>readUsage(line('a',Number.MAX_SAFE_INTEGER),true));
});
