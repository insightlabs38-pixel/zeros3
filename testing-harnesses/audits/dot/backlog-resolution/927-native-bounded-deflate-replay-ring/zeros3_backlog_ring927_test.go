package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/zlib"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"syscall"
	"testing"
	"time"
)

type geometry927 struct {
	Source string
	Chunks []struct {
		Offset, Bytes int
		SHA256        string
	}
}
type stream927 struct {
	name             string
	raw, plain, skel []byte
	units            [][]byte
}
type sink927 struct {
	plain bytes.Buffer
	units [][]byte
}

func (s *sink927) Plain(p []byte) error { _, e := s.plain.Write(p); return e }
func (s *sink927) Unit(i int, p []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("order")
	}
	s.units = append(s.units, bytes.Clone(p))
	return nil
}
func make927(t *testing.T, name string, raw, plain []byte) stream927 {
	t.Helper()
	sn := &sink927{}
	stats, rest, e := repIREncodeStream(bytes.NewReader(raw), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Mode: "balanced", PlainHint: int64(len(plain)), Workers: 1}, sn)
	if e != nil || len(rest) != 0 || stats.StreamLen != int64(len(raw)) || !bytes.Equal(sn.plain.Bytes(), plain) {
		t.Fatal(name, e, "exact acquisition")
	}
	return stream927{name, raw, plain, stats.Skeleton, sn.units}
}

type writer927 struct {
	limit int
	got   []byte
}

func (w *writer927) Write(p []byte) (int, error) {
	n := min(w.limit-len(w.got), len(p))
	w.got = append(w.got, p[:n]...)
	if n < len(p) {
		return n, io.ErrShortWrite
	}
	return n, nil
}
func cpu927() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogRing927(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_927_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	var g []geometry927
	if e := json.Unmarshal(read(filepath.Join(w, "hdfgeometry923-study", "geometry.json")), &g); e != nil {
		t.Fatal(e)
	}
	var ss []stream927
	for _, x := range g {
		b := read(filepath.Join(w, "stem918-corpus", x.Source))
		n := min(12, len(x.Chunks))
		if len(x.Chunks) < 32 {
			n = 4
		}
		if os.Getenv("ZEROS3_927_RACE_SMALL") == "1" {
			n = min(n, 3)
		}
		for i := 0; i < n; i++ {
			ch := x.Chunks[i*(len(x.Chunks)-1)/max(n-1, 1)]
			z := b[ch.Offset : ch.Offset+ch.Bytes]
			if fmt.Sprintf("%x", sha256.Sum256(z)) != ch.SHA256 {
				t.Fatal("source sha")
			}
			r, e := zlib.NewReader(bytes.NewReader(z))
			if e != nil {
				t.Fatal(e)
			}
			p, e := io.ReadAll(r)
			if e != nil || r.Close() != nil {
				t.Fatal(e)
			}
			ss = append(ss, make927(t, fmt.Sprintf("%s/%d", x.Source, i), z[2:len(z)-4], p))
		}
	}
	names, e := filepath.Glob(filepath.Join(w, "reference51", "extra-multidict", "7.2.0", "*cp311-cp311-manylinux*.whl"))
	if e != nil || len(names) != 1 {
		t.Fatal(names, e)
	}
	a, e := zip.OpenReader(names[0])
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	var files []*zip.File
	for _, f := range a.File {
		if f.Method == zip.Deflate && f.UncompressedSize64 > 100 && f.UncompressedSize64 <= 1<<20 {
			files = append(files, f)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].UncompressedSize64 < files[j].UncompressedSize64 })
	if os.Getenv("ZEROS3_927_RACE_SMALL") == "1" {
		files = files[:min(5, len(files))]
	}
	for _, f := range files {
		r, e := f.OpenRaw()
		if e != nil {
			t.Fatal(e)
		}
		raw, e := io.ReadAll(r)
		if e != nil {
			t.Fatal(e)
		}
		decoded := flate.NewReader(bytes.NewReader(raw))
		p, e := io.ReadAll(decoded)
		if e != nil || decoded.Close() != nil {
			t.Fatal(e)
		}
		full, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		q, e := io.ReadAll(full)
		if e != nil || full.Close() != nil || !bytes.Equal(p, q) {
			t.Fatal("zip crc", e)
		}
		ss = append(ss, make927(t, f.Name, raw, p))
	}
	replay := func(s stream927, candidate bool, workers int, wr io.Writer) error {
		f := repIRReconstructStreamStock927
		if candidate {
			f = repIRReconstructStream
		}
		return f(wr, s.skel, func(i int) ([]byte, error) {
			if i < 0 || i >= len(s.units) {
				return nil, fmt.Errorf("unit")
			}
			return s.units[i], nil
		}, bytes.NewReader(s.plain), repIRStreamDecodeOptions{Workers: workers})
	}
	for _, s := range ss {
		for _, workers := range []int{1, 2} {
			for _, candidate := range []bool{false, true} {
				var b bytes.Buffer
				if e := replay(s, candidate, workers, &b); e != nil || !bytes.Equal(b.Bytes(), s.raw) {
					t.Fatal("native exact replay", s.name, e)
				}
			}
			wa, wb := &writer927{limit: max(0, len(s.raw)/2)}, &writer927{limit: max(0, len(s.raw)/2)}
			ea, eb := replay(s, false, workers, wa), replay(s, true, workers, wb)
			if ea == nil || eb == nil || ea.Error() != eb.Error() || !bytes.Equal(wa.got, wb.got) {
				t.Fatal("writer boundary", s.name, ea, eb)
			}
		}
	}
	for _, workers := range []int{1, 2} {
		for rep := 0; rep < 5 && os.Getenv("ZEROS3_927_RACE_SMALL") != "1"; rep++ {
			for j := 0; j < 2; j++ {
				candidate := (rep+j)%2 == 1
				for _, class := range []int{0, 1} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, cpu := time.Now(), cpu927()
					n := 0
					for _, s := range ss {
						if (len(s.plain)+4096 <= 256<<10) != (class == 0) {
							continue
						}
						var out bytes.Buffer
						if e := replay(s, candidate, workers, &out); e != nil || !bytes.Equal(out.Bytes(), s.raw) {
							t.Fatal("timed replay", e)
						}
						n++
					}
					runtime.ReadMemStats(&b)
					t.Logf("ring927 workers=%d rep=%d candidate=%v class=%d n=%d wall=%s cpu=%s alloc=%d", workers, rep, candidate, class, n, time.Since(start), cpu927()-cpu, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
	var wg sync.WaitGroup
	for k := 0; k < 4; k++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			for i := 0; i < 8; i++ {
				s := ss[(k+i)%len(ss)]
				var out bytes.Buffer
				if e := replay(s, true, 1, &out); e != nil || !bytes.Equal(out.Bytes(), s.raw) {
					t.Errorf("concurrent native replay %s %v", s.name, e)
					return
				}
			}
		}(k)
	}
	wg.Wait()
	for i, ch := range repIRReplaySmallWindows {
		if len(ch) > 2 {
			t.Fatal("pool bound")
		}
		for len(ch) > 0 {
			r := <-ch
			if r.n != 0 || r.tmp != nil || len(r.buf) != (1<<(15+i)) || !bytes.Equal(r.buf, make([]byte, len(r.buf))) {
				t.Fatal("cleared exact ring")
			}
		}
	}
	t.Logf("total real streams=%d", len(ss))
}

func TestBacklogRingWhole927(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_927_ROOT")
	names := []string{"reference51/extra-multidict/7.2.0/multidict-7.2.0-cp311-cp311-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl", "dex111-corpus/kiss-228.apk", "elf116-corpus/zstd-1.5.7.tar.gz"}
	for i, fn := range names {
		t.Run(filepath.Base(fn), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(w, fn))
			if e != nil {
				t.Fatal(e)
			}
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			d := t.TempDir()
			s, e := OpenStore(d)
			must(e)
			defer func() { s.Close() }()
			must(s.CreateBucket("b"))
			put := func(k string, r io.Reader, n int64) {
				done := s.beginOp()
				ing, e := s.ingestStream(r, true, ingestOptions{size: n, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				must(e)
			}
			put("archive", bytes.NewReader(raw), int64(len(raw)))
			ent, e := s.lookupObject("b", "archive")
			must(e)
			man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
			must(e)
			canon := &repCanon{}
			root, _, e := s.repConstructOpt(man, nil, nil, 0, false, nil, canon, false)
			must(e)
			if canon.File == nil {
				t.Fatal("canonical body")
			}
			defer canon.close()
			put("canonical", io.NewSectionReader(canon.File, 0, canon.Size), canon.Size)
			ce, e := s.lookupObject("b", "canonical")
			must(e)
			cm, e := s.readVerifiedManifest(ce.manifestUUID, ce.manifestSHA256)
			must(e)
			must(s.Close())
			s, e = OpenStore(d)
			must(e)
			src := s.newRepSource(root.Descs, nil)
			defer src.close()
			plain := s.newAuthObjAt(cm)
			defer plain.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
				if id != canon.SHA || n != canon.Size {
					return nil, fmt.Errorf("canonical body identity")
				}
				return plain, nil
			}}
			c, e := env.open(root.Rep)
			must(e)
			if i < 2 && c.Rep.Kind != repKindZip || i == 2 && c.Rep.Kind != repKindGzip {
				t.Fatalf("unexpected native kind %v", c.Rep.Kind)
			}
			var out bytes.Buffer
			n, sum, e := env.reconstruct(root.Rep, &out)
			must(e)
			if n != root.ObjSize || sum != root.ObjSHA || !bytes.Equal(out.Bytes(), raw) {
				t.Fatal("whole original proof")
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			t.Logf("whole native %s kind=%v size=%d sha=%x", fn, c.Rep.Kind, n, sum)
		})
	}
}
