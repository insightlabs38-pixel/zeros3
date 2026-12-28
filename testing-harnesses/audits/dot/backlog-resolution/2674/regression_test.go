package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type graphRow2674 struct {
	key    [32]byte
	count  uint32
	length int64
	id     [16]byte
	aux    uint64
}

func rows2674(t *rcTable, ids bool) []graphRow2674 {
	out := make([]graphRow2674, 0, t.live)
	for i, k := range t.keys {
		if t.cnt[i] == 0 {
			continue
		}
		r := graphRow2674{key: k, count: t.cnt[i]}
		if ids {
			r.id = t.ids[i]
			r.aux = t.aux[i]
		} else {
			r.length = t.lens[i]
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b graphRow2674) int { return bytes.Compare(a.key[:], b.key[:]) })
	return out
}
func encode2674(rows []graphRow2674, ids bool) []byte {
	out := binary.AppendUvarint(nil, uint64(len(rows)))
	var prev [32]byte
	for i, r := range rows {
		n := 0
		if i > 0 {
			for n < 32 && r.key[n] == prev[n] {
				n++
			}
		}
		out = append(out, byte(n))
		out = append(out, r.key[n:]...)
		out = binary.AppendUvarint(out, uint64(r.count))
		if ids {
			out = append(out, r.id[:]...)
			out = binary.AppendUvarint(out, r.aux)
		} else {
			out = binary.AppendVarint(out, r.length)
		}
		prev = r.key
	}
	return out
}
func decode2674(data []byte, ids bool) (*rcTable, error) {
	r := bytes.NewReader(data)
	n, e := binary.ReadUvarint(r)
	if e != nil || n > 1000000 {
		return nil, fmt.Errorf("count")
	}
	t := newRCTable(int(n), ids)
	var prev [32]byte
	for i := uint64(0); i < n; i++ {
		z, e := r.ReadByte()
		if e != nil || z >= 32 {
			return nil, fmt.Errorf("prefix")
		}
		key := prev
		if _, e = io.ReadFull(r, key[z:]); e != nil {
			return nil, e
		}
		if i > 0 && bytes.Compare(key[:], prev[:]) <= 0 {
			return nil, fmt.Errorf("order")
		}
		count, e := binary.ReadUvarint(r)
		if e != nil || count == 0 || count > 1<<32-1 {
			return nil, fmt.Errorf("count")
		}
		j := t.slot(key)
		t.cnt[j] = uint32(count)
		t.live++
		if ids {
			if _, e = io.ReadFull(r, t.ids[j][:]); e != nil {
				return nil, e
			}
			t.aux[j], e = binary.ReadUvarint(r)
			if e != nil {
				return nil, e
			}
		} else {
			t.lens[j], e = binary.ReadVarint(r)
			if e != nil || t.lens[j] < 0 {
				return nil, fmt.Errorf("length")
			}
		}
		prev = key
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return t, nil
}
func flate2674(data []byte, level int) ([]byte, error) {
	var out bytes.Buffer
	w, e := flate.NewWriter(&out, level)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(data); e != nil {
		return nil, e
	}
	e = w.Close()
	return out.Bytes(), e
}
func TestBacklogGraphCheckpointEconomics2674(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	var staged []TransactionChange
	var keys []string
	var data [][]byte
	flush := func() {
		if len(staged) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
			must(e)
			staged = nil
		}
	}
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 4096 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 8192 {
			return nil
		}
		k, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, k)
		data = append(data, v)
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
		if len(staged) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	if len(keys) < 1024 {
		t.Fatal("actual source workload", len(keys))
	}
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	for i := 0; i < 128; i++ {
		_, e = s.PutObject("fixture", keys[i], append(bytes.Clone(data[i]), []byte("\n// later revision\n")...), "", nil)
		must(e)
	}
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	mark := func(ss *Store) ([]graphRow2674, []graphRow2674, time.Duration) {
		t.Helper()
		at := time.Now()
		rep, e := ss.maintainOnline(t.Context(), MaintOptions{reuse: true, Wait: time.Second})
		must(e)
		wall := time.Since(at)
		if !rep.LiveSetOK || ss.graph == nil {
			t.Fatal("actual graph", rep.GraphMark, rep.Issues)
		}
		g := ss.graph
		g.mu.RLock()
		defer g.mu.RUnlock()
		t.Logf("actual graph mark=%s seq=%d roots=%d graph bytes=%d chunks=%d manifests=%d", rep.GraphMark, g.seq, g.roots, g.bytes(), g.chunks.live, g.mans.live)
		return rows2674(g.chunks, false), rows2674(g.mans, true), wall
	}
	c, m, first := mark(s)
	for _, arm := range []struct {
		name string
		rows []graphRow2674
		ids  bool
	}{{"chunks", c, false}, {"manifests", m, true}} {
		at := time.Now()
		raw := encode2674(arm.rows, arm.ids)
		encode := time.Since(at)
		at = time.Now()
		decoded, e := decode2674(raw, arm.ids)
		must(e)
		decode := time.Since(at)
		if !slices.Equal(arm.rows, rows2674(decoded, arm.ids)) {
			t.Fatal("exact rc table")
		}
		one, e := flate2674(raw, flate.BestSpeed)
		must(e)
		six, e := flate2674(raw, 6)
		must(e)
		t.Logf("counts-only %s live=%d raw=%d flate1=%d flate6=%d native reconstruct memory=%d encode=%s decode=%s", arm.name, len(arm.rows), len(raw), len(one), len(six), decoded.bytes(), encode, decode)
	}
	must(s.Close())
	s, e = openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	defer s.Close()
	cc, mm, second := mark(s)
	if !slices.Equal(c, cc) || !slices.Equal(m, mm) {
		t.Fatal("actual full native restart graph counts differ")
	}
	t.Logf("actual source keys=%d full graph rebuild first=%s reopen=%s; counts-only lower bound", len(keys), first, second)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
