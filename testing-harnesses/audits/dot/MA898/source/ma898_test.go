package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestMA898PredictorWindowTransitions(t *testing.T) {
	var w repSNPredictWindow
	for i := range 64 {
		if w.active {
			t.Fatal("first window enabled too early")
		}
		p := uint8(0)
		if i < 56 {
			p = repSSPredCPP15
		}
		w.observe(p)
	}
	if !w.active {
		t.Fatal("boundary majority did not enable gate")
	}
	for i := range 64 {
		if !w.active {
			t.Fatal("gate changed mid-window")
		}
		p := uint8(0)
		if i < 55 {
			p = repSSPredCPP15
		}
		w.observe(p)
	}
	if w.active {
		t.Fatal("low hit window did not turn gate back off")
	}
	for range 64 {
		w.observe(repSSPredCPP15)
	}
	if !w.active {
		t.Fatal("gate did not recover")
	}
}
func TestMA898IncumbentSSTRecipeIdentity(t *testing.T) {
	x, e := os.ReadFile("../data/incumbent-roots.tsv")
	mustOK(t, e)
	rows := strings.Split(strings.TrimSpace(string(x)), "\n")
	if len(rows) != 9 {
		t.Fatal("all controls required")
	}
	for _, line := range rows {
		a := strings.Split(line, "\t")
		if len(a) != 2 {
			t.Fatal("bad fixture ledger")
		}
		t.Run(a[0], func(t *testing.T) {
			b, e := os.ReadFile("../data/" + a[0] + ".sst")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("src.sst", b)
			root, _, e := l.s.repConstructAt(l.man("src.sst"), nil, nil, 0, true)
			mustOK(t, e)
			if got := fmt.Sprintf("%x", root.Rep); got != a[1] {
				t.Fatalf("native recipe differs from stock: %s", got)
			}
			d := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			l.exact("native unchanged output")
			l.verifyOK("checked producer gate")
		})
	}
}
