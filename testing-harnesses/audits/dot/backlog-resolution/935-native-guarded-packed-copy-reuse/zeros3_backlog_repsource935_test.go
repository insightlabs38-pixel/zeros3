package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"errors"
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

func cpu935() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogRepSource935(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_935_ROOT")
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	for fi, fn := range []string{"wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "ingest84/corpus/real-cldr-crd-concat"} {
		t.Run(fmt.Sprint(fi), func(t *testing.T) {
			file, e := os.Open(filepath.Join(root, fn))
			must(e)
			defer file.Close()
			st, e := file.Stat()
			must(e)
			size := min(st.Size(), int64(6<<20))
			var raw bytes.Buffer
			tw := tar.NewWriter(&raw)
			must(tw.WriteHeader(&tar.Header{Name: "large.dat", Mode: 0600, Size: size}))
			_, e = io.CopyN(tw, file, size)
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
				_, e = s.commitIngested("b", "archive.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			must(e)
			ent, _, e := s.HeadObject("b", "archive.tar")
			must(e)
			r, e := s.loadRepRoot(ent.manifestUUID)
			must(e)
			if r.ObjSHA != sha256.Sum256(raw.Bytes()) || r.ObjSize != int64(raw.Len()) {
				t.Fatal("root identity")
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
			src := s.newRepSource(r.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(r.Rep)
			must(e)
			if c.Rep.Kind != repKindConcat {
				t.Fatal("native concat root")
			}
			var m repMember
			header := c.Rep.Members[0]
			if header.Role != repStored || header.Size != 512 {
				t.Fatal("native header")
			}
			for _, x := range c.Rep.Members {
				if x.Role == repStored && x.Size > repDirectMax {
					m = x
					break
				}
			}
			d := src.desc(m.SHA)
			if d == nil || len(d.Refs) < 8 {
				t.Fatal("native virtual descriptor")
			}
			var whole bytes.Buffer
			n, sum, e := env.reconstruct(r.Rep, &whole)
			must(e)
			if n != r.ObjSize || sum != r.ObjSHA || !bytes.Equal(whole.Bytes(), raw.Bytes()) {
				t.Fatal("original root")
			}
			src.close()
			body := raw.Bytes()[512 : 512+m.Size]
			offs := make([]int64, len(d.Refs)+1)
			for i, x := range d.Refs {
				offs[i+1] = offs[i] + int64(x.Len)
			}
			for _, sizeQ := range []int{4096, 16384, 65536} {
				for _, mode := range []string{"scattered", "sequential", "same", "alternating"} {
					for rep := 0; rep < 7 && os.Getenv("ZEROS3_935_RACE_SMALL") != "1"; rep++ {
						for j := 0; j < 2; j++ {
							cand := (rep+j)%2 == 1
							src := s.newRepSource(r.Descs, nil)
							runtime.GC()
							tr := &packTrace{}
							s.packTrace = tr
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at, cpu := time.Now(), cpu935()
							buf := make([]byte, sizeQ)
							peakcap := 0
							for k := 0; k < 64; k++ {
								var off int64
								switch mode {
								case "scattered", "alternating":
									off = offs[(k*17+fi*3)%len(d.Refs)]
								case "sequential":
									off = int64(k*sizeQ) % (m.Size - int64(sizeQ))
								case "same":
									off = int64(k*51) % max(1, offs[1]-int64(sizeQ))
								}
								off = min(off, m.Size-int64(sizeQ))
								id, at, expect, dst := m.SHA, off, body[off:off+int64(sizeQ)], buf
								if mode == "alternating" && k%2 == 1 {
									id, at, expect, dst = header.SHA, 0, raw.Bytes()[:512], buf[:512]
								}
								var n int
								var e error
								if cand && os.Getenv("ZEROS3_935_AA") != "1" {
									n, e = src.ReadAt(id, dst, at)
								} else {
									n, e = src.ReadAtStock935(id, dst, at)
								}
								if e != nil || n != len(dst) || !bytes.Equal(dst, expect) {
									t.Fatal("exact range", fi, mode, k, e, n)
								}
								peakcap = max(peakcap, cap(src.lastD))
							}
							runtime.ReadMemStats(&b)
							spent, wall := cpu935()-cpu, time.Since(at)
							finalcap := cap(src.lastD)
							src.close()
							s.packTrace = nil
							t.Logf("rep935 file=%d size=%d mode=%s rep=%d cand=%v cpu=%s wall=%s alloc=%d stored=%d calls=%d peakcap=%d finalcap=%d", fi, sizeQ, mode, rep, cand, spent, wall, b.TotalAlloc-a.TotalAlloc, tr.StoredBytes.Load(), tr.ReadAts.Load(), peakcap, finalcap)
						}
					}
				}
			}
			// Verify the exact cache and error boundaries on directly selected real descriptor members.
			src = s.newRepSource(r.Descs, nil)
			x, y := d.Refs[0], d.Refs[1]
			a, e := src.chunk(x.SHA, int64(x.Len))
			must(e)
			prior := bytes.Clone(a)
			if !src.lastOwned {
				t.Fatal("packed owned copy not exercised")
			}
			_, e = src.chunk(y.SHA, int64(y.Len)+1)
			if !errors.Is(e, errRepMismatch) {
				t.Fatal("length mismatch not retained", e)
			}
			a, e = src.chunk(x.SHA, int64(x.Len))
			must(e)
			if !bytes.Equal(a, prior) {
				t.Fatal("prior exact cached chunk")
			}
			a, e = src.chunk(y.SHA, int64(y.Len))
			must(e)
			if !bytes.Equal(a, body[offs[1]:offs[2]]) {
				t.Fatal("subsequent valid result")
			}
			staged := bytes.Clone(raw.Bytes()[:512])
			src.mem = map[[32]byte][]byte{header.SHA: staged}
			var hdr [512]byte
			nn, e := src.ReadAt(header.SHA, hdr[:], 0)
			if e != nil || nn != 512 || !bytes.Equal(hdr[:], staged) {
				t.Fatal("staged identity", e)
			}
			_, e = src.chunk(x.SHA, int64(x.Len))
			must(e)
			if !bytes.Equal(staged, raw.Bytes()[:512]) {
				t.Fatal("borrowed staged source mutated")
			}
			src.refresh()
			if src.lastOwned || src.lastD != nil {
				t.Fatal("refresh ownership")
			}
			src.close()
			src = s.newRepSource(r.Descs, nil)
			var wg sync.WaitGroup
			for k := 0; k < 4; k++ {
				wg.Add(1)
				go func(k int) {
					defer wg.Done()
					for j := 0; j < 8; j++ {
						off := offs[(k+j*3)%len(d.Refs)]
						off = min(off, m.Size-4096)
						buf := make([]byte, 4096)
						n, e := src.ReadAt(m.SHA, buf, off)
						if e != nil || n != len(buf) || !bytes.Equal(buf, body[off:off+4096]) {
							t.Errorf("concurrent exact %v", e)
							return
						}
					}
				}(k)
			}
			wg.Wait()
			src.close()
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			t.Logf("source935 file=%d native descriptor refs=%d original=%d sha=%x", fi, len(d.Refs), raw.Len(), r.ObjSHA)
		})
	}
}
