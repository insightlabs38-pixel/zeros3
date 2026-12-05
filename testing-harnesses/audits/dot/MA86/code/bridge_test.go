package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type ma86Source map[[32]byte][]byte

func (s ma86Source) Size(id [32]byte) (int64, error) {
	v, ok := s[id]
	if !ok {
		return 0, errRepMissing
	}
	return int64(len(v)), nil
}
func (s ma86Source) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	v, ok := s[id]
	if !ok {
		return 0, errRepMissing
	}
	if off < 0 || off > int64(len(v)) {
		return 0, io.EOF
	}
	n := copy(p, v[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func ma86Bridge(t testing.TB, data []byte) (*repCall, *repSSRecipe) {
	t.Helper()
	z, e := ma86Encode(data, repSSFormUKV)
	if e != nil {
		t.Fatal(e)
	}
	r, e := repSSParseRecipe(z.recipe, repStructuredSSTLimits())
	if e != nil {
		t.Fatal(e)
	}
	bodyEnd := len(z.recipe) - len(r.Digests)*sha256.Size
	object := &repObject{Kind: repKindSST, Size: int64(len(data)), Recipe: z.recipe[:bodyEnd:bodyEnd]}
	for _, id := range r.Digests {
		object.Members = append(object.Members, repMember{Role: repStored, SHA: id, Size: int64(len(z.blobs[id]))})
	}
	raw, e := object.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := sha256.Sum256(raw)
	z.blobs[id] = raw
	env := &repEnv{Src: ma86Source(z.blobs), Limits: repProdLimits}
	c, e := env.open(id)
	if e != nil {
		t.Fatal(e)
	}
	return c, r
}

func TestMA86Bridge(t *testing.T) {
	for _, name := range []string{"go-plain-1.sst", "sqlite-zstd-1.sst", "rocksdb_lz4_small.sst"} {
		data, e := os.ReadFile(filepath.Join(os.Getenv("MA86_ASSETS"), name))
		if e != nil {
			t.Fatal(e)
		}
		call, r := ma86Bridge(t, data)
		h := sha256.New()
		qs := ma86Queries(r)
		for _, q := range qs {
			if q.n < 0 {
				q.n = int64(len(data)) - q.off
			}
			got, st, e := repSCReadSSTRange(call, q.off, q.n)
			end := min(int64(len(data)), q.off+q.n)
			if e != nil || !bytes.Equal(got, data[q.off:end]) {
				t.Fatalf("%s %v: %v", name, q, e)
			}
			fmt.Fprintf(h, "%x %d %d %d %d;", sha256.Sum256(got), st.Bytes, st.Components, st.Records, st.Blocks)
		}
		t.Logf("bridge %s query=%x cells=%d", name, h.Sum(nil), len(qs))
	}
}
func BenchmarkMA86Bridge(b *testing.B) {
	for _, name := range []string{"go-plain-1.sst", "sqlite-zstd-1.sst"} {
		data, e := os.ReadFile(filepath.Join(os.Getenv("MA86_ASSETS"), name))
		if e != nil {
			b.Fatal(e)
		}
		c, _ := ma86Bridge(b, data)
		for _, q := range []struct {
			name   string
			off, n int64
		}{{"head", 0, 4096}, {"tail", int64(len(data)) - 32, 32}} {
			b.Run(name+"/"+q.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					got, _, e := repSCReadSSTRange(c, q.off, q.n)
					if e != nil || !bytes.Equal(got, data[q.off:q.off+q.n]) {
						b.Fatal("exact bridge differs", e)
					}
				}
			})
		}
	}
}
func BenchmarkMA86Logical(b *testing.B) {
	for _, name := range []string{"go-plain-1.sst", "sqlite-zstd-1.sst"} {
		data, e := os.ReadFile(filepath.Join(os.Getenv("MA86_ASSETS"), name))
		if e != nil {
			b.Fatal(e)
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			var a, n int64
			for j := 0; j < b.N; j++ {
				z, e := ma86Encode(data, repSSFormUKV)
				if e != nil {
					b.Fatal(e)
				}
				a += z.in.calls
				n += z.in.n
			}
			b.ReportMetric(float64(a)/float64(b.N), "source-calls/op")
			b.ReportMetric(float64(n)/float64(b.N), "source-B/op")
		})
	}
}
func TestMA86Budget(t *testing.T) {
	w := newRepDecodeWork(math.MaxInt64)
	if w.maxBytes != math.MaxInt64 {
		t.Fatal("max cap must saturate")
	}
	if e := w.reserveBytes(math.MaxInt64 - 1); e != nil {
		t.Fatal(e)
	}
	var g sync.WaitGroup
	var accepted int
	var m sync.Mutex
	for i := 0; i < 32; i++ {
		g.Add(1)
		go func() {
			defer g.Done()
			if e := w.reserveBytes(1); e == nil {
				m.Lock()
				accepted++
				m.Unlock()
			} else if !errors.Is(e, errRepLimit) {
				t.Errorf("wrong bound: %v", e)
			}
		}()
	}
	g.Wait()
	if accepted != 1 || w.bytes.Load() != math.MaxInt64 {
		t.Fatal("changed byte bound", accepted, w.bytes.Load())
	}
	if e := w.step(1 << 20); e != nil {
		t.Fatal(e)
	}
	if e := w.step(1); !errors.Is(e, errRepLimit) {
		t.Fatal("changed step bound", e)
	}
	r := newRepDecodeWork(0)
	r.metadata.Store(64 << 20)
	if e := r.enterMetadata(&repObject{Recipe: []byte{1}}); !errors.Is(e, errRepLimit) {
		t.Fatal("changed metadata bound", e)
	}
}
func TestMA86NativeSigned(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	s.rep.hardCodecs.Store(true)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	assets := []string{"go-plain-1.sst", "sqlite-zstd-1.sst", "rocksdb_lz4_small.sst"}
	values := map[string][]byte{}
	for _, k := range assets {
		b, e := os.ReadFile(filepath.Join(os.Getenv("MA86_ASSETS"), k))
		if e != nil {
			t.Fatal(e)
		}
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e != nil {
			t.Fatal(e)
		}
		entry, e := s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		if e != nil {
			t.Fatal(e)
		}
		r, e := s.loadRepRoot(entry.manifestUUID)
		if e != nil {
			t.Fatalf("SST %s: %v", k, e)
		}
		src := s.newRepSource(r.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		c, e := env.open(r.Rep)
		if e != nil || c.Rep.Kind != repKindSST {
			t.Fatalf("SST kind %s: %v", k, e)
		}
		t.Logf("root %s id=%x recipe=%x members=%d", k, r.Rep, sha256.Sum256(c.Rep.Recipe), len(c.Rep.Members))
		src.close()
		values[k] = b
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.setRepMode(repModePrefer)
	s.rep.hardCodecs.Store(true)
	if proof, e := s.Verify(true); e != nil || !proof.OK() {
		t.Fatalf("deep verification: %v %v", e, proof.Issues)
	}
	c := Credentials{AccessKeyID: "fixture-ma86", SecretAccessKey: "fixture-only-key"}
	srv := NewServer(s, c, "us-east-1")
	for _, k := range assets {
		p := values[k]
		for _, q := range [][2]int{{0, len(p)}, {0, 4096}, {len(p) / 2, len(p)/2 + 4096}, {len(p) - 32, len(p)}} {
			r := httptest.NewRequest("GET", "/b/"+k, nil)
			want := 200
			if q != [2]int{0, len(p)} {
				r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", q[0], q[1]-1))
				want = 206
			}
			if e = signSigV4Request(r, c, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
				t.Fatal(e)
			}
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code != want || !bytes.Equal(w.Body.Bytes(), p[q[0]:q[1]]) {
				t.Fatalf("signed %s %v status=%d", k, q, w.Code)
			}
			t.Logf("signed %s %d-%d hash=%x", k, q[0], q[1], sha256.Sum256(w.Body.Bytes()))
		}
	}
}
