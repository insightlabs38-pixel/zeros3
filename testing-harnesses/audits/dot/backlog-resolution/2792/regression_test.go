package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogGroupedSealNative2792(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	if !s.agOn() {
		t.Fatal("native grouped record profile required")
	}
	for i := 0; i < 8192; i++ {
		n := i * 1024
		data := raw[n : n+1024]
		key := fmt.Sprintf("key-%05d", i)
		_, e = s.PutObject("fixture", key, data, "", nil)
		must(e)
		_, m, e := s.HeadObject("fixture", key)
		must(e)
		must(s.authEnsurePin(&authObj{sha: sha256.Sum256(data), man: m, bucket: "fixture", key: key}))
		if i == 127 || i == 2047 || i == 8191 {
			must(s.agRefresh())
			s.auth.ag.mu.RLock()
			g := s.auth.ag.groups[s.auth.ag.last]
			s.auth.ag.mu.RUnlock()
			if g != nil && !g.sealed {
				must(s.agSeal(g))
			}
		}
	}
	// Actual empty sealed file from native format writer; no row allocation.
	emptyPath := filepath.Join(t.TempDir(), "empty.zrg")
	empty := append(agHeader(1), agFrame(agSealFrame, agSealPayload(nil))...)
	empty = binary.LittleEndian.AppendUint64(empty, uint64(agHeaderLen))
	empty = append(empty, agTrailMagic...)
	must(os.WriteFile(emptyPath, empty, 0600))
	ef, e := os.Open(emptyPath)
	must(e)
	emptyStock, endStock, okStock := agReadSealStock2792(ef, 1, int64(len(empty)))
	emptyNew, endNew, okNew := agReadSeal(ef, 1, int64(len(empty)))
	must(ef.Close())
	if !okStock || !okNew || endStock != endNew || emptyStock != nil || emptyNew != nil {
		t.Fatal("empty native seal semantics")
	}
	// Reopen also a normal unsealed group after the measured sealed groups.
	for i := 8192; i < 8208; i++ {
		data := raw[i*1024 : (i+1)*1024]
		key := fmt.Sprintf("key-%05d", i)
		_, e = s.PutObject("fixture", key, data, "", nil)
		must(e)
		_, m, e := s.HeadObject("fixture", key)
		must(e)
		must(s.authEnsurePin(&authObj{sha: sha256.Sum256(data), man: m, bucket: "fixture", key: key}))
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	must(s.agRefresh())
	s.auth.ag.mu.RLock()
	var seqs []uint64
	for q, g := range s.auth.ag.groups {
		if g.sealed {
			seqs = append(seqs, q)
		}
	}
	s.auth.ag.mu.RUnlock()
	s.auth.ag.mu.RLock()
	active := s.auth.ag.groups[s.auth.ag.last]
	if active == nil || active.sealed || len(active.ents) != 16 {
		t.Fatal("actual active group control")
	}
	s.auth.ag.mu.RUnlock()
	if len(seqs) < 3 {
		t.Fatal("actual sealed groups", len(seqs))
	}
	for _, q := range seqs {
		f, e := os.Open(s.agPath(q))
		must(e)
		st, e := f.Stat()
		must(e)
		a, ae, ak := agReadSealStock2792(f, q, st.Size())
		b, be, bk := agReadSeal(f, q, st.Size())
		if !ak || !bk || ae != be || !reflect.DeepEqual(a, b) {
			t.Fatal("actual exact seal rows", q)
		}
		for rep := 0; rep < 6; rep++ {
			candidate := rep%2 == 1
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			at := time.Now()
			for j := 0; j < 32; j++ {
				var x []agEnt
				var end int64
				var ok bool
				if candidate {
					x, end, ok = agReadSeal(f, q, st.Size())
				} else {
					x, end, ok = agReadSealStock2792(f, q, st.Size())
				}
				if !ok || end != ae || len(x) != len(a) || x[0] != a[0] || x[len(x)-1] != a[len(a)-1] {
					t.Fatal("seal replay")
				}
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&after)
			t.Logf("actual native seal %d rows=%d bytes=%d candidate=%t repeat32 wall=%s alloc=%d mallocs=%d", q, len(a), st.Size(), candidate, elapsed, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
		}
		must(f.Close())
	}
	for i := 0; i < 8192; i += 31 {
		_, b, e := s.GetObject("fixture", fmt.Sprintf("key-%05d", i))
		must(e)
		if sha256.Sum256(b) != sha256.Sum256(raw[i*1024:(i+1)*1024]) {
			t.Fatal("native reopen body", i)
		}
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
}
