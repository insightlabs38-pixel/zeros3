package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type ma86FactsIO struct {
	ma86Source
	loads, bytes int
}

func (s *ma86FactsIO) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	n, e := s.ma86Source.ReadAt(id, p, off)
	s.loads++
	s.bytes += n
	return n, e
}
func ma86FactsDAG(t testing.TB, n int) (*repEnv, [32]byte, *ma86FactsIO) {
	t.Helper()
	d, e := os.ReadFile(filepath.Join(os.Getenv("MA86_ASSETS"), "rocksdb_lz4_small.sst"))
	if e != nil {
		t.Fatal(e)
	}
	child, _ := ma86Bridge(t, d)
	store := child.env.Src.(ma86Source)
	var out repObject
	out.Kind = repKindConcat
	out.Size = child.Rep.Size*2 + int64(8*n)
	out.Members = append(out.Members, repMember{Role: repDerived, Child: child.ID, SHA: sha256.Sum256(d), Size: child.Rep.Size})
	for i := 0; i < n; i++ {
		data := binary.LittleEndian.AppendUint64(nil, uint64(i))
		sha := sha256.Sum256(data)
		store[sha] = data
		obj := repObject{Kind: repKindConcat, Size: 8, Members: []repMember{{Role: repStored, SHA: sha, Size: 8}}}
		enc, e := obj.marshal()
		if e != nil {
			t.Fatal(e)
		}
		id := sha256.Sum256(enc)
		store[id] = enc
		out.Members = append(out.Members, repMember{Role: repDerived, Child: id, SHA: sha, Size: 8})
	}
	out.Members = append(out.Members, repMember{Role: repDerived, Child: child.ID, SHA: sha256.Sum256(d), Size: child.Rep.Size})
	enc, e := out.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := sha256.Sum256(enc)
	store[id] = enc
	io := &ma86FactsIO{ma86Source: store}
	return &repEnv{Src: io, Limits: repProdLimits}, id, io
}
func TestMA86Facts(t *testing.T) {
	for _, n := range []int{1, 641, 16500} {
		env, id, reader := ma86FactsDAG(t, n)
		a, e := ma86ReferenceReplay(env, id)
		if e != nil {
			t.Fatal(e)
		}
		previous, work := reader.loads, reader.bytes
		reader.loads, reader.bytes = 0, 0
		b, e := env.replayNeeds(id)
		if e != nil || a != b || !b.hard || b.codec {
			t.Fatalf("facts differed: %+v %+v %v", a, b, e)
		}
		t.Logf("facts DAG=%d calls=%d/%d bytes=%d/%d", n, previous, reader.loads, work, reader.bytes)
		if n < 16300 && reader.loads*2 != previous {
			t.Fatal("second-pass reads persisted")
		}
		if n > 16384 && (reader.loads <= n || reader.loads >= previous) {
			t.Fatal("bounded fallback not exercised")
		}
		original := reader.ma86Source[id]
		reader.ma86Source[id] = append(append([]byte(nil), original...), 0)
		if _, e = env.replayNeeds(id); !errors.Is(e, errRepMismatch) {
			t.Fatalf("did not freshly verify root: %v", e)
		}
	}
}
func BenchmarkMA86Facts(b *testing.B) {
	env, id, r := ma86FactsDAG(b, 641)
	for _, q := range []struct {
		name string
		f    func() (repReplayNeeds, error)
	}{{"two-pass", func() (repReplayNeeds, error) { return ma86ReferenceReplay(env, id) }}, {"bounded-facts", func() (repReplayNeeds, error) { return env.replayNeeds(id) }}} {
		b.Run(q.name, func(b *testing.B) {
			b.ReportAllocs()
			r.loads, r.bytes = 0, 0
			for i := 0; i < b.N; i++ {
				if _, e := q.f(); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportMetric(float64(r.loads)/float64(b.N), "rep-reads/op")
			b.ReportMetric(float64(r.bytes)/float64(b.N), "rep-B/op")
		})
	}
}
