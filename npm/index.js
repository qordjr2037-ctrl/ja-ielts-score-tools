'use strict';
const TABLES = {
  listening: [[39,9],[37,8.5],[35,8],[32,7.5],[30,7],[26,6.5],[23,6],[18,5.5],[16,5],[13,4.5],[10,4],[8,3.5],[6,3],[4,2.5],[2,2],[1,1],[0,0]],
  academic: [[39,9],[37,8.5],[35,8],[33,7.5],[30,7],[27,6.5],[23,6],[19,5.5],[15,5],[13,4.5],[10,4],[8,3.5],[6,3],[4,2.5],[2,2],[1,1],[0,0]],
  general: [[40,9],[39,8.5],[37,8],[36,7.5],[34,7],[32,6.5],[30,6],[27,5.5],[23,5],[19,4.5],[15,4],[12,3.5],[9,3],[6,2.5],[3,2],[1,1],[0,0]]
};
const ALIAS = { l: 'listening', listening: 'listening', a: 'academic', academic: 'academic', 'academic-reading': 'academic', g: 'general', general: 'general', 'general-reading': 'general', gt: 'general' };

function checkBand(x) {
  const n = Number(x);
  if (!Number.isFinite(n) || n < 0 || n > 9 || Math.round(n * 2) !== n * 2) throw new RangeError('band must be 0-9 in 0.5 steps: ' + x);
  return n;
}

function overall(scores) {
  const arr = Array.isArray(scores) ? scores : [scores.listening, scores.reading, scores.writing, scores.speaking];
  if (arr.length !== 4) throw new RangeError('need four bands: listening, reading, writing, speaking');
  const halves = arr.map(checkBand).reduce((s, b) => s + b * 2, 0);
  const whole = Math.floor(halves / 8);
  const frac = halves % 8;
  return frac < 2 ? whole : frac < 6 ? whole + 0.5 : whole + 1;
}

function mean(scores) {
  const arr = Array.isArray(scores) ? scores : [scores.listening, scores.reading, scores.writing, scores.speaking];
  return arr.map(checkBand).reduce((s, b) => s + b, 0) / 4;
}

function nextOverall(scores) {
  const arr = (Array.isArray(scores) ? scores : [scores.listening, scores.reading, scores.writing, scores.speaking]).map(checkBand);
  const now = overall(arr);
  if (now >= 9) return { overall: now, target: null, options: [] };
  const target = now + 0.5;
  const names = ['listening', 'reading', 'writing', 'speaking'];
  const options = [];
  arr.forEach((b, i) => {
    for (let nb = b + 0.5; nb <= 9; nb += 0.5) {
      const t = arr.slice(); t[i] = nb;
      if (overall(t) >= target) { options.push({ skill: names[i], from: b, to: nb }); break; }
    }
  });
  return { overall: now, target, options };
}

function table(section) {
  const key = ALIAS[String(section).toLowerCase()];
  if (!key) throw new RangeError('section must be listening, academic or general');
  return TABLES[key].map(r => r.slice());
}

function rawToBand(correct, section) {
  const t = table(section);
  const n = Math.max(0, Math.min(40, Math.round(Number(correct))));
  for (let i = 0; i < t.length; i++) {
    if (n >= t[i][0]) return { correct: n, band: t[i][1], next: i > 0 ? { band: t[i - 1][1], need: t[i - 1][0] - n } : null };
  }
  return { correct: n, band: 0, next: null };
}

function countWords(text) {
  const m = String(text || '').trim().match(/[A-Za-z0-9\u00C0-\u024F]+(?:['\u2019-][A-Za-z0-9\u00C0-\u024F]+)*/g);
  return m ? m.length : 0;
}

function checkWriting(text, task) {
  const min = Number(task) === 1 ? 150 : 250;
  const words = countWords(text);
  const paragraphs = String(text || '').split(/\n\s*\n/).filter(p => p.trim()).length;
  return { task: Number(task) === 1 ? 1 : 2, words, min, short: Math.max(0, min - words), ok: words >= min, paragraphs };
}

module.exports = { overall, mean, nextOverall, rawToBand, table, countWords, checkWriting, TABLES };
