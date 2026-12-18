#!/usr/bin/env node
'use strict';
const b = require('./index.js');
const a = process.argv.slice(2);
function usage() {
  console.log('ielts-band overall L R W S      e.g. ielts-band overall 7 6.5 6 7');
  console.log('ielts-band raw <correct> <listening|academic|general>');
  console.log('ielts-band words <file> [1|2]');
  process.exit(1);
}
try {
  if (a[0] === 'overall' && a.length === 5) {
    const s = a.slice(1).map(Number);
    const r = b.nextOverall(s);
    console.log('overall ' + r.overall.toFixed(1) + ' (mean ' + b.mean(s).toFixed(3) + ')');
    r.options.forEach(o => console.log('  ' + r.target.toFixed(1) + ' if ' + o.skill + ' ' + o.from.toFixed(1) + ' -> ' + o.to.toFixed(1)));
  } else if (a[0] === 'raw' && a.length === 3) {
    const r = b.rawToBand(Number(a[1]), a[2]);
    console.log(r.correct + '/40 -> band ' + r.band.toFixed(1) + (r.next ? ' (' + r.next.need + ' more for ' + r.next.band.toFixed(1) + ')' : ''));
  } else if (a[0] === 'words' && a[1]) {
    const r = b.checkWriting(require('fs').readFileSync(a[1], 'utf8'), Number(a[2] || 2));
    console.log('Task ' + r.task + ': ' + r.words + ' words, ' + r.paragraphs + ' paragraphs' + (r.ok ? '' : ', ' + r.short + ' short of ' + r.min));
  } else usage();
} catch (e) { console.error(e.message); process.exit(2); }
console.log('Browser version: https://qordjr2037-ctrl.github.io/ielts-band-score-tools/ (日本語: https://qordjr2037-ctrl.github.io/ja-ielts-score-tools/)');
