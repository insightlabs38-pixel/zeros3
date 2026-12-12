package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA2078NativeFrameBudget(t *testing.T) {
	testMA2078LZRCAliasing(t)
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("release corpus required")
	}
	files := lr651Tar(t, paths[3])
	var names []string
	for k, data := range files {
		if len(data) >= 64<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("need native text fixture")
	}
	sample := files[names[0]]
	const nFrame, litN, copyN = 512, 32 << 10, 256
	src := [][]byte{slices.Clone(sample[:copyN])}
	all := make([]byte, 0, nFrame*(litN+copyN))
	var ops []xdOp
	for i := range nFrame {
		ops = append(ops, xdOp{base: 0, tpos: int64(len(all)), n: copyN})
		all = append(all, src[0]...)
		lit := slices.Clone(sample[(i%2)*litN : (i%2+1)*litN])
		lit[0] ^= byte(i)
		ops = append(ops, xdOp{base: -1, tpos: int64(len(all)), n: litN, lit: lit})
		all = append(all, lit...)
	}
	options := xdEncOpts{span: litN + copyN, coding: true}
	blob, refs, e := xdEncodeOpsPol(df16Srcs(src), ops, all, sha256.Sum256(all), options)
	if e != nil || len(refs) != 1 {
		t.Fatal("valid one-base test", e)
	}
	restored, e := df16EngineDecode(blob, src)
	if e != nil || !bytes.Equal(restored, all) {
		t.Fatal("exact full native restore", e)
	}
	h, more, e := xdParseHeader(blob)
	if e != nil || more || len(h.frames) != nFrame {
		t.Fatal("complete framed envelope required", len(h.frames), e)
	}
	type cache struct {
		fifo             []int
		book, heap, peak int64
		evicts           int
	}
	old, new := cache{}, cache{}
	book, heap := make([]int64, len(h.frames)), make([]int64, len(h.frames))
	insert := func(c *cache, i int, charge []int64) {
		for len(c.fifo) >= 16 && c.book+charge[i] > authServedFrameBytes {
			ev := c.fifo[0]
			c.fifo = c.fifo[1:]
			c.book -= charge[ev]
			c.heap -= heap[ev]
			c.evicts++
		}
		c.fifo = append(c.fifo, i)
		c.book += charge[i]
		c.heap += heap[i]
		c.peak = max(c.peak, c.heap)
	}
	body := &authDeltaBody{c: &authCtx{}, hdr: h, frames: map[int]xdLocalFrame{}}
	for i, f := range h.frames {
		op, e := xdDecodeFrameCharged(&h, i, blob[f.poff:f.poff+f.plen], nil, &heap[i])
		if e != nil || len(op) == 0 || heap[i] <= 0 {
			t.Fatal("backing allocation", e)
		}
		book[i] = xdFrameBytes(f, op)
		insert(&old, i, book)
		insert(&new, i, heap)
		body.retainFrame(i, op, heap[i])
		if len(body.order) != len(new.fifo) || body.held != new.heap {
			t.Fatal("local cache accounting mismatch", i)
		}
	}
	if _, ok := body.frames[0]; ok {
		t.Fatal("oldest frame should be evicted under pressure")
	}
	op, e := xdDecodeFrameWith(&h, 0, blob[h.frames[0].poff:h.frames[0].poff+h.frames[0].plen], nil)
	if e != nil || len(op) != 2 || !bytes.Equal(op[1].lit, all[copyN:copyN+litN]) {
		t.Fatal("evicted frame restores exact bytes", e)
	}
	t.Logf("MA2078 row file=%q frames=%d target=%d envelope=%d budget=%d stock_charge=%d stock_estimated_held=%d stock_evictions=%d stock_peak=%d exact_charge=%d exact_estimated_held=%d exact_evictions=%d exact_peak=%d", names[0], len(h.frames), len(all), len(blob), authServedFrameBytes, old.book, old.heap, old.evicts, old.peak, new.book, new.heap, new.evicts, new.peak)
	if old.peak <= authServedFrameBytes || new.peak > authServedFrameBytes || new.evicts == 0 {
		t.Fatal("expected genuine accounting pressure without weakening minimum frame retention")
	}
}

func testMA2078LZRCAliasing(t *testing.T) {
	t.Helper()
	dict := bytes.Repeat([]byte("verified-prefix-data"), 512)
	lit := bytes.Repeat([]byte("literal-after-dictionary"), 64)
	dref := xdBaseRef{sha256.Sum256(dict), int64(len(dict))}
	desc := xdDictDesc([]xdDictSeg{{0, 0, int64(len(dict))}})
	cases := []struct {
		prog  []byte
		n     int
		holds bool
	}{
		{append(binary.AppendUvarint([]byte{0}, uint64(len(lit))), lit...), len(lit), true},
		{[]byte{1, 0, 0, 12}, 12, false},
	}
	for _, x := range cases {
		pay := xdLZRCPayload(x.prog, dict, 1<<20)
		if pay == nil {
			t.Fatal("need valid primed LZRC payload")
		}
		b := append(slices.Clone(desc), pay...)
		h := xdHeader{ver: xdVersionLZRC, size: int64(x.n), bases: []xdBaseRef{dref},
			frames: []xdFrame{{span: int64(x.n), mode: xdModeLZRC | xdModeDict, plen: int64(len(b))}}}
		var charge int64
		op, e := xdDecodeFrameCharged(&h, 0, b, func(_ []xdDictSeg) ([]byte, error) { return dict, nil }, &charge)
		if e != nil || len(op) != 1 {
			t.Fatal("primed LZRC roundtrip", e)
		}
		want := int64(cap(op)) * 80
		if x.holds {
			want += int64(len(dict) + len(x.prog))
			if !bytes.Equal(op[0].lit, lit) {
				t.Fatal("literal bytes changed")
			}
		} else if op[0].base != 0 || op[0].n != int64(x.n) {
			t.Fatal("copy shape changed")
		}
		if charge != want {
			t.Fatal("LZRC reachable prefix accounting", x.holds, charge, want)
		}
		t.Logf("MA2078 lzrc alias=%t charged=%d dict_prefix=%d", x.holds, charge, len(dict))
	}
}
