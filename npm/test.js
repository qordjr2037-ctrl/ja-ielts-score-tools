'use strict';
const test = require('node:test');
const assert = require('node:assert');
const b = require('./index.js');
test('overall rounding', () => {
  assert.strictEqual(b.overall([6.5, 6.5, 5.5, 6.5]), 6.5);
  assert.strictEqual(b.overall([6, 6, 6, 6.5]), 6);
  assert.strictEqual(b.overall([6, 6.5, 6, 6.5]), 6.5);
  assert.strictEqual(b.overall([6.5, 6.5, 6.5, 7]), 6.5);
  assert.strictEqual(b.overall([6.5, 7, 6.5, 7]), 7);
  assert.strictEqual(b.overall([4, 3.5, 4, 4]), 4);
  assert.strictEqual(b.overall([7.5, 7.5, 7, 7]), 7.5);
  assert.strictEqual(b.overall({ listening: 9, reading: 9, writing: 8.5, speaking: 9 }), 9);
  assert.throws(() => b.overall([6.3, 6, 6, 6]));
});
test('next overall', () => {
  const r = b.nextOverall([6, 6, 6, 6.5]);
  assert.strictEqual(r.target, 6.5);
  assert.deepStrictEqual(r.options[0], { skill: 'listening', from: 6, to: 6.5 });
});
test('raw to band', () => {
  assert.strictEqual(b.rawToBand(30, 'listening').band, 7);
  assert.strictEqual(b.rawToBand(30, 'general').band, 6);
  assert.strictEqual(b.rawToBand(23, 'academic').band, 6);
  assert.deepStrictEqual(b.rawToBand(29, 'L').next, { band: 7, need: 1 });
  assert.strictEqual(b.rawToBand(40, 'g').next, null);
});
test('writing', () => {
  assert.strictEqual(b.countWords("It's a well-known fact, isn't it?"), 6);
  const r = b.checkWriting('word '.repeat(140), 1);
  assert.strictEqual(r.ok, false); assert.strictEqual(r.short, 10);
});
