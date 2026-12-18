package ielts

import "testing"

func TestOverall(t *testing.T) {
	cases := []struct{ l, r, w, s, want float64 }{
		{6.5, 6.5, 5.5, 6.5, 6.5}, {6, 6, 6, 6.5, 6}, {6, 6.5, 6, 6.5, 6.5}, {6.5, 6.5, 6.5, 7, 6.5},
		{6.5, 7, 6.5, 7, 7}, {4, 3.5, 4, 4, 4}, {7.5, 7.5, 7, 7, 7.5}, {9, 9, 8.5, 9, 9},
	}
	for _, c := range cases {
		if got, err := Overall(c.l, c.r, c.w, c.s); err != nil || got != c.want {
			t.Errorf("Overall(%v,%v,%v,%v)=%v,%v want %v", c.l, c.r, c.w, c.s, got, err, c.want)
		}
	}
	if _, err := Overall(6.3, 6, 6, 6); err != ErrBand {
		t.Error("want ErrBand")
	}
}

func TestNextOverall(t *testing.T) {
	_, target, opts, err := NextOverall(6, 6, 6, 6.5)
	if err != nil || target != 6.5 || opts[0] != (Option{"listening", 6, 6.5}) {
		t.Errorf("got %v %v %v", target, opts, err)
	}
}

func TestRawToBand(t *testing.T) {
	for _, c := range []struct {
		n    int
		s    string
		want float64
	}{{30, "listening", 7}, {30, "general", 6}, {30, "academic", 7}, {40, "gt", 9}, {0, "l", 0}} {
		if r, err := RawToBand(c.n, c.s); err != nil || r.Band != c.want {
			t.Errorf("RawToBand(%d,%s)=%v,%v want %v", c.n, c.s, r.Band, err, c.want)
		}
	}
	if _, err := RawToBand(10, "x"); err != ErrSection {
		t.Error("want ErrSection")
	}
}

func TestCheckWriting(t *testing.T) {
	c := CheckWriting("It's a well-known fact.\n\nSecond para here.", 1)
	if c.Words != 7 || c.Paragraphs != 2 || c.OK || c.Short != 143 {
		t.Errorf("got %+v", c)
	}
}
