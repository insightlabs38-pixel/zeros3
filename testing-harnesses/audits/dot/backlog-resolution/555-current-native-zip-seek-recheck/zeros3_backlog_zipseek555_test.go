package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

var zipNoSeek555 bool

func TestBacklogZipSeek555(t *testing.T) {
	defer func() { zipNoSeek555 = false; repSourceObserver = nil }()
	rootDir := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	fixtures := []string{"dex111-corpus/calendar-23.apk", "dex111-corpus/kiss-228.apk", "reference51/extra-multidict/7.2.0/multidict-7.2.0-cp313-cp313-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl"}
	successful := 0
	for _, file := range fixtures {
		raw, e := os.ReadFile(filepath.Join(rootDir, file))
		if e != nil {
			t.Fatal(e)
		}
		for _, stored := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", filepath.Base(file), stored), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", "archive.zip", ing, "application/zip", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				ent, e := s.lookupObject("b", "archive.zip")
				if e != nil {
					t.Fatal(e)
				}
				man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				canon := &repCanon{}
				root, _, e := s.repConstructOpt(man, nil, nil, 0, stored, nil, canon, false)
				if e != nil {
					t.Logf("fixture=%s stored=%v native construction declined: %v", file, stored, e)
					return
				}
				if canon.File == nil {
					t.Fatal("canonical native body missing")
				}
				defer canon.close()
				done = s.beginOp()
				ing, e = s.ingestStream(io.NewSectionReader(canon.File, 0, canon.Size), true, ingestOptions{size: canon.Size, overlapFlush: true})
				if e == nil && (ing.size != canon.Size || ing.objSHA256 != canon.SHA) {
					e = fmt.Errorf("native canonical body identity")
				}
				if e == nil {
					_, e = s.commitIngested("b", "canonical", ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal("native canonical body commit", e)
				}
				cent, e := s.lookupObject("b", "canonical")
				if e != nil {
					t.Fatal(e)
				}
				cm, e := s.readVerifiedManifest(cent.manifestUUID, cent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				// The native canonical representation is staged and fully proved,
				// not published by a synthetic authority record. Resolve its one
				// exact declared body through the normally committed native object.
				open := func() (*storeRepSource, *authObjAt, *repCall, error) {
					src := s.newRepSource(root.Descs, nil)
					plain := s.newAuthObjAt(cm)
					env := &repEnv{Src: src, Limits: repProdLimits, Cache: s.repCache(), Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
						if id != canon.SHA || size != canon.Size {
							return nil, fmt.Errorf("different canonical body")
						}
						return plain, nil
					}}
					c, e := env.open(root.Rep)
					return src, plain, c, e
				}
				src, plain, c, e := open()
				if e != nil {
					src.close()
					plain.close()
					t.Fatal(e)
				}
				if c.Rep.Kind != repKindZip {
					src.close()
					plain.close()
					t.Logf("fixture=%s stored=%v actual top kind=%v is not native ZIP", file, stored, c.Rep.Kind)
					return
				}
				segs, e := zipParse(c)
				src.close()
				plain.close()
				if e != nil {
					t.Fatal("native ZIP top representation", e)
				}
				best := -1
				for i, z := range segs {
					if len(z.units) > 1 && z.outLen > 4096 && (best < 0 || z.outLen > segs[best].outLen) {
						best = i
					}
				}
				if best < 0 {
					t.Logf("fixture=%s stored=%v no multi-unit usable native entry", file, stored)
					return
				}
				z := segs[best]
				successful++
				t.Logf("fixture=%s stored=%v entry_output=%d plaintext=%d units=%d persisted_index=%d", file, stored, z.outLen, z.plainLen, len(z.units), len(z.index))
				if stored && len(z.index) == 0 {
					t.Log("native stored-index construction did not select index for largest qualifying segment")
				}
				read := func(off, n int64) []byte {
					src, plain, c, e := open()
					defer src.close()
					defer plain.close()
					if e != nil {
						t.Fatal(e)
					}
					var buf bytes.Buffer
					if off == 0 && n == int64(len(raw)) {
						num, sum, e := c.env.reconstruct(root.Rep, &buf)
						if e != nil || num != root.ObjSize || sum != root.ObjSHA {
							t.Fatal("native whole proof", e)
						}
					} else if e = zipReadRange(c, off, n, &buf); e != nil {
						t.Fatal(e)
					}
					b := buf.Bytes()
					if !bytes.Equal(b, raw[off:off+n]) {
						t.Fatal("exact archive bytes", off, n)
					}
					return b
				}
				read(0, int64(len(raw)))
				for _, cold := range []bool{true, false} {
					for _, seek := range []bool{false, true} {
						zipNoSeek555 = !seek
						s.repCache().purge()
						var total repCodecTrace
						var mu sync.Mutex
						repSourceObserver = func(_ repReadStats, cw repCodecTrace) {
							mu.Lock()
							defer mu.Unlock()
							total.Restarts += cw.Restarts
							total.Units += cw.Units
							total.UnitBytes += cw.UnitBytes
							total.PlainBytes += cw.PlainBytes
							total.OutBytes += cw.OutBytes
						}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						for i := 0; i < 12; i++ {
							if cold {
								s.repCache().purge()
							}
							// Interleaved early/middle/late windows, same exact legitimate request sequence.
							j := []int{10, 90, 50, 90, 70, 20, 10, 50, 70, 20, 90, 50}[i]
							off := z.out + (z.outLen-4096)*int64(j)/100
							read(off, 4096)
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&b)
						repSourceObserver = nil
						t.Logf("fixture=%s stored=%v cold=%v seek=%v restarts=%d units=%d unit_bytes=%d plain_bytes=%d output_bytes=%d alloc=%d wall=%s", file, stored, cold, seek, total.Restarts, total.Units, total.UnitBytes, total.PlainBytes, total.OutBytes, b.TotalAlloc-a.TotalAlloc, wall)
					}
				}
				zipNoSeek555 = false
				repSourceObserver = nil
				read(0, int64(len(raw)))
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native deep", e, v.Issues)
				}
			})
		}
	}
	if successful < 2 {
		t.Fatalf("only %d actual multi-unit roots; insufficient reference coverage", successful)
	}
}
