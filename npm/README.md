# ielts-band

IELTS band score utilities for JavaScript and the command line. Zero dependencies.

- **Overall band** with the official rounding: an average ending in .25 rounds up to .5, an average ending in .75 rounds up to the next whole band.
- **What to raise next**: the smallest single-skill change that lifts the overall by 0.5.
- **Raw score to band** for Listening, Academic Reading and General Training Reading (out of 40), plus how many more correct answers reach the next band.
- **Writing word count** for Task 1 (150) and Task 2 (250).

Try it in the browser, no install: [IELTS band score calculator](https://qordjr2037-ctrl.github.io/ielts-band-score-tools/?src=npm) · [IELTS スコア計算ツール（日本語）](https://qordjr2037-ctrl.github.io/ja-ielts-score-tools/?src=npm)

## Install

```
npm install ielts-band
```

## Use

```js
const { overall, nextOverall, rawToBand, checkWriting } = require('ielts-band');

overall([6.5, 6.5, 5.5, 6.5]);        // 6.5  (mean 6.25 -> 6.5)
overall([6, 6, 6, 6.5]);              // 6    (mean 6.125 -> 6.0)
overall({ listening: 6.5, reading: 7, writing: 6.5, speaking: 7 }); // 7 (mean 6.75 -> 7.0)

nextOverall([6, 6, 6, 6.5]);
// { overall: 6, target: 6.5, options: [ { skill: 'listening', from: 6, to: 6.5 }, ... ] }

rawToBand(30, 'listening');  // { correct: 30, band: 7, next: { band: 7.5, need: 2 } }
rawToBand(30, 'general');    // band 6
rawToBand(30, 'academic');   // band 7

checkWriting(essayText, 2);  // { task: 2, words: 263, min: 250, short: 0, ok: true, paragraphs: 5 }
```

## CLI

```
npx ielts-band overall 7 6.5 6 7
npx ielts-band raw 29 academic
npx ielts-band words essay.txt 2
```

## Notes

Raw score tables are the commonly published conversion and vary by about one question between test versions. Results are estimates, not official scores.

## 日本語

IELTS のオーバーオール計算（.25/.75 の丸めルール）、リスニング・リーディング（アカデミック／ジェネラル）の正答数→バンド換算、ライティング語数チェックを JavaScript で使えるパッケージです。ブラウザでそのまま使える版: [IELTS スコア計算ツール（日本語・無料）](https://qordjr2037-ctrl.github.io/ja-ielts-score-tools/?src=npm)

---

**Sponsored:** this slot is open. One text line and one link in this README and on the free calculator pages: [Sponsor this slot](https://4eok.185.8.106.224.sslip.io/b113-sponsors.html?src=npm-ielts-band)

License: MIT
