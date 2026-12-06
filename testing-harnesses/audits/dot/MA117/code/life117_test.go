package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"testing"
)

var ma117IndexProbe func(*repCLCtx, bool)

func rows117(c *repCLCtx) (int, int) {
	seen := map[*repIXClassIndex]bool{}
	n, b := 0, 0
	add := func(ix *repIXClassIndex) {
		if ix == nil || seen[ix] {
			return
		}
		seen[ix] = true
		n++
		b += live116(ix)
	}
	for _, ix := range c.rowIdx {
		add(ix)
	}
	for _, ix := range c.rowByTables {
		add(ix)
	}
	return n, b
}

func TestMA117Lifetime(t *testing.T) {
	for _, f := range assets116(t) {
		var maxN, maxB, pastN, pastB, nEvents int
		ma117IndexProbe = func(c *repCLCtx, after bool) {
			n, b := rows117(c)
			if after {
				pastN, pastB = max(pastN, n), max(pastB, b)
				nEvents++
			} else {
				maxN, maxB = max(maxN, n), max(maxB, b)
			}
		}
		var payload [][]byte
		rep, e := repCLEncodeAt(f.f, bytes.NewReader(f.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(c []byte) error { payload = append(payload, bytes.Clone(c)); return nil },
		})
		ma117IndexProbe = nil
		if e != nil || nEvents == 0 {
			t.Fatal(f.name, e, nEvents)
		}
		raw, e := repCLDecode(rep.Meta, payload)
		if e != nil || !bytes.Equal(f.buf, raw) {
			t.Fatal(f.name, e)
		}
		h := sha256.New()
		for _, p := range payload {
			q := sha256.Sum256(p)
			h.Write(q[:])
		}
		t.Logf("life117\t%s\t%d\t%d\t%d\t%d\t%d\t%x\t%x", f.name, nEvents, maxN, maxB, pastN, pastB, sha256.Sum256(rep.Meta), h.Sum(nil))
	}
}
