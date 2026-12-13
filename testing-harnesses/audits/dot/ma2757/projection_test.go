package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma2757Record(t *testing.T, i int) ([32]byte, []byte) {
	t.Helper()
	id := ma2744Digest(i)
	p := make([]authPiece, 8+(i%3))
	for j := range p {
		p[j] = authPiece{SHA: ma2744Digest(700000 + i*11 + j), Len: 1024}
	}
	r := &authRecord{SHA: id, Gen: 1, Size: int64(len(p)) * 1024, Form: authFormPin, Pieces: p}
	bytes, e := r.marshal()
	mustOK(t, e)
	return id, bytes
}

func TestMA2757RecordProjection(t *testing.T) {
	shape := os.Getenv("MA2757_SHAPE")
	if shape == "" {
		t.Skip("native paired fixture only")
	}
	b9Grouped(t, 128<<10)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	want := map[[32]byte][]byte{}
	var fresh, stale int
	emitLegacy := func(from, count int, known bool) {
		for i := from; i < from+count; i++ {
			id, b := ma2757Record(t, i)
			p := s.authPath(id)
			mustOK(t, os.MkdirAll(filepath.Dir(p), 0755))
			mustOK(t, os.WriteFile(p, b, 0644))
			if known {
				stale++
			} else {
				fresh++
				want[id] = b
			}
		}
		s.auth.mayHave.Store(true)
	}
	switch shape {
	case "pure", "mixed":
		const n = 14336
		f := make([][]byte, 0, n)
		for i := 0; i < n; i++ {
			k, b := ma2757Record(t, i)
			f = append(f, agFrame(agRecordFrame, b))
			want[k] = b
		}
		for i := 0; i < n; i += 17 {
			k := ma2744Digest(i)
			f = append(f, agTomb(k, 2))
			delete(want, k)
		}
		s.auth.pubMu.Lock()
		e = s.agAppend(f, nil)
		s.auth.pubMu.Unlock()
		mustOK(t, e)
		if shape == "mixed" {
			emitLegacy(0, 196, true)
			emitLegacy(n, 144, false)
		}
	case "legacy":
		emitLegacy(0, 4352, false) // large-list fallback
	default:
		t.Fatal("wrong fixture", shape)
	}
	keys := slices.SortedFunc(maps.Keys(want), func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	readList := func() [][32]byte { k, e := s.authFiles(); mustOK(t, e); return k }
	if !slices.Equal(keys, readList()) {
		t.Fatal("legacy/grouped inventory mismatch")
	}
	runtime.GC()
	var a, b, c, d runtime.MemStats
	runtime.ReadMemStats(&a)
	t0 := time.Now()
	var out [][32]byte
	for i := 0; i < 12; i++ {
		out = readList()
	}
	listNS := time.Since(t0).Nanoseconds()
	runtime.ReadMemStats(&b)
	if !slices.Equal(out, keys) {
		t.Fatal("inventory changed over calls")
	}
	runtime.GC()
	runtime.ReadMemStats(&c)
	t0 = time.Now()
	rep, e := s.agCompact(true)
	regNS := time.Since(t0).Nanoseconds()
	runtime.ReadMemStats(&d)
	mustOK(t, e)
	if rep.Regrouped != fresh || rep.LegacyUnlinked != stale {
		t.Fatal("regrouped/stale mismatch", rep.Regrouped, fresh, rep.LegacyUnlinked, stale)
	}
	if z, e := s.authLegacyFiles(); e != nil || len(z) != 0 {
		t.Fatal("unexpected legacy remainder", len(z), e)
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	k, e := re.authFiles()
	mustOK(t, e)
	if !slices.Equal(k, keys) {
		t.Fatal("inventory mismatch after reopen")
	}
	h := sha256.New()
	repBytes, e := json.Marshal(rep)
	mustOK(t, e)
	h.Write(repBytes)
	for _, x := range keys {
		v, known, e := re.agLoadRecord(x)
		mustOK(t, e)
		if !known || !bytes.Equal(v, want[x]) {
			t.Fatal("record changed", x)
		}
		h.Write(x[:])
		h.Write(v)
	}
	paths := b9Groups(t, dir)
	slices.Sort(paths)
	for _, p := range paths {
		v, e := os.ReadFile(p)
		mustOK(t, e)
		io.WriteString(h, filepath.Base(p))
		h.Write(v)
	}
	t.Logf("MA2757 shape=%s arm=%s pair=%s list_ns=%d list_alloc=%d regroup_ns=%d regroup_alloc=%d keys=%d moved=%d stale=%d sha256=%x",
		shape, os.Getenv("MA2757_ARM"), os.Getenv("MA2757_PAIR"), listNS, b.TotalAlloc-a.TotalAlloc, regNS, d.TotalAlloc-c.TotalAlloc, len(keys), fresh, stale, h.Sum(nil))
}
