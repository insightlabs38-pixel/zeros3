package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
			b.ReportAllocs()
			for b.Loop() {
				mem := map[[32]byte][]byte{}
				root, c, e := store.spliceConstruct(man, bytes.NewReader(data), 0, mem, splOpts{hard: true}, nil)
				m72OK(b, e)
				if id != ([32]byte{}) && id != root.Rep {
					b.Fatal("representation changed across builds")
				}
				id = root.Rep
				c.close()
			}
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
