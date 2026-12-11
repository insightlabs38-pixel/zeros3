package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma1310FastReader struct{ nsReader }

func (r *ma1310FastReader) uv() uint64 {
	if len(r.b) > 0 && r.b[0] < 128 {
		v := uint64(r.b[0])
		r.b = r.b[1:]
		return v
	}
	return r.nsReader.uv()
}
func (r *ma1310FastReader) lenBytes() []byte {
	n := r.uv()
	if r.err != nil || n > uint64(len(r.b)) {
		r.fail()
		return nil
	}
	return r.take(int(n))
}
func ma1310FastTextAt(r *ma1310FastReader) nsHistoryText {
	i := r.uv()
	if i == 0 {
		return nsHistoryText{raw: r.lenBytes()}
	}
	if i > uint64(len(r.strs)) {
		r.fail()
		return nsHistoryText{}
	}
	return nsHistoryText{dict: r.strs[i-1]}
}

type ma1310FastCursor struct {
	r     ma1310FastReader
	total int
	left  int
	seq   uint64
}

func ma1310NewFastCursor(payload []byte, strs []string) (ma1310FastCursor, error) {
	c := ma1310FastCursor{r: ma1310FastReader{nsReader{b: payload, strs: strs}}}
	n := c.r.uv()
	if c.r.err != nil || n == 0 || n > uint64(len(payload)) {
		return c, errNSCorrupt
	}
	c.total, c.left = int(n), int(n)
	return c, nil
}
func (c *ma1310FastCursor) next(w *nsHistoryWire) error {
	r := &c.r
	fl := r.take(1)
	if r.err != nil {
		return r.err
	}
	w.flags = fl[0]
	c.seq += r.uv()
	w.seq = c.seq
	if w.flags&nsFlagUTC != 0 {
		sec, k := binary.Varint(r.b)
		if k < 1 {
			return errNSCorrupt
		}
		r.b = r.b[k:]
		w.archived = time.Unix(sec, int64(r.uv())).UTC()
	} else {
		w.archived = time.Time{}
		if e := w.archived.UnmarshalBinary(r.lenBytes()); e != nil {
			return e
		}
	}
	w.reason = ma1310FastTextAt(r)
	w.ctype = ma1310FastTextAt(r)
	w.digest = r.take(sha256.Size)
	w.size = int64(r.uv())
	if w.flags&nsFlagUUID != 0 {
		w.uuid = r.take(16)
	} else {
		w.uuid = r.lenBytes()
	}
	if w.flags&nsFlagETag != 0 {
		w.etag = r.take(16)
	} else {
		w.etag = r.lenBytes()
	}
	if w.flags&nsFlagVersionID == 0 {
		w.id = w.uuid
	} else if w.flags&nsFlagIDUUID != 0 {
		w.id = r.take(16)
	} else {
		w.id = r.lenBytes()
	}
	if r.err != nil || w.size < 0 {
		return errNSCorrupt
	}
	c.left--
	if c.left == 0 && len(r.b) != 0 {
		return errNSCorrupt
	}
	return nil
}
func (g *nsGen) ma1310DecodeFast(payload []byte) ([]*historyVersionEntry, error) {
	c, e := ma1310NewFastCursor(payload, g.strs)
	if e != nil {
		return nil, e
	}
	out := make([]*historyVersionEntry, 0, c.total)
	var row nsHistoryWire
	for range c.total {
		if e := c.next(&row); e != nil {
			return nil, e
		}
		out = append(out, row.reify())
	}
	return out, nil
}

func ma1310Names(t *testing.T, n int) []string {
	f, e := os.Open("../../lr430/inputs/curl-8.14.1.tar.gz")
	mustOK(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	mustOK(t, e)
	defer z.Close()
	tarReader := tar.NewReader(z)
	names := make([]string, 0, n)
	for len(names) < n {
		h, e := tarReader.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag == tar.TypeReg {
			names = append(names, fmt.Sprintf("tenant-%02d/%s", len(names)%4, h.Name))
		}
	}
	if len(names) != n {
		t.Fatal("not enough real names", len(names), n)
	}
	return names
}
func ma1310Mixed(t *testing.T, keys []string) (string, *Store) {
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for i, key := range keys {
		for j := 0; j < 2+(i%9); j++ {
			_, e = s.PutObject("b", key, []byte(fmt.Sprintf("metadata holdout %d/%d", i, j)), "text/plain", nil)
			mustOK(t, e)
		}
	}
	return root, s
}

func ma1310CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1310NamespaceVarint(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, x := range []uint64{0, 1, 127, 128, 255, 16384, 1 << 32, ^uint64(0)} {
		data := binary.AppendUvarint(nil, x)
		plain := nsReader{b: append(bytes.Clone(data), 42)}
		fast := ma1310FastReader{nsReader{b: append(bytes.Clone(data), 42)}}
		if plain.uv() != fast.uv() || !bytes.Equal(plain.b, fast.b) || (plain.err != nil) != (fast.err != nil) {
			t.Fatal("value differs", x)
		}
	}
	for _, d := range []struct {
		name           string
		keys, versions int
	}{{"wide", 128, 3}, {"deep", 56, 20}, {"curl", 128, 7}} {
		t.Run(d.name, func(t *testing.T) {
			keys := make([]string, d.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/path/object-%04d", i%4, i)
			}
			var root string
			var s *Store
			if d.name == "curl" {
				keys = ma1310Names(t, d.keys)
				root, s = ma1310Mixed(t, keys)
			} else {
				root, s = pruneFixture(t, keys, d.versions)
			}
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			s, e := OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			s.mu.Lock()
			view, release, e := s.nsHistoryView(nsKey("b", ""))
			s.mu.Unlock()
			mustOK(t, e)
			defer release()
			var rows [][]byte
			var g *nsGen
			for view.next() && len(rows) < 64 {
				if view.from >= 0 {
					continue
				}
				g = view.base.t.g
				row := bytes.Clone(view.payload)
				a, e := g.decodeHistory(row)
				mustOK(t, e)
				b, e := g.ma1310DecodeFast(row)
				mustOK(t, e)
				if !reflect.DeepEqual(a, b) {
					t.Fatal("full history changed", len(rows))
				}
				rows = append(rows, row)
			}
			mustOK(t, view.err)
			if len(rows) < 32 {
				t.Fatal("too few persisted histories", len(rows))
			}
			for pair := range 8 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, start := ma1310CPU(), time.Now()
					total := 0
					for range 72 {
						for _, row := range rows {
							var got []*historyVersionEntry
							var e error
							if mode == 0 {
								got, e = g.decodeHistory(row)
							} else {
								got, e = g.ma1310DecodeFast(row)
							}
							mustOK(t, e)
							total += len(got)
						}
					}
					ns, elapsed := ma1310CPU()-cpu, time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("lane=%s pair=%d mode=%d rows=%d versions=%d cpu=%d wall=%d alloc=%d mallocs=%d",
						d.name, pair, mode, len(rows), total, ns, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
