//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2133CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2133SignedGroupedFrameScratch(t *testing.T) {
	defer ma2130Mode.Store(0)
	files, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "nginx-*.tar.gz"))
	if e != nil || len(files) != 4 {
		t.Fatal("public pinned corpus")
	}
	contents := lr651Tar(t, files[3])
	var names []string
	for name, b := range contents {
		if len(b) >= 64<<10 {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("source fixtures")
	}
	seed := contents[names[0]]
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	l.put("pin", seed[:8704])
	pin, e := g1Pin(l.s, seed[:8704])
	if e != nil {
		t.Fatal(e)
	}
	base := slices.Clone(seed[:256])
	baseSHA, e := g1Pin(l.s, base)
	if e != nil {
		t.Fatal(e)
	}
	var cases [][32]byte
	cases = append(cases, pin)
	for _, width := range []int{2, 32} {
		dst := append(bytes.Clone(base), seed[256:32768]...)
		if width == 32 {
			dst = append(dst, seed[32768:65536]...)
		}
		sha := sha256.Sum256(dst)
		ops := []xdOp{{base: 0, tpos: 0, n: 256}, {base: -1, tpos: 256, n: int64(len(dst) - 256), lit: dst[256:]}}
		wire, refs, e := xdEncodeOpsPol(df16Srcs([][]byte{base}), ops, dst, sha, xdEncOpts{span: 16 << 10, coding: true})
		if e != nil || len(refs) != 1 || refs[0].SHA != baseSHA {
			t.Fatal("valid native delta", e)
		}
		got, e := df16EngineDecode(wire, [][]byte{base})
		if e != nil || !bytes.Equal(got, dst) {
			t.Fatal("actual reconstructed bytes", e)
		}
		l.put(fmt.Sprint(width), dst)
		r := &authRecord{SHA: sha, Size: int64(len(dst)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Sketch: make([]uint64, 16)}
		for i := range r.Sketch {
			r.Sketch[i] = uint64(i*37 + 5)
		}
		for i := 0; i < width; i++ {
			part := wire[i*len(wire)/width : (i+1)*len(wire)/width]
			h, e := l.s.casWrite(part)
			if e != nil || len(part) == 0 {
				t.Fatal("normal CAS piece", e)
			}
			r.Pieces = append(r.Pieces, authPiece{h, int64(len(part))})
		}
		if e := l.s.authPublish(r); e != nil {
			t.Fatal(e)
		}
		cases = append(cases, sha)
	}
	raw := df6RawFrame(seed[:20<<10], 64, true)
	l.put("rep", raw)
	root, _, e := l.s.repConstructOpt(l.man("rep"), bytes.NewReader(raw), nil, 0, true, nil, nil, false)
	if e != nil {
		t.Fatal("native representation", e)
	}
	record := &authRecord{SHA: sha256.Sum256(raw), Size: int64(len(raw)), Gen: 1, Form: authFormRep, Root: root}
	if _, _, e = l.s.authProve(record, 4); e != nil {
		t.Fatal(e)
	}
	if e = l.s.authPublish(record); e != nil {
		t.Fatal(e)
	}
	cases = append(cases, record.SHA)
	l.verifyOK("all four genuine grouped authorized records")
	l.close()
	l.open()
	service, sig := newTestServerAndSignerFor(t, l.s)
	srv := httptest.NewServer(service)
	defer srv.Close()
	for i, name := range []string{"pin", "2", "32", "rep"} {
		t.Run(name, func(t *testing.T) {
			key := cases[i]
			chosen, known, e := l.s.agLookup(key)
			if e != nil || !known || chosen.kind != agRecordFrame {
				t.Fatal("native grouped shape", e)
			}
			if name == "rep" && chosen.n > 1024 {
				t.Fatal("representation fixture does not exercise scratch", chosen.n)
			}
			want := l.want[name]
			r, e := l.s.authLoad(key)
			if e != nil || r == nil {
				t.Fatal(e)
			}
			retained, e := r.marshal()
			if e != nil {
				t.Fatal(e)
			}
			check := func(k int) {
				off := (k*4093 + 73) % (len(want) - 4096)
				h := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+4095)}
				rsp := doSignedRequest(t, srv.Client(), srv.URL, sig, http.MethodGet, "/b/"+name, nil, h)
				b, e := io.ReadAll(rsp.Body)
				rsp.Body.Close()
				if e != nil || rsp.StatusCode != http.StatusPartialContent || !bytes.Equal(b, want[off:off+4096]) {
					t.Fatal("exact signed grouped range", e)
				}
			}
			for trial := 0; trial < 7; trial++ {
				for arm := 0; arm < 3; arm++ {
					mode := []int32{0, 2, 3}[(trial+arm)%3]
					ma2130Mode.Store(mode)
					for k := 0; k < 24; k++ {
						check(k)
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					reads := l.s.auth.rangeReads.Load()
					begin, cpu0 := time.Now(), ma2133CPU(t)
					for k := 0; k < 64; k++ {
						check(k)
					}
					elapsed, cpu := time.Since(begin).Nanoseconds(), ma2133CPU(t)-cpu0
					runtime.ReadMemStats(&b)
					if delta := l.s.auth.rangeReads.Load() - reads; delta != 64 {
						t.Fatal("all requests need authoritative branch", name, delta)
					}
					t.Logf("MA2133 row kind=%s frame=%d rep=%d mode=%d signed=64 alloc=%d cpu=%d wall=%d", name, chosen.n, trial, mode, b.TotalAlloc-a.TotalAlloc, cpu, elapsed)
				}
			}
			end, e := r.marshal()
			if e != nil || !bytes.Equal(retained, end) {
				t.Fatal("saved descriptor ownership changed", e)
			}
		})
	}
}
