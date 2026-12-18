# ielts (Go)

IELTS band score utilities for Go. Zero dependencies.

- `Overall` — overall band from four skills with the official .25 / .75 rounding
- `NextOverall` — the smallest single-skill raise that lifts the overall band
- `RawToBand` — Listening, Academic Reading and General Training Reading correct answers (out of 40) to band
- `CheckWriting` — Task 1 (150) / Task 2 (250) word count and paragraphs

```go
import "github.com/qordjr2037-ctrl/ja-ielts-score-tools/ielts"

band, _ := ielts.Overall(6.5, 6.5, 5.5, 6.5) // 6.5
r, _ := ielts.RawToBand(30, "general")       // r.Band == 6, r.Need == 2 for 6.5
```

Free browser calculators (no sign-up):

- English: https://qordjr2037-ctrl.github.io/ielts-band-score-tools/?src=pkggo
- 日本語: https://qordjr2037-ctrl.github.io/ja-ielts-score-tools/?src=pkggo
- npm: https://www.npmjs.com/package/ielts-band

Band tables are commonly published approximations; official conversions vary slightly by test.

---

**Sponsored:** this slot is open — one text line and one link on these free IELTS tools: [Sponsor this slot (US$19/month)](https://4eok.185.8.106.224.sslip.io/b113-sponsors.html?src=pkggo)

MIT License
