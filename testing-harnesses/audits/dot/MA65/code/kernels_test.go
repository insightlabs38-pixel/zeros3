package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

func ma65Rows(n int) ([][32]byte, []OptimizeChange) {
	h := make([][32]byte, n)
	ch := make([]OptimizeChange, 0, n)
	for i := range h {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(i))
		h[i] = sha256.Sum256(b[:])
		ch = append(ch, OptimizeChange{SHA: hex.EncodeToString(h[i][:]), Key: fmt.Sprint(i), Status: "untouched"})
	}
	return h, ch
}

func ma65OriginalMark(ch []OptimizeChange, v [32]byte, status string) {
	hash := hex.EncodeToString(v[:])
	for k := range ch {
		if ch[k].SHA == hash {
			ch[k].Status = status
		}
	}
}

func TestMA65StatusExact(t *testing.T) {
	for _, n := range []int{0, 1, 3, 14, 15, 16, 17, 30, 90, 513} {
		h, ch := ma65Rows(n)
		if n > 1 {
			ch = append(ch, ch[n-1], ch[0], ch[n-1])
			slices.Reverse(ch)
		}
		ch = append(ch, OptimizeChange{SHA: "other", Status: "untouched"})
		w := slices.Clone(ch)
		ix := rgApplyStatusIndex(ch)
		if n > 1 {
			for _, i := range []int{0, n - 1, n / 2, n - 1, 0} {
				for _, st := range []string{"done", "failed: generated control"} {
					ix.set(ch, h[i], st)
					ma65OriginalMark(w, h[i], st)
					if !reflect.DeepEqual(ch, w) {
						t.Fatalf("lost duplicate, order or partial status at %d row %d", n, i)
					}
				}
			}
		}
		absent := sha256.Sum256([]byte("not in report"))
		ix.set(ch, absent, "nothing")
		ma65OriginalMark(w, absent, "nothing")
		if !reflect.DeepEqual(ch, w) {
			t.Fatalf("changed unmatched rows at %d", n)
		}
	}
}

var ma65KeepRows []OptimizeChange

func BenchmarkMA65Statuses(b *testing.B) {
	for _, n := range []int{1, 8, 16, 32, 128, 512, 2048, 8192} {
		h, ch := ma65Rows(n)
		for _, kind := range []string{"scan", "index"} {
			b.Run(fmt.Sprintf("%d/%s", n, kind), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if kind == "index" {
						ix := rgApplyStatusIndex(ch)
						for _, v := range h {
							ix.set(ch, v, "done")
						}
					} else {
						for _, v := range h {
							ma65OriginalMark(ch, v, "done")
						}
					}
				}
				ma65KeepRows = ch
			})
		}
	}
}

func TestMA65SourceRetry(t *testing.T) {
	var source rgPrepSource
	var calls atomic.Int32
	input := []byte("immutable verified made-up source")
	fail := errors.New("generated first read interruption")
	read := func() ([]byte, error) {
		if calls.Add(1) == 1 {
			return nil, fail
		}
		return input, nil
	}
	if _, err := source.load(read); !errors.Is(err, fail) {
		t.Fatal("first read failure not returned")
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Go(func() {
			b, err := source.load(read)
			if err != nil || !bytes.Equal(b, input) {
				t.Errorf("retry lost original bytes %v", err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 2 {
		t.Fatalf("reader invoked %d times; success-only sharing absent", calls.Load())
	}
}

func TestMA65SourceAdmission(t *testing.T) {
	old := rgPrepBytes
	defer func() { rgPrepBytes = old }()
	rgPrepBytes = 128 << 10
	g := &rgGraph{}
	for _, n := range []int64{9 << 10, 16 << 10, 8 << 10, 27 << 10, 7 << 10, 64 << 10} {
		g.nodes = append(g.nodes, &rgNode{size: n, obj: new(authObj)})
	}
	// The repeated 16 KiB and 8 KiB sources fill 24 KiB of the 32 KiB budget.
	// 27 KiB no longer fits and 7 KiB stays below the minimum admission size.
	g.nodes[0].opts = []*rgOpt{{bases: []int32{1, 2, 3, 4}, enc: []int32{1, 2, 4, 5}}}
	g.nodes[1].opts = []*rgOpt{{bases: []int32{1, 2, 3, 4, 5}}}
	e := &rgEval{g: g, sel: make([]int32, len(g.nodes))}
	seen := g.preparedSources(e, []int32{0, 1})
	if len(seen) != 2 || seen[g.nodes[1]] == nil || seen[g.nodes[2]] == nil {
		t.Fatalf("wrong bounded shared inventory: %d", len(seen))
	}
	rgPrepBytes = 1
	if g.preparedSources(e, []int32{0, 1}) != nil {
		t.Fatal("one-per-batch lane admitted sharing")
	}
}
