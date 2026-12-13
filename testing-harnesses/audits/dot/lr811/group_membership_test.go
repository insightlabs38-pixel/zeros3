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
	"testing"
	"time"
)

func lr811OldSet(t *testing.T, s *Store) (rows, capacity, distinct, keys int) {
	t.Helper()
	_, _, e := s.agLive()
	mustOK(t, e)
	m := &s.auth.ag
	m.mu.RLock()
	defer m.mu.RUnlock()
	inferred := map[[32]byte]map[uint64]bool{}
	for _, g := range m.groups {
		raw, e := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		mustOK(t, e)
		frames, _, _, damage := agScan(raw, g.seq, agHeaderLen)
		if len(damage) != 0 {
			t.Fatal("unexpected bad record group", g.seq)
		}
		for _, e := range frames {
			if m.win[e.sha] == e.loc {
				continue
			}
			if inferred[e.sha] == nil {
				inferred[e.sha] = map[uint64]bool{}
			}
			inferred[e.sha][g.seq] = true
		}
	}
	if len(inferred) != len(m.older) {
		t.Fatal("history keys disagree", len(inferred), len(m.older))
	}
	for sha, q := range m.older {
		rows += len(q)
		capacity += cap(q) * 8
		actual := map[uint64]bool{}
		for _, v := range q {
			actual[v] = true
		}
		if !maps.Equal(inferred[sha], actual) {
			t.Fatal("older set differs for", sha)
		}
		distinct += len(actual)
	}
	return rows, capacity, distinct, len(inferred)
}

func TestLR811MembershipNative(t *testing.T) {
	shape := os.Getenv("LR811_SHAPE")
	if shape == "" {
		t.Skip("paired native fixture only")
	}
	b9Grouped(t, 24<<10)
	const keys, generations = 384, 24
	f := make([][]byte, 0, keys*generations)
	wanted := map[[32]byte][]byte{}
	makeOne := func(i, g int) {
		id := ma2744Digest(i)
		pieces := make([]authPiece, 1+i%4)
		for j := range pieces {
			pieces[j] = authPiece{SHA: ma2744Digest(844000 + i*11 + j), Len: 512}
		}
		rec := &authRecord{SHA: id, Gen: uint64(g + 1), Size: int64(len(pieces)) * 512, Form: authFormPin, Pieces: pieces}
		raw, e := rec.marshal()
		mustOK(t, e)
		f = append(f, agFrame(agRecordFrame, raw))
		wanted[id] = raw
	}
	switch shape {
	case "burst":
		for i := range keys {
			for g := range generations {
				makeOne(i, g)
			}
		}
	case "stripe":
		for low := 0; low < generations; low += 4 {
			for i := range keys {
				for g := low; g < low+4; g++ {
					makeOne(i, g)
				}
			}
		}
	case "wave":
		for g := range generations {
			for i := range keys {
				makeOne(i, g)
			}
		}
	default:
		t.Fatal("wrong history shape", shape)
	}
	for i := 0; i < keys; i += 7 {
		k := ma2744Digest(i)
		f = append(f, agTomb(k, generations+1))
		delete(wanted, k)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	c0, start := df72CPU(), time.Now()
	s.auth.pubMu.Lock()
	e = s.agAppend(f, nil)
	s.auth.pubMu.Unlock()
	appendNS, appendCPU := time.Since(start).Nanoseconds(), (df72CPU() - c0).Nanoseconds()
	runtime.ReadMemStats(&b)
	mustOK(t, e)
	rows, cap, distinct, keyN := lr811OldSet(t, s)
	if ma := os.Getenv("LR811_MODE"); ma == "coalesce" && shape != "wave" && rows >= keys*generations/2 {
		t.Fatal("same-group history did not coalesce", rows, distinct)
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	r2, c2, d2, k2 := lr811OldSet(t, s)
	if r2 != rows || d2 != distinct || k2 != keyN {
		t.Fatal("reopen changed membership", r2, rows, d2, distinct, k2, keyN)
	}
	start = time.Now()
	rep, e := s.agCompact(false)
	compactNS := time.Since(start).Nanoseconds()
	mustOK(t, e)
	if rep.Compacted == 0 {
		t.Fatal("did not compact")
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	h := sha256.New()
	bin, e := json.Marshal(rep)
	mustOK(t, e)
	h.Write(bin)
	dpath := filepath.Join(dir, "bodies", agDirName)
	files, e := os.ReadDir(dpath)
	mustOK(t, e)
	for _, p := range files {
		if !p.IsDir() {
			raw, e := os.ReadFile(filepath.Join(dpath, p.Name()))
			mustOK(t, e)
			if len(raw) >= agHeaderLen && string(raw[:4]) == agMagic {
				io.WriteString(h, p.Name())
				h.Write(raw)
			}
		}
	}
	for i := range keys {
		id := ma2744Digest(i)
		data, _, e := re.agLoadRecord(id)
		mustOK(t, e)
		if !bytes.Equal(data, wanted[id]) {
			t.Fatal("winner or tomb differed", i)
		}
	}
	t.Logf("LR811 shape=%s arm=%s pair=%s keys=%d refs=%d distinct=%d cap_bytes=%d reload_cap=%d append_ns=%d cpu_ns=%d alloc=%d compact_ns=%d sha256=%x",
		shape, os.Getenv("LR811_MODE"), os.Getenv("LR811_PAIR"), keyN, rows, distinct, cap, c2, appendNS, appendCPU, b.TotalAlloc-a.TotalAlloc, compactNS, h.Sum(nil))
}
