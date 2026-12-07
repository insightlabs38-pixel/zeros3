package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"runtime"
	"testing"
	"time"
)

func TestMA414StoredZipWriter(t *testing.T) {
	for _, shape := range []string{"large", "many", "mixed"} {
		t.Run(shape, func(t *testing.T) {
			var archive bytes.Buffer
			zw := zip.NewWriter(&archive)
			sizes := []int{22 << 20}
			if shape != "large" {
				sizes = []int{3 << 20, 4 << 20, 9 << 20, 2 << 20, 4 << 20}
			}
			for i, size := range sizes {
				f, e := zw.CreateHeader(&zip.FileHeader{Method: zip.Store, Name: fmt.Sprintf("stored-%d", i)})
				if e != nil {
					t.Fatal(e)
				}
				if _, e = f.Write(b7Rand(uint64(414+i), size)); e != nil {
					t.Fatal(e)
				}
				if shape == "mixed" {
					d, e := zw.Create(fmt.Sprintf("encoded-%d.txt", i))
					if e != nil {
						t.Fatal(e)
					}
					if _, e = d.Write(b5Text(uint64(4140+i), 110<<10)); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e := zw.Close(); e != nil {
				t.Fatal(e)
			}
			wire := archive.Bytes()
			want := sha256.Sum256(wire)
			l := newAuthLab(t)
			var id, body [32]byte
			for i, stream := range []bool{false, true, true, false, false, true} {
				b := l.s.newRepBuilder(int64(len(wire)), nil, nil)
				b.depth = 1
				b.canon = &repCanon{}
				b.sink.Abort()
				b.src.mem = map[[32]byte][]byte{}
				b.sink = b.newSink()
				run := b.ma414Original
				if stream {
					run = b.encodeZip
				}
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				r, e := run(bytes.NewReader(wire), int64(len(wire)))
				duration := time.Since(start)
				runtime.ReadMemStats(&z)
				if e != nil {
					b.close()
					b.canon.close()
					t.Fatal(e)
				}
				rid, e := b.finishRep(r)
				if e != nil {
					b.close()
					b.canon.close()
					t.Fatal(e)
				}
				if i == 0 {
					id, body = rid, b.canon.SHA
				} else if id != rid || body != b.canon.SHA {
					t.Fatal("recipe or semantic body changed")
				}
				newN, newSum, e := b.env.reconstruct(rid, io.Discard)
				if e != nil || newN != int64(len(wire)) || newSum != want {
					t.Fatal("reconstruct differs", e, newN)
				}
				t.Logf("MA414 shape %s streaming %t trial %d zip_B %d canon_B %d encode_us %d encode_alloc_B %d", shape, stream, i, len(wire), b.canon.Size, duration.Microseconds(), z.TotalAlloc-a.TotalAlloc)
				b.canon.close()
				b.close()
			}
		})
	}
}

type ma414Partial struct {
	r      *bytes.Reader
	failAt int64
}

func (p ma414Partial) ReadAt(b []byte, off int64) (int, error) {
	if off <= p.failAt && off+int64(len(b)) > p.failAt {
		n, _ := p.r.ReadAt(b[:p.failAt-off], off)
		return n, io.ErrUnexpectedEOF
	}
	return p.r.ReadAt(b, off)
}
func TestMA414StoredZipReadFailure(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, e := zw.CreateHeader(&zip.FileHeader{Name: "full.bin", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(b7Rand(4144, 1200<<10)); e != nil {
		t.Fatal(e)
	}
	if e = zw.Close(); e != nil {
		t.Fatal(e)
	}
	l := newAuthLab(t)
	for _, newer := range []bool{false, true} {
		b := l.s.newRepBuilder(int64(buf.Len()), nil, nil)
		b.depth = 1
		b.canon = &repCanon{}
		run := b.ma414Original
		if newer {
			run = b.encodeZip
		}
		_, e := run(ma414Partial{bytes.NewReader(buf.Bytes()), 1100 << 10}, int64(buf.Len()))
		if e == nil || b.canon.File != nil {
			t.Fatalf("a failed stored read published canonical output: newer=%t err=%v", newer, e)
		}
		b.canon.close()
		b.close()
	}
}
