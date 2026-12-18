// Package ielts computes IELTS band scores: overall band with the official .25/.75 rounding, Listening and Reading raw score to band (Academic and General Training), next-band targets and Writing word count checks.
//
// Browser version (English): https://qordjr2037-ctrl.github.io/ielts-band-score-tools/?src=pkggo
// Browser version (Japanese): https://qordjr2037-ctrl.github.io/ja-ielts-score-tools/?src=pkggo
package ielts

import (
	"errors"
	"math"
	"regexp"
	"strings"
)

type row struct {
	Min  int
	Band float64
}

var tables = map[string][]row{
	"listening": {{39, 9}, {37, 8.5}, {35, 8}, {32, 7.5}, {30, 7}, {26, 6.5}, {23, 6}, {18, 5.5}, {16, 5}, {13, 4.5}, {10, 4}, {8, 3.5}, {6, 3}, {4, 2.5}, {2, 2}, {1, 1}, {0, 0}},
	"academic":  {{39, 9}, {37, 8.5}, {35, 8}, {33, 7.5}, {30, 7}, {27, 6.5}, {23, 6}, {19, 5.5}, {15, 5}, {13, 4.5}, {10, 4}, {8, 3.5}, {6, 3}, {4, 2.5}, {2, 2}, {1, 1}, {0, 0}},
	"general":   {{40, 9}, {39, 8.5}, {37, 8}, {36, 7.5}, {34, 7}, {32, 6.5}, {30, 6}, {27, 5.5}, {23, 5}, {19, 4.5}, {15, 4}, {12, 3.5}, {9, 3}, {6, 2.5}, {3, 2}, {1, 1}, {0, 0}},
}

var alias = map[string]string{"l": "listening", "listening": "listening", "a": "academic", "academic": "academic", "academic-reading": "academic", "g": "general", "gt": "general", "general": "general", "general-reading": "general"}

// ErrBand is returned for a band outside 0-9 or not in 0.5 steps.
var ErrBand = errors.New("ielts: band must be 0-9 in 0.5 steps")

// ErrSection is returned for an unknown section name.
var ErrSection = errors.New("ielts: section must be listening, academic or general")

func halves(b float64) (int, error) {
	h := b * 2
	if b < 0 || b > 9 || math.Abs(h-math.Round(h)) > 1e-9 {
		return 0, ErrBand
	}
	return int(math.Round(h)), nil
}

// Overall returns the overall band for Listening, Reading, Writing and Speaking bands.
// A mean ending in .25 rounds up to .5 and a mean ending in .75 rounds up to the next whole band.
func Overall(listening, reading, writing, speaking float64) (float64, error) {
	sum := 0
	for _, b := range []float64{listening, reading, writing, speaking} {
		h, err := halves(b)
		if err != nil {
			return 0, err
		}
		sum += h
	}
	whole, frac := float64(sum/8), sum%8
	switch {
	case frac < 2:
		return whole, nil
	case frac < 6:
		return whole + 0.5, nil
	}
	return whole + 1, nil
}

// Option is one way to reach the next overall band by raising a single skill.
type Option struct {
	Skill string
	From  float64
	To    float64
}

// NextOverall returns the current overall band, the next target band and the smallest single-skill raise that reaches it.
func NextOverall(listening, reading, writing, speaking float64) (now, target float64, options []Option, err error) {
	s := []float64{listening, reading, writing, speaking}
	names := []string{"listening", "reading", "writing", "speaking"}
	now, err = Overall(s[0], s[1], s[2], s[3])
	if err != nil || now >= 9 {
		return now, 0, nil, err
	}
	target = now + 0.5
	for i, b := range s {
		for nb := b + 0.5; nb <= 9; nb += 0.5 {
			t := append([]float64(nil), s...)
			t[i] = nb
			if o, _ := Overall(t[0], t[1], t[2], t[3]); o >= target {
				options = append(options, Option{names[i], b, nb})
				break
			}
		}
	}
	return now, target, options, nil
}

// RawResult is a raw score converted to a band, with the correct answers needed for the next band.
type RawResult struct {
	Correct  int
	Band     float64
	NextBand float64
	Need     int
}

// RawToBand converts correct answers out of 40 to a band for "listening", "academic" or "general" Reading.
func RawToBand(correct int, section string) (RawResult, error) {
	t, ok := tables[alias[strings.ToLower(section)]]
	if !ok {
		return RawResult{}, ErrSection
	}
	if correct < 0 {
		correct = 0
	}
	if correct > 40 {
		correct = 40
	}
	for i, r := range t {
		if correct >= r.Min {
			res := RawResult{Correct: correct, Band: r.Band}
			if i > 0 {
				res.NextBand, res.Need = t[i-1].Band, t[i-1].Min-correct
			}
			return res, nil
		}
	}
	return RawResult{Correct: correct}, nil
}

var wordRe = regexp.MustCompile("[A-Za-z0-9\u00C0-\u024F]+(?:['\u2019-][A-Za-z0-9\u00C0-\u024F]+)*")
var paraRe = regexp.MustCompile(`\n\s*\n`)

// CountWords counts words the way IELTS examiners count them (hyphenated words and contractions count once).
func CountWords(text string) int {
	return len(wordRe.FindAllString(text, -1))
}

// WritingCheck is the word count check for a Writing task.
type WritingCheck struct {
	Task       int
	Words      int
	Min        int
	Short      int
	OK         bool
	Paragraphs int
}

// CheckWriting checks a Task 1 (150 words) or Task 2 (250 words) answer.
func CheckWriting(text string, task int) WritingCheck {
	c := WritingCheck{Task: 2, Min: 250}
	if task == 1 {
		c.Task, c.Min = 1, 150
	}
	c.Words = CountWords(text)
	if c.Words < c.Min {
		c.Short = c.Min - c.Words
	}
	c.OK = c.Words >= c.Min
	for _, p := range paraRe.Split(text, -1) {
		if strings.TrimSpace(p) != "" {
			c.Paragraphs++
		}
	}
	return c
}
