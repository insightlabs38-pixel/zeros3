package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type writer234Event struct {
	align bool
	n     int64
	data  []byte
}
type writer234Events struct{ ev []writer234Event }

func (w *writer234Events) align(n int64) { w.ev = append(w.ev, writer234Event{align: true, n: n}) }
func (w *writer234Events) Write(p []byte) (int, error) {
	w.ev = append(w.ev, writer234Event{data: bytes.Clone(p)})
	return len(p), nil
}

// This independent reference borrows only a synchronous CAS batch input.
// All partial/unaligned pieces use the existing writer, as would every sink.
func writer234Direct(w *authPieceWriter, p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 && w.err == nil {
		if len(w.buf) == 0 && len(p) >= xdPieceSize && w.sink == nil {
			q := p[:xdPieceSize]
			p = p[xdPieceSize:]
			var sum [32]byte
			if w.b == nil {
				sum = sha256.Sum256(q)
			} else {
				if w.err = authFaultAt("pieces-write"); w.err == nil {
					sum, w.err = w.b.Add(q)
				}
			}
			if w.err != nil {
				w.buf = append(w.buf[:0], q...)
				break
			}
			w.ps = append(w.ps, authPiece{sum, int64(len(q))})
			w.n += int64(len(q))
			continue
		}
		n := min(xdPieceSize-len(w.buf), len(p))
		_, _ = w.Write(p[:n])
		p = p[n:]
	}
	return total - len(p), w.err
}
func writer234Replay(t *testing.T, w *authPieceWriter, events []writer234Event, direct bool) []authPiece {
	t.Helper()
	for _, e := range events {
		if e.align {
			w.align(e.n)
			continue
		}
		var n int
		var err error
		if direct {
			n, err = writer234Direct(w, e.data)
		} else {
			n, err = w.Write(e.data)
		}
		if err != nil || n != len(e.data) {
			t.Fatal(n, err)
		}
	}
	ps, e := w.finish()
	if e != nil {
		t.Fatal(e)
	}
	return ps
}
func TestBacklogWriter234Staging(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_234_ROOT")
	for _, v := range []struct{ name, a, b string }{
		{"gzip", "ext94/exact-image-cache/a1.ext4.gz", "ext94/exact-image-cache/a3.ext4.gz"},
		{"elf", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.1.0.elf"},
	} {
		t.Run(v.name, func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(root, v.a))
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, v.b))
			if e != nil {
				t.Fatal(e)
			}
			ap, bp := dwDcore_mem(a), dwDcore_mem(b)
			wp := authWParams(2, int64(len(a)))
			wp.Coded = true
			idx, e := dwDcoreBuildWIndex(ap, int64(len(a)), wp.Anchor, wp.Workers, nil)
			if e != nil {
				t.Fatal(e)
			}
			ev := new(writer234Events)
			st, e := dwDcoreWEncode(ev, bp, int64(len(b)), ap, int64(len(a)), idx, wp)
			if e != nil {
				t.Fatal(e)
			}
			want := writer234Replay(t, &authPieceWriter{buf: make([]byte, 0, xdPieceSize)}, ev.ev, false)
			for rep := 0; rep < 3; rep++ {
				for _, direct := range []bool{rep%2 == 1, rep%2 == 0} {
					dir, e := os.MkdirTemp(root, "auth234-")
					if e != nil {
						t.Fatal(e)
					}
					func() {
						defer os.RemoveAll(dir)
						s, e := OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						defer s.Close()
						for _, warm := range []bool{false, true} {
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							done := s.beginOp()
							w := s.newAuthPieceWriter()
							got := writer234Replay(t, w, ev.ev, direct)
							w.abort()
							done()
							wall := time.Since(at)
							runtime.ReadMemStats(&z)
							if !reflect.DeepEqual(got, want) {
								t.Fatal("piece sequence")
							}
							for _, p := range got {
								q, e := s.casRead(p.SHA)
								if e != nil || int64(len(q)) != p.Len || sha256.Sum256(q) != p.SHA {
									t.Fatal("read exact", e)
								}
							}
							t.Logf("family=%s rep=%d direct=%t warm=%t bytes=%d pieces=%d wall=%s alloc=%d", v.name, rep, direct, warm, st.RecordBytes, len(got), wall, z.TotalAlloc-a.TotalAlloc)
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						for _, p := range want {
							q, e := s.casRead(p.SHA)
							if e != nil || sha256.Sum256(q) != p.SHA {
								t.Fatal("reopen exact", e)
							}
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					}()
				}
			}
		})
	}
}
func TestBacklogWriter234PartialFailure(t *testing.T) {
	fail := errors.New("test I/O failure")
	for _, fill := range []int{0, 13, xdPieceSize - 1} {
		for _, direct := range []bool{false, true} {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			w := s.newAuthPieceWriter()
			if fill != 0 {
				if _, e = w.Write(bytes.Repeat([]byte{7}, fill)); e != nil {
					t.Fatal(e)
				}
			}
			authFault = func(p string) error {
				if p == "pieces-write" {
					return fail
				}
				return nil
			}
			q := bytes.Repeat([]byte{9}, 2*xdPieceSize)
			var n int
			if direct {
				n, e = writer234Direct(w, q)
			} else {
				n, e = w.Write(q)
			}
			authFault = nil
			if !errors.Is(e, fail) || n != xdPieceSize-fill || len(w.buf) != xdPieceSize || w.n != 0 || len(w.ps) != 0 {
				t.Fatal(fill, direct, n, e)
			}
			before := bytes.Clone(w.buf)
			clear(q)
			if !bytes.Equal(w.buf, before) {
				t.Fatal("borrowed input retained")
			}
			n, e = w.Write([]byte{1})
			if n != 0 || !errors.Is(e, fail) {
				t.Fatal("not sticky", n, e)
			}
			w.abort()
			done()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
		}
	}
}
