package main

import (
	"bytes"
	"cmp"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

type ma4212Event struct {
	id     ncNumcoreID
	off, n int64
	target bool
}
type ma4212Tape struct {
	mu   sync.Mutex
	list []ma4212Event
}

var ma4212Active atomic.Pointer[ma4212Tape]

func ma4212Record(e ma4212Event) {
	if q := ma4212Active.Load(); q != nil {
		q.mu.Lock()
		q.list = append(q.list, e)
		q.mu.Unlock()
	}
}
func ma4212Order(a, b ma4212Event) int {
	return cmp.Or(bytes.Compare(a.id[:], b.id[:]), cmp.Compare(a.off, b.off), cmp.Compare(a.n, b.n))
}
func ma4212Replay(t *testing.T, tape *ma4212Tape, root *ncNumcoreObject, originals map[ncNumcoreID]*ncNumcoreLayout) (nActual, nApprox, nInput, windows, calls int64) {
	t.Helper()
	tape.mu.Lock()
	defer tape.mu.Unlock()
	var actual, want []ma4212Event
	if root == nil && len(tape.list) > 0 {
		t.Fatal("raw control emitted ZN7 trace")
	}
	for _, e := range tape.list {
		if !e.target {
			actual = append(actual, e)
			continue
		}
		calls++
		if root == nil || e.id != root.FileSHA || e.off < 0 || e.n <= 0 || e.n > root.FileLen-e.off {
			t.Fatal("unsupported nested ZN7 root", e)
		}
		if len(root.Bases) != 0 {
			nApprox += max(0, min(e.off+e.n, root.Bases[0].Len)-e.off)
		}
		nInput += e.n
		for _, x := range root.T {
			if x.Off >= e.off+e.n || x.Off+x.Len <= e.off {
				continue
			}
			for j, w := range x.W {
				start, n := x.winBytes(int64(j))
				if x.Off+start >= e.off+e.n || x.Off+start+n <= e.off {
					continue
				}
				switch w.Mode {
				case ncNumcoreMRaw, ncNumcoreMDirect:
					continue
				case ncNumcoreMCopy, ncNumcoreMPred:
				default:
					t.Fatal("unsupported quantized base in raw holdout")
				}
				if x.Ref == nil || x.Ref.Perm.Kind != 0 || x.Q != nil || int(x.Ref.Slot) >= len(root.Bases) {
					t.Fatal("unsupported reference in holdout")
				}
				b := root.Bases[x.Ref.Slot]
				l := originals[b.ID]
				if l == nil || int(x.Ref.TIdx) >= len(l.T) || l.Size != b.Len {
					t.Fatal("base layout missing")
				}
				u := l.T[int(x.Ref.TIdx)]
				ub := int64(1)
				if x.DT.IsFloat() {
					if !u.DT.IsFloat() {
						t.Fatal("base dtype")
					}
					ub = int64(u.DT.Width())
				}
				div := int64(x.unit())
				if n%div != 0 || start%div != 0 {
					t.Fatal("window unit alignment")
				}
				a, bn := u.Off+start/div*ub, n/div*ub
				if a < u.Off || a+bn > u.Off+u.Len {
					t.Fatal("unbounded base span")
				}
				want = append(want, ma4212Event{b.ID, a, bn, false})
				windows++
			}
		}
	}
	slices.SortFunc(want, ma4212Order)
	slices.SortFunc(actual, ma4212Order)
	if !slices.Equal(want, actual) {
		t.Fatalf("logical base span mismatch: first-want=%v first-got=%v totals=%d/%d", want[:min(len(want), 2)], actual[:min(len(actual), 2)], len(want), len(actual))
	}
	for _, r := range actual {
		nActual += r.n
	}
	return
}
