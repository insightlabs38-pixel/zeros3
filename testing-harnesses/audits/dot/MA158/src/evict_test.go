package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA158HotEviction(t *testing.T) {
	store, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	d := want157(t)
	original, _, dict := makeNative157(t, store, d, d[25<<10:105<<10])
	orig := original.packs[0].path
	info, es, e := verifyPackFile(orig)
	if e != nil {
		t.Fatal(e)
	}
	packDictsHot158.Lock()
	packDictsHot158.hot.Store(nil)
	clear(packDictsHot158.m)
	packDictsHot158.order = nil
	packDictsHot158.Unlock()
	first := original.dictForHot158(0)
	if v, e := first(dict.sha); e != nil || !bytes.Equal(v.data, dict.data) {
		t.Fatal("first proof")
	}
	dir := t.TempDir()
	for i := 1; i <= packDictCacheEntries; i++ {
		suffix := filepath.Join(dir, fmt.Sprintf("native-%d.pack", i))
		if e = os.Link(orig, suffix); e != nil {
			t.Fatal(e)
		}
		pi := info
		pi.id, pi.path, pi.tier = suffix, suffix, tierCold
		st, e := (&packState{}).withPack(pi, es)
		if e != nil {
			t.Fatal(e)
		}
		if i == packDictCacheEntries {
			if _, e = first(dict.sha); e != nil {
				t.Fatal(e)
			} // warm pointer is victim
		}
		if _, e = st.dictForHot158(0)(dict.sha); e != nil {
			t.Fatal(e)
		}
	}
	old := packDictKey{orig, dict.sha}
	packDictsHot158.Lock()
	_, ok := packDictsHot158.m[old]
	count := len(packDictsHot158.m)
	hot := packDictsHot158.hot.Load()
	packDictsHot158.Unlock()
	if ok || hot == nil || hot.k == old || count != packDictCacheEntries {
		t.Fatalf("warm pointer bypassed eviction")
	}
	if e = os.Remove(orig); e != nil {
		t.Fatal(e)
	}
	if v, e := first(dict.sha); e == nil || v.data != nil {
		t.Fatal("evicted pointer served unavailable pack")
	}
}
