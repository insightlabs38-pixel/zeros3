package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogFeatureFramingNative2803(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	sizes := []int{4096, 16384, 65536, 262144}
	for i := 0; i < 64; i++ {
		n := sizes[i%len(sizes)]
		at := (i * 12289) % (len(raw) - n - 1024)
		for v := 0; v < 2; v++ {
			body := bytes.Clone(raw[at : at+n])
			if v == 1 {
				copy(body[n/2:n/2+64], raw[at+n:at+n+64])
			}
			_, e := s.PutObject("fixture", fmt.Sprintf("item-%03d", i), body, "", nil)
			must(e)
		}
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: true, AllowRep: true, Candidates: 4, MinObject: 4096, MaxDepth: 2, MaxBases: 1, Workers: 2, Order: "newest"}, Profile: "mixed", Algorithm: "current", Discovery: "region", MaxEvals: 4096}.norm()
	pol.Apply = false
	cold, e := s.AuthorityOptimize(t.Context(), pol)
	must(e)
	warm, e := s.AuthorityOptimize(t.Context(), pol)
	must(e)
	if cold.Nodes != warm.Nodes || cold.Options != warm.Options || !reflect.DeepEqual(cold.Current, warm.Current) || !reflect.DeepEqual(cold.Changes, warm.Changes) {
		t.Fatal("native cold/warm plan differed")
	}
	if warm.Reuse == nil || warm.Reuse.FeatureHits == 0 {
		t.Fatal("actual plan feature cache not exercised")
	}
	pc := s.newPlanCache(pol)
	if pc == nil {
		t.Fatal("cache unavailable")
	}
	pc.mu.Lock()
	pc.loadSmall()
	names := map[string]bool{}
	for k := range pc.small {
		if len(k) == 65 && k[0] == 'F' {
			names[k] = true
		}
	}
	pc.mu.Unlock()
	ents, e := os.ReadDir(pc.dir)
	must(e)
	for _, x := range ents {
		if n := x.Name(); len(n) == 65 && n[0] == 'F' {
			names[n] = true
		}
	}
	type row struct {
		k          [32]byte
		raw, fixed []byte
		feature    *rgFeatEntry
	}
	var rows []row
	var oldBytes, newBytes int
	var keys []string
	for k := range names {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, name := range keys {
		k, e := decodeHexSHA256(name[1:])
		must(e)
		b := pc.get('F', k)
		if b == nil {
			t.Fatal("native cache feature absent", name)
		}
		fe, ok := decodeRGFeatEntry(b)
		if !ok {
			t.Fatal("native feature decode")
		}
		legacy := fe.legacy2803()
		f := fe.encode()
		other, ok := decodeRGFeatEntry(legacy)
		if !bytes.HasPrefix(b, []byte(rgFeatFixedMagic)) {
			t.Fatal("native fixed marker absent")
		}
		if _, ok := decodeRGFeatLegacy2803(f); ok {
			t.Fatal("legacy reader accepted new distinct framing")
		}
		if !ok || !reflect.DeepEqual(fe, other) || !bytes.Equal(b, fe.encode()) {
			t.Fatal("exact feature identity")
		}
		rows = append(rows, row{k, legacy, f, fe})
		oldBytes += len(legacy)
		newBytes += len(f)
	}
	if len(rows) < 32 {
		t.Fatal("insufficient actual feature entries", len(rows))
	}
	t.Logf("actual native source nodes=%d options=%d warm feature hits=%d F entries=%d raw stock=%d fixed=%d", cold.Nodes, cold.Options, warm.Reuse.FeatureHits, len(rows), oldBytes, newBytes)
	prev := rgPlanSmallEntry
	defer func() { rgPlanSmallEntry = prev }()
	for _, group := range []bool{false, true} {
		for _, fixed := range []bool{false, true} {
			if group {
				rgPlanSmallEntry = prev
			} else {
				rgPlanSmallEntry = 0
			}
			dir := filepath.Join(t.TempDir(), "plan-cache")
			c := &rgPlanCache{dir: dir, budget: 128 << 20, start: time.Now(), used: map[string]bool{}}
			at := time.Now()
			for _, r := range rows {
				b := r.raw
				if fixed {
					b = r.fixed
				}
				c.put('F', r.k, b)
			}
			c.finish(false)
			write := time.Since(at)
			entries, e := os.ReadDir(dir)
			must(e)
			var size, physical int64
			for _, entry := range entries {
				p := filepath.Join(dir, entry.Name())
				st, e := entry.Info()
				must(e)
				size += st.Size()
				physical += allocatedBytes(p)
			}
			d := &rgPlanCache{dir: dir, budget: 128 << 20, start: time.Now(), used: map[string]bool{}}
			at = time.Now()
			for _, r := range rows {
				b := d.get('F', r.k)
				got, ok := decodeRGFeatEntry(b)
				if !ok || !reflect.DeepEqual(got, r.feature) {
					t.Fatal("exact warm feature cache replay", group, fixed)
				}
			}
			read := time.Since(at)
			t.Logf("actual native cache container group=%t fixed=%t files=%d file_bytes=%d allocated=%d write=%s exact_read=%s", group, fixed, len(entries), size, physical, write, read)
		}
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
}
