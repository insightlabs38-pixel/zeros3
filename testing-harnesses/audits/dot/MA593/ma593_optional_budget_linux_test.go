package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

type ma583FailedComponentSource struct{ repSource }

func (ma583FailedComponentSource) Size([32]byte) (int64, error) { return 0, io.ErrUnexpectedEOF }

func TestMA593OneRequestAndBudget(t *testing.T) {
	data := os.Getenv("MA522_DATA")
	f := filepath.Join(data, "gisette-dict-1024-snappy-v2.parquet")
	raw, e := os.ReadFile(f)
	mustOK(t, e)
	l := newAuthLab(t)
	l.put("components", raw)
	root, _, e := l.s.repConstructAt(l.man("components"), nil, nil, 0, true)
	mustOK(t, e)
	src := l.s.newRepSource(root.Descs, nil)
	call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
	mustOK(t, e)
	rec, e := repSCparquetReadRecipe(call)
	mustOK(t, e)
	sz := repPQOwnedCharge(call, rec)
	src.close()
	t.Logf("MA583 budget=%d stable fixture retained estimate=%d", 4<<20, sz)
	if sz > 4<<20 {
		t.Fatalf("wide primary fixture did not qualify under the predeclared budget: %d", sz)
	}

	x := l.s.newAuthCtx()
	defer x.close()
	step := func(i int) bool {
		src := l.s.newRepSource(root.Descs, nil)
		defer src.close()
		c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
		if e != nil {
			return false
		}
		var dst bytes.Buffer
		off := int64(i*104729) % (int64(len(raw)) - 4096)
		e = x.authParquetRange(c, &dst, off, 4096)
		return e == nil && bytes.Equal(dst.Bytes(), raw[off:off+4096])
	}
	if !step(0) || x.pqBase == nil || x.pqBase.recipe != nil {
		t.Fatal("first isolated read changed or retained preparation")
	}
	if !step(1) || (x.pqBase != nil && x.pqBase.recipe != nil) != (sz <= 4<<20) {
		t.Fatal("second read scope or capacity changed")
	}
	var wg sync.WaitGroup
	rs := make([]bool, 8)
	for i := range rs {
		wg.Go(func() { rs[i] = step(i + 2) })
	}
	wg.Wait()
	for _, r := range rs {
		if !r {
			t.Fatal("fresh decoders and sources diverged with one shared view")
		}
	}
	fresh := l.s.newAuthCtx()
	defer fresh.close()
	if fresh.pqBase != nil {
		t.Fatal("a new authorized request inherited either recipe or admission")
	}
	var off int64 = -1
	for _, pg := range rec.Segs {
		if pg.Kind == repPQSegData && pg.Present > 0 {
			off = pg.Off
			break
		}
	}
	if off < 0 {
		t.Fatal("missing native page for injected read failure")
	}
	aSrc := l.s.newRepSource(root.Descs, nil)
	defer aSrc.close()
	aEnv := &repEnv{Src: aSrc, Limits: repProdLimits}
	aCall, e := aEnv.open(root.Rep)
	mustOK(t, e)
	aEnv.Src = ma583FailedComponentSource{aSrc}
	var direct, prepared bytes.Buffer
	_, oldErr := repSCParquetRangeTo(aCall, &direct, off, 128)
	newErr := x.authParquetRange(aCall, &prepared, off, 128)
	if !errors.Is(oldErr, io.ErrUnexpectedEOF) || !errors.Is(newErr, io.ErrUnexpectedEOF) || oldErr.Error() != newErr.Error() || !bytes.Equal(direct.Bytes(), prepared.Bytes()) {
		t.Fatal("metadata reuse changed real component failure boundary")
	}

}
