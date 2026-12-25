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
	"syscall"
	"testing"
	"time"
)

func cpu953() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type stockStream953 struct{ *storeRepSource }

func (s stockStream953) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	return s.storeRepSource.ReadAt940(id, p, off, 0)
}

func TestBacklogRepStream953(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_953_ROOT")
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	defer func() { repFetchObserver = nil }()
	for f, fn := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3", "rows122/data/pdal-autzen-real.laz"} {
		t.Run(fmt.Sprint(f), func(t *testing.T) {
			q, e := os.Open(filepath.Join(w, fn))
			must(e)
			defer q.Close()
			fi, e := q.Stat()
			must(e)
			size := min(int64(32<<20), fi.Size())
			if size < 32<<20 {
				t.Fatal("source too short")
			}
			var raw bytes.Buffer
			tw := tar.NewWriter(&raw)
			must(tw.WriteHeader(&tar.Header{Name: "source-body.dat", Mode: 0600, Size: size}))
			_, e = io.CopyN(tw, q, size)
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
				_, e = s.commitIngested("b", "carrier.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			must(e)
			ent, _, e := s.HeadObject("b", "carrier.tar")
			must(e)
			root, e := s.loadRepRoot(ent.manifestUUID)
			must(e)
			if root.ObjSize != int64(raw.Len()) || root.ObjSHA != sha256.Sum256(raw.Bytes()) {
				t.Fatal("root native identity")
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
			src := s.newRepSource(root.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(root.Rep)
			must(e)
			if c.Rep.Kind != repKindConcat {
				t.Fatal("native concat")
			}
			var m repMember
			for _, x := range c.Rep.Members {
				if x.Role == repStored && x.Size == size {
					m = x
					break
				}
			}
			d := src.desc(m.SHA)
			if d == nil || len(d.Refs) < 100 {
				t.Fatal("virtual descriptor")
			}
			var out bytes.Buffer
			n, sum, e := env.reconstruct(root.Rep, &out)
			must(e)
			if n != root.ObjSize || sum != root.ObjSHA || !bytes.Equal(out.Bytes(), raw.Bytes()) {
				t.Fatal("original exact")
			}
			src.close()
			// These are actual native objectReader streams with one fresh source per
			// request. The stock wrapper overrides only ReadAt, preserving existing
			// native hints and direct verification. Full request uses the actual
			// repOpenEnvReader producer and whole digest verification.
			total := int64(raw.Len())
			for _, q := range []struct {
				name   string
				off, n int64
			}{
				{"whole", 0, total}, {"head4k", 512, 4096}, {"mid4k", total / 2, 4096}, {"tail4k", total - 4096, 4096}, {"mid1m", total / 3, 1 << 20}, {"mid8m", total / 4, 8 << 20},
			} {
				for _, mode := range []int{0, 1, 1, 0, 0, 1} {
					src = s.newRepSource(root.Descs, nil)
					var rs repSource = src
					if mode == 0 {
						rs = stockStream953{src}
					}
					env := &repEnv{Src: rs, Limits: repProdLimits}
					tr := &packTrace{}
					s.packTrace = tr
					fetch := map[[32]byte]int{}
					repFetchObserver = func(id [32]byte) { fetch[id]++ }
					runtime.GC()
					var ma, mb runtime.MemStats
					runtime.ReadMemStats(&ma)
					at, cp := time.Now(), cpu953()
					rd, e := s.repOpenEnvReader(env, src, root, byteRange{start: q.off, end: q.off + q.n - 1}, nil)
					if e != nil {
						t.Fatal("native reader", q.name, e)
					}
					h := sha256.New()
					var seen int64
					for {
						data, e := rd.next()
						if len(data) > 0 {
							if seen+int64(len(data)) > q.n || !bytes.Equal(data, raw.Bytes()[q.off+seen:q.off+seen+int64(len(data))]) {
								t.Fatal("exact native stream", q.name)
							}
							h.Write(data)
							seen += int64(len(data))
						}
						if e == io.EOF {
							break
						}
						if e != nil {
							t.Fatal(e)
						}
					}
					rd.close()
					s.packTrace = nil
					repFetchObserver = nil
					got := [32]byte(h.Sum(nil))
					if seen != q.n || got != sha256.Sum256(raw.Bytes()[q.off:q.off+q.n]) {
						t.Fatal("stream hash/bounds", q.name)
					}
					runtime.ReadMemStats(&mb)
					events, repeat := 0, 0
					for _, n := range fetch {
						events += n
						if n > 1 {
							repeat += n - 1
						}
					}
					t.Logf("stream953 file=%d mode=%d query=%s size=%d verified=%d repeated=%d unique=%d stored=%d calls=%d wall=%s cpu=%s alloc=%d", f, mode, q.name, q.n, events, repeat, len(fetch), tr.StoredBytes.Load(), tr.ReadAts.Load(), time.Since(at), cpu953()-cp, mb.TotalAlloc-ma.TotalAlloc)
				}
			}

			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
