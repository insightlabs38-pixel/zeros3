package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMA72SpeculativeEnd(t *testing.T) {
	x := m72Synthetic(t, 1024, 128, 2048)
	a, n := int64(125), int64(128)
	x.m.limit = a + n
	x.m.reset()
	var out bytes.Buffer
	x.read(t, a, n, &out)
	t.Logf("exact body verification at readable end: bytes=%d calls=%d", x.m.body, x.m.calls)
	x.m.limit = a + n - 1
	x.c.work = nil
	out.Reset()
	if e := spliceReadRange(x.c, a, n, &out); e == nil {
		t.Fatal("required source byte failure was ignored")
	}
}
func BenchmarkMA72Construct(b *testing.B) {
	for _, shape := range []string{"tar", "lz4", "sst"} {
		b.Run(shape, func(b *testing.B) {
			var data []byte
			if shape == "tar" {
				data = m72Tar(b)
			} else {
				f := map[string]string{"lz4": "pa_lz4_raw.parquet", "sst": "rocksdb_lz4_small.sst"}[shape]
				var e error
				data, e = os.ReadFile(filepath.Join(os.Getenv("MA72_FIXTURES"), f))
				m72OK(b, e)
			}
			store, e := OpenStore(b.TempDir())
			m72OK(b, e)
			b.Cleanup(func() { store.Close() })
			man := manifestV1{ManifestUUID: "build-" + shape, TotalLength: int64(len(data)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
			var id [32]byte
			in := &m72Input{ReaderAt: bytes.NewReader(data)}
			b.ReportAllocs()
			for b.Loop() {
				mem := map[[32]byte][]byte{}
				root, c, e := store.spliceConstruct(man, in, 0, mem, splOpts{hard: true, shared: map[[32]byte]bool{}}, nil)
				m72OK(b, e)
				if id != ([32]byte{}) && id != root.Rep {
					b.Fatal("representation changed across builds")
				}
				id = root.Rep
				c.close()
			}
			b.ReportMetric(float64(in.n.Load())/float64(b.N), "inputB/op")
			b.ReportMetric(float64(in.c.Load())/float64(b.N), "inputCalls/op")
			b.Logf("rep=%x", id)
		})
	}
}

type m72Short struct{}

func (m72Short) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }

func TestMA72ShortWriter(t *testing.T) {
	for _, shape := range []string{"copy", "snappy", "zstd"} {
		t.Run(shape, func(t *testing.T) {
			var x m72Case
			if shape == "copy" {
				x = m72Synthetic(t, 512, 128, 8192)
			} else {
				x = m72Native(t, shape)
			}
			var at int64
			for _, s := range x.tab.segs {
				if shape == "copy" || s.kind == splPage {
					at = s.out + 1
					break
				}
			}
			if e := spliceReadRange(x.c, at, 23, m72Short{}); e == nil || !errors.Is(e, io.ErrShortWrite) {
				t.Fatalf("short write returned %v", e)
			}
		})
	}
}
func TestMA72RangeBounds(t *testing.T) {
	x := m72Synthetic(t, 512, 128, 8192)
	for _, q := range [][2]int64{{-1, 2}, {int64(len(x.raw)) + 1, 0}, {0, -1}, {int64(len(x.raw)) - 2, 3}} {
		if e := spliceReadRange(x.c, q[0], q[1], io.Discard); !errors.Is(e, errRepLimit) {
			t.Fatalf("range %v: %v", q, e)
		}
	}
}

func TestMA72BodyWindowEdges(t *testing.T) {
	data := m72Pattern(256<<10, 31)
	for _, sample := range [][2]int64{{0, 256 << 10}, {144 << 10, 256 << 10}, {0, 144 << 10}} {
		limit, size := sample[0], sample[1]
		m := &m72Meter{ReaderAt: bytes.NewReader(data), limit: limit}
		w := splBodyWindow{src: m, size: size}
		first := make([]byte, 1)
		n, e := w.ReadAt(first, 0)
		if e != nil || n != 1 || first[0] != data[0] {
			t.Fatal("initial window differs")
		}
		out := make([]byte, 32<<10)
		a := int64(112 << 10)
		n, e = w.ReadAt(out, a)
		if e != nil || n != len(out) || !bytes.Equal(out, data[a:a+int64(len(out))]) {
			t.Fatalf("crossing range wrong: %d %v", n, e)
		}
		t.Logf("crossing readable_end=%d window_limit=%d body=%d calls=%d", limit, size, m.body, m.calls)
		n, e = w.ReadAt(out[:19], 2)
		if e != nil || n != 19 || !bytes.Equal(out[:19], data[2:21]) {
			t.Fatal("backward exact read differs")
		}
	}
}

type m72Input struct {
	io.ReaderAt
	n, c atomic.Int64
}

func (m *m72Input) ReadAt(buf []byte, off int64) (int, error) {
	n, e := m.ReaderAt.ReadAt(buf, off)
	m.n.Add(int64(n))
	m.c.Add(1)
	return n, e
}

func TestMA72WindowRace(t *testing.T) {
	x := m72Synthetic(t, 2048, 128, 2048)
	env := *x.c.env
	body := x.c.Rep.Members[len(x.c.Rep.Members)-1]
	src := x.m.ReaderAt
	env.Body = func(id [32]byte, n int64) (io.ReaderAt, error) {
		if id != body.SHA || n != body.Size {
			return nil, errRepMissing
		}
		return src, nil
	}
	env.Cache = newRepReadCache(8 << 20)
	var wg sync.WaitGroup
	es := make(chan error, 12)
	for j := 0; j < 12; j++ {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			c, e := env.open(x.c.ID)
			if e != nil {
				es <- e
				return
			}
			var b bytes.Buffer
			for i := 0; i < 130; i++ {
				off := int64((i*779 + j*213) % (len(x.raw) - 8192))
				n := int64(17 + i%511)
				b.Reset()
				c.work = nil
				if e := spliceReadRange(c, off, n, &b); e != nil {
					es <- e
					return
				}
				if !bytes.Equal(b.Bytes(), x.raw[off:off+n]) {
					es <- fmt.Errorf("wrong %d+%d", off, n)
					return
				}
			}
		}(j)
	}
	wg.Wait()
	close(es)
	for e := range es {
		t.Fatal(e)
	}
}
