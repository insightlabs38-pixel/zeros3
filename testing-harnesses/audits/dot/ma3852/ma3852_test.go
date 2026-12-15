package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA3852MixedCache(t *testing.T) {
	wheel, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", "pydantic-core.whl"))
	mustOK(t, e)
	pe := b9GoBinaries(t)["windows"][0]
	l := newAuthLab(t)
	ze, zc, _, done := f34ZipCall(t, l, "shared-wheel", wheel)
	defer done()
	shared := newRepReadCache(256 << 10)
	ze.Cache = shared
	l.put("shared-pe", pe)
	mem := map[[32]byte][]byte{}
	rr, exe, e := l.s.repConstructCanon(l.man("shared-pe"), bytes.NewReader(pe), 0, mem, true)
	mustOK(t, e)
	if exe == nil {
		t.Fatal("normalized executable body missing")
	}
	defer exe.close()
	src := l.s.newRepSource(rr.Descs, nil)
	src.mem = mem
	defer src.close()
	ae := &repEnv{Src: src, Limits: repProdLimits, Cache: shared, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
		if id != exe.SHA || size != exe.Size {
			return nil, errRepMissing
		}
		return exe.File, nil
	}}
	for i := range 64 {
		key := fmt.Sprint("slot-", i%9)
		root := &repRoot{ManifestUUID: key}
		sig := repFileSignature{ino: uint64(i + 100)}
		shared.putRoot(root, 8192, sig)
		if shared.getRoot(key, sig) != root {
			t.Fatal("current root ticket lost")
		}
		if i%8 != 0 {
			continue
		}
		a := int64((i*93847 + 1789) % (len(wheel) - 256))
		f34Range(t, zc, wheel, a, 128)
		pc, e := ae.open(rr.Rep)
		mustOK(t, e)
		if pc.Rep.Kind != repKindExe {
			t.Fatal("normalized native executable view missing")
		}
		off := int64((i*67199 + 162) % (len(pe) - 4096))
		read, e := repRangeReader(pc, off, 3072)
		mustOK(t, e)
		var out bytes.Buffer
		mustOK(t, read(&out))
		if !bytes.Equal(out.Bytes(), pe[off:off+3072]) {
			t.Fatal("shared-cache executable range changed")
		}
		shared.mu.Lock()
		cost := shared.cost
		shared.mu.Unlock()
		if cost > 256<<10 {
			t.Fatalf("shared charge exceeds budget: %d", cost)
		}
	}
	t.Log("MA3852 exact: real ZIP and PE ranged through one changing metadata cache")
}
