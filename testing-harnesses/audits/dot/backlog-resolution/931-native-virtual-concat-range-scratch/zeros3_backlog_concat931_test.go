package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func cpu931() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type writer931 struct {
	limit int
	got   []byte
}

func (w *writer931) Write(p []byte) (int, error) {
	n := min(w.limit-len(w.got), len(p))
	w.got = append(w.got, p[:n]...)
	if n < len(p) {
		return n, io.ErrShortWrite
	}
	return n, nil
}
func TestBacklogConcat931(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_931_ROOT")
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	for family := 0; family < 2; family++ {
		t.Run(fmt.Sprint(family), func(t *testing.T) {
			files := []string{"wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "ingest84/corpus/real-cldr-crd-concat"}
			if family == 1 {
				files = []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"}
			}
			var raw bytes.Buffer
			tw := tar.NewWriter(&raw)
			for i, fn := range files {
				f, e := os.Open(filepath.Join(root, fn))
				must(e)
				st, e := f.Stat()
				must(e)
				n := min(st.Size(), int64(4<<20))
				offset := int64(family) * 16384
				must(tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("body-%d.dat", i), Mode: 0600, Size: n}))
				_, e = io.CopyN(tw, io.NewSectionReader(f, offset, n), n)
				must(e)
				must(f.Close())
			}
			must(tw.WriteHeader(&tar.Header{Name: "small.txt", Mode: 0600, Size: 512}))
			_, e := tw.Write(bytes.Repeat([]byte("x"), 512))
			must(e)
			must(tw.Close())
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			s.setRepMode(repModePrefer)
			must(s.CreateBucket("b"))
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(raw.Bytes()), true, ingestOptions{size: int64(raw.Len()), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "body.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			must(e)
			ent, man, e := s.HeadObject("b", "body.tar")
			must(e)
			r, e := s.loadRepRoot(ent.manifestUUID)
			must(e)
			if r.ObjSHA != sha256.Sum256(raw.Bytes()) || r.ObjSize != int64(raw.Len()) {
				t.Fatal("root exact")
			}
			must(s.Close())
			co := defaultCompactOptions()
			co.TargetBytes = 2 << 20
			co.MinBytes = 1
			co.Compress = true
			co.PackSmall = true
			_, e = compactStore(dir, co)
			must(e)
			rp, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, KeepUnchanged: true})
			must(e)
			if !rp.LiveSetOK {
				t.Fatal("recode proof")
			}
			s, e = OpenStore(dir)
			must(e)
			s.setRepMode(repModePrefer)
			open := func() (*storeRepSource, *repCall, error) {
				src := s.newRepSource(r.Descs, nil)
				env := &repEnv{Src: src, Cache: s.repCache(), Limits: repProdLimits}
				c, e := env.open(r.Rep)
				return src, c, e
			}
			src, c, e := open()
			must(e)
			if c.Rep.Kind != repKindConcat {
				t.Fatal(c.Rep.Kind)
			}
			var m repMember
			var pos int64
			for _, x := range c.Rep.Members {
				if x.Role == repStored && x.Size > repDirectMax {
					m = x
					break
				}
				pos += x.Size
			}
			if m.Size <= repDirectMax {
				t.Fatal("no native virtual stored member")
			}
			var out bytes.Buffer
			n, sum, e := c.env.reconstruct(r.Rep, &out)
			must(e)
			if n != r.ObjSize || sum != r.ObjSHA || !bytes.Equal(out.Bytes(), raw.Bytes()) {
				t.Fatal("full original exact")
			}
			src.close()
			sizes := []int64{1, 4096, 16384, 65536, 131072}
			if os.Getenv("ZEROS3_931_RACE_SMALL") == "1" {
				sizes = []int64{4096, 131072}
			}
			off0 := pos + 12345
			run := func(candidate bool, off, n int64, wr io.Writer) error {
				src, c, e := open()
				if e != nil {
					return e
				}
				defer src.close()
				f := concatLargeRangeStock931
				if candidate && os.Getenv("ZEROS3_931_AA") != "1" {
					f = concatLargeRange
				}
				return f(c, &m, pos, off, off+n, wr)
			}
			for _, n := range sizes {
				for _, off := range []int64{off0, pos + int64(repDirectMax) - n/2, pos + m.Size - n} {
					var a, b bytes.Buffer
					must(run(false, off, n, &a))
					must(run(true, off, n, &b))
					if !bytes.Equal(a.Bytes(), b.Bytes()) || !bytes.Equal(b.Bytes(), raw.Bytes()[off:off+n]) {
						t.Fatal("range exact", n)
					}
					wa, wb := &writer931{limit: int(n / 2)}, &writer931{limit: int(n / 2)}
					ea, eb := run(false, off, n, wa), run(true, off, n, wb)
					if ea == nil || eb == nil || ea.Error() != eb.Error() || !bytes.Equal(wa.got, wb.got) {
						t.Fatal("writer error prefix", n, ea, eb)
					}
					rr, e := s.repOpenReader(man, byteRange{off, off + n - 1})
					must(e)
					if rr == nil {
						t.Fatal("native production range declined")
					}
					var ob bytes.Buffer
					for {
						p, err := rr.next()
						ob.Write(p)
						if err == io.EOF {
							break
						}
						must(err)
					}
					rr.close()
					if !bytes.Equal(ob.Bytes(), a.Bytes()) {
						t.Fatal("native production range exact")
					}
				}
			}
			for _, n := range sizes {
				for rep := 0; rep < 7 && os.Getenv("ZEROS3_931_RACE_SMALL") != "1"; rep++ {
					for j := 0; j < 2; j++ {
						candidate := (rep+j)%2 == 1
						runtime.GC()
						tr := &packTrace{}
						s.packTrace = tr
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at, cpu := time.Now(), cpu931()
						for k := 0; k < 40; k++ {
							off := pos + int64(k*8197)%(m.Size-n)
							var out bytes.Buffer
							must(run(candidate, off, n, &out))
							if !bytes.Equal(out.Bytes(), raw.Bytes()[off:off+n]) {
								t.Fatal("benchmark exact")
							}
						}
						runtime.ReadMemStats(&b)
						s.packTrace = nil
						t.Logf("concat931 family=%d n=%d rep=%d cand=%v cpu=%s wall=%s alloc=%d stored=%d calls=%d", family, n, rep, candidate, cpu931()-cpu, time.Since(at), b.TotalAlloc-a.TotalAlloc, tr.StoredBytes.Load(), tr.ReadAts.Load())
					}
				}
			}
			var wg sync.WaitGroup
			for user := 0; user < 4; user++ {
				wg.Add(1)
				go func(user int) {
					defer wg.Done()
					for i := 0; i < 8; i++ {
						off := pos + int64(user*4096+i*117)
						var b bytes.Buffer
						if e := run(true, off, 4096, &b); e != nil || !bytes.Equal(b.Bytes(), raw.Bytes()[off:off+4096]) {
							t.Errorf("concurrent native exact %v", e)
							return
						}
					}
				}(user)
			}
			wg.Wait()
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			t.Logf("real original size=%d member=%d root=%x", raw.Len(), m.Size, r.ObjSHA)
		})
	}
}
