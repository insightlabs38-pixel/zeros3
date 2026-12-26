package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type traceRef1928 struct {
	pos, off      int64
	stream, class uint8
	b             []byte
}

var traceRefs1928 []traceRef1928

type traceSorted1928 struct{ *repIXSortedRefSpool }

func traceSortedNew1928(dir string, max int, lim int64) (*traceSorted1928, error) {
	s, e := repIXNewSortedRefSpool(dir, max, lim)
	if e != nil {
		return nil, e
	}
	return &traceSorted1928{s}, nil
}
func (s *traceSorted1928) Append(pos, off int64, stream, class uint8, b []byte) error {
	e := s.repIXSortedRefSpool.Append(pos, off, stream, class, b)
	if e == nil {
		traceRefs1928 = append(traceRefs1928, traceRef1928{pos, off, stream, class, bytes.Clone(b)})
	}
	return e
}

func digestRefs1928(s *repIXRefSpool) ([32]byte, int, error) {
	var out [32]byte
	if e := s.Rewind(); e != nil {
		return out, 0, e
	}
	h := sha256.New()
	n := 0
	for {
		x, e := s.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return out, 0, e
		}
		var b [18]byte
		binary.LittleEndian.PutUint64(b[:], uint64(x.Pos))
		b[8], b[9] = x.Stream, x.Class
		binary.LittleEndian.PutUint64(b[10:], uint64(len(x.Bytes)))
		h.Write(b[:])
		h.Write(x.Bytes)
		n++
	}
	h.Sum(out[:0])
	return out, n, nil
}
func TestBacklogNativeManagedSpool1928(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216"
	mb, e := os.ReadFile(filepath.Join(root, "ma4138", "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fixtures []struct {
		ID, File, Sha256 string
		Bytes            int
	}
	if e = json.Unmarshal(mb, &fixtures); e != nil {
		t.Fatal(e)
	}
	for i := range fixtures {
		fixtures[i].File = filepath.Join(root, "ma4138", "data", fixtures[i].ID+".dll")
	}
	fixtures = append(fixtures, struct {
		ID, File, Sha256 string
		Bytes            int
	}{"roslyn", filepath.Join(root, "ma4012", "data", "roslyn-4.13.0.dll"), "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d", 7074088})
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	for _, x := range fixtures {
		t.Run(x.ID, func(t *testing.T) {
			raw, e := os.ReadFile(x.File)
			if e != nil || len(raw) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Sha256 {
				t.Fatal("source identity")
			}
			f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
			if e != nil {
				t.Fatal(e)
			}
			traceRefs1928 = nil
			dir := t.TempDir()
			var comps [][]byte
			repIXspoolMem = 1 << 20
			rep, e := traceCLEncode1928(f, bytes.NewReader(raw), repCLStreamConfig{Auto: 12, TempDir: dir, Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }})
			if e != nil {
				t.Fatal(e)
			}
			out, e := repCLDecode(rep.Meta, comps)
			if e != nil || !bytes.Equal(raw, out) {
				t.Fatalf("full native proof %v", e)
			}
			rows := traceRefs1928
			var payload int64
			for _, r := range rows {
				payload += int64(len(r.b))
			}
			t.Logf("actual source=%s records=%d payload=%d mean=%.3f metaSHA=%x", x.ID, len(rows), payload, float64(payload)/float64(len(rows)), sha256.Sum256(rep.Meta))
			var expected [32]byte
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					dst, e := repIXNewRefSpool(dir, 256<<20)
					if e != nil {
						t.Fatal(e)
					}
					repIXspoolMem = 64 << 10
					var m, n runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&m)
					now := time.Now()
					var written int64
					var runs int
					if mode == 0 {
						s, e := stockNewSortedSpool1928(dir, len(rows), 256<<20)
						if e != nil {
							t.Fatal(e)
						}
						for _, r := range rows {
							if e = s.Append(r.pos, r.off, r.stream, r.class, r.b); e != nil {
								t.Fatal(e)
							}
						}
						if e = s.CopySorted(dst); e != nil {
							t.Fatal(e)
						}
						for _, p := range s.runs {
							fi, e := os.Stat(p)
							if e != nil {
								t.Fatal(e)
							}
							written += fi.Size()
						}
						runs = len(s.runs)
						if s.f != nil {
							written += payload
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					} else {
						s, e := repIXNewSortedRefSpool(dir, len(rows), 256<<20)
						if e != nil {
							t.Fatal(e)
						}
						for _, r := range rows {
							if e = s.Append(r.pos, r.off, r.stream, r.class, r.b); e != nil {
								t.Fatal(e)
							}
						}
						if e = s.CopySorted(dst); e != nil {
							t.Fatal(e)
						}
						for _, p := range s.runs {
							fi, e := os.Stat(p)
							if e != nil {
								t.Fatal(e)
							}
							written += fi.Size()
						}
						runs = len(s.runs)
						if s.f != nil {
							written += payload
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
					}
					dt := time.Since(now)
					runtime.ReadMemStats(&n)
					digest, count, e := digestRefs1928(dst)
					if e != nil || count != len(rows) {
						t.Fatalf("destination %d %v", count, e)
					}
					if rep == 0 && j == 0 {
						expected = digest
					} else if digest != expected {
						t.Fatal("sorted canonical stream changed")
					}
					if e = dst.Close(); e != nil {
						t.Fatal(e)
					}
					t.Logf("mode=%d rep=%d refs=%d temp_written=%d runs=%d wall=%s alloc=%d output=%x", mode, rep, count, written, runs, dt, n.TotalAlloc-m.TotalAlloc, digest)
				}
			}
			traceRefs1928 = nil
		})
	}
}

func TestBacklogNativeManagedSpoolWide1928(t *testing.T) {
	old := repIXspoolMem
	repIXspoolMem = 32768
	defer func() { repIXspoolMem = old }()
	dir := t.TempDir()
	a, e := stockNewSortedSpool1928(dir, 16384, 16<<20)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := repIXNewSortedRefSpool(dir, 16384, 16<<20)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	for i := 0; i < 16384; i++ {
		// Repeated positions and offsets, zero payload, exact narrow/wide boundary,
		// wide and narrow physical runs in a single merge.
		pos, off := int64(i%39), int64(i%11)
		if i >= 8192 && i < 12288 {
			pos += 1 << 32
			off += 1 << 32
		}
		if i == 0 {
			pos = 1<<32 - 1
			off = 1<<32 - 1
		}
		v := bytes.Repeat([]byte{byte(i), byte(i >> 8)}, i%19)
		if e = a.Append(pos, off, byte(i), byte(i>>8), v); e != nil {
			t.Fatal(e)
		}
		if e = b.Append(pos, off, byte(i), byte(i>>8), v); e != nil {
			t.Fatal(e)
		}
	}
	x, e := repIXNewRefSpool(dir, 16<<20)
	if e != nil {
		t.Fatal(e)
	}
	defer x.Close()
	y, e := repIXNewRefSpool(dir, 16<<20)
	if e != nil {
		t.Fatal(e)
	}
	defer y.Close()
	if e = a.CopySorted(x); e != nil {
		t.Fatal(e)
	}
	if e = b.CopySorted(y); e != nil {
		t.Fatal(e)
	}
	dx, nx, e := digestRefs1928(x)
	if e != nil {
		t.Fatal(e)
	}
	dy, ny, e := digestRefs1928(y)
	if e != nil || dx != dy || nx != ny || nx != 16384 {
		t.Fatalf("wide mixed exact: %v %d %d", e, nx, ny)
	}
	modes := map[byte]int{}
	for _, p := range b.runs {
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		var h [1]byte
		_, e = io.ReadFull(f, h[:])
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		modes[h[0]]++
	}
	if modes[18] == 0 || modes[30] == 0 {
		t.Fatalf("mixed width control not exercised: %v", modes)
	}
	t.Logf("mixed exact records=%d narrow runs=%d wide runs=%d", nx, modes[18], modes[30])
}
