package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type refStats518 struct {
	loads, need, miss, readCalls, readBytes, decoded, logicalBytes, runs, gatherBytes int64
	readWall, decodeWall                                                              time.Duration
}

var refMu518 sync.Mutex
var refSt518 refStats518

func refTrace518(r *packRefs, need, miss []int) {
	type span struct{ lo, hi int64 }
	var spans []span
	for _, i := range miss {
		e := r.entry(i)
		spans = append(spans, span{int64(e.off), int64(e.off) + int64(e.stored)})
	}
	slices.SortFunc(spans, func(a, b span) int {
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		return 0
	})
	var runs, gather int64
	var cur span
	for i, s := range spans {
		// Charge gaps too; hypothetical gather only adjacent already-required pages.
		if i > 0 && s.lo >= cur.hi && s.lo-cur.hi <= packRecordHeaderSize && s.hi-cur.lo <= 256<<10 {
			cur.hi = s.hi
			continue
		}
		if i > 0 {
			gather += cur.hi - cur.lo
		}
		cur = s
		runs++
	}
	if len(spans) > 0 {
		gather += cur.hi - cur.lo
	}
	refMu518.Lock()
	refSt518.loads++
	refSt518.need += int64(len(need))
	refSt518.miss += int64(len(miss))
	refSt518.runs += runs
	refSt518.gatherBytes += gather
	refMu518.Unlock()
}
func refRead518(f io.ReaderAt, b []byte, off int64) (int, error) {
	at := time.Now()
	n, e := f.ReadAt(b, off)
	dt := time.Since(at)
	refMu518.Lock()
	refSt518.readCalls++
	refSt518.readBytes += int64(n)
	refSt518.readWall += dt
	refMu518.Unlock()
	return n, e
}
func refDecode518(codec byte, buf []byte, logical uint32, sha [32]byte) ([]byte, error) {
	at := time.Now()
	p, e := decodeRefRecord(codec, buf, logical, sha)
	dt := time.Since(at)
	refMu518.Lock()
	refSt518.decoded++
	refSt518.logicalBytes += int64(len(p))
	refSt518.decodeWall += dt
	refMu518.Unlock()
	return p, e
}
func refReset518()           { refMu518.Lock(); refSt518 = refStats518{}; refMu518.Unlock() }
func refGet518() refStats518 { refMu518.Lock(); defer refMu518.Unlock(); return refSt518 }
func clearOwnRef518() {
	// This isolated test process only has its own ordinary local test packs.
	refPageCache.mu.Lock()
	clear(refPageCache.m)
	refPageCache.lru.Init()
	refPageCache.n = 0
	refPageCache.mu.Unlock()
}
func TestBacklogRefFloor538(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, x := range []struct{ n, p string }{{"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"DEX", "dex111-corpus/calendar-23.dex"}, {"Go", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		for _, floor := range []int{512, 128, 2048, 4096} {
			t.Run(fmt.Sprintf("%s/floor%d", x.n, floor), func(t *testing.T) {
				oldFloor := refPageFloor
				refPageFloor = floor
				defer func() { refPageFloor = oldFloor }()
				raw, e := os.ReadFile(filepath.Join(root, x.p))
				if e != nil {
					t.Fatal(e)
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				var want [][]byte
				for i := 0; i < 512; i++ {
					off := i * 7919 % (len(raw) - 16384)
					b := bytes.Clone(raw[off : off+16384])
					want = append(want, b)
					func() {
						defer s.beginOp()()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: 16384, overlapFlush: true})
						if e != nil {
							t.Fatal(e)
						}
						if _, e = s.commitIngested("b", fmt.Sprintf("r/%05d", i), ing, "application/octet-stream", nil, putCondition{}); e != nil {
							t.Fatal(e)
						}
					}()
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				var rel, packs int
				var packBytes int64
				if e = filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if !d.Type().IsRegular() || !strings.HasSuffix(p, packFileSuffix) {
						return nil
					}
					_, entries, e := loadPackFile(p)
					if e != nil {
						return e
					}
					packs++
					info, e := d.Info()
					if e != nil {
						return e
					}
					packBytes += info.Size()
					for _, r := range entries {
						if r.codec == packCodecRel2 {
							rel++
						}
					}
					return nil
				}); e != nil {
					t.Fatal(e)
				}
				t.Logf("family=%s floor=%d packs=%d relative=%d pack_file_bytes=%d", x.n, floor, packs, rel, packBytes)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				for _, mode := range []string{"cold-page-cache", "warm-repeat"} {
					clearOwnRef518()
					if mode == "warm-repeat" {
						for i := 0; i < 128; i++ {
							j := i * 17 % len(want)
							_, m, e := s.headServed("b", fmt.Sprintf("r/%05d", j))
							if e != nil {
								t.Fatal(e)
							}
							b, e := s.readServedRange(m, 0, int64(len(want[j])))
							if e != nil || !bytes.Equal(b, want[j]) {
								t.Fatal("exact warm prepass", e)
							}
						}
					}
					refReset518()
					var times []time.Duration
					for i := 0; i < 128; i++ {
						j := i * 17 % len(want)
						if mode == "cold-page-cache" {
							clearOwnRef518()
						}
						at := time.Now()
						_, m, e := s.headServed("b", fmt.Sprintf("r/%05d", j))
						if e != nil {
							t.Fatal(e)
						}
						got, e := s.readServedRange(m, 0, int64(len(want[j])))
						dt := time.Since(at)
						if e != nil || !bytes.Equal(got, want[j]) {
							t.Fatal("exact ordinary native read", e)
						}
						times = append(times, dt)
					}
					z := refGet518()
					slices.Sort(times)
					t.Logf("family=%s floor=%d mode=%s reads=%d p95=%s load_calls=%d need_pages=%d miss_pages=%d actual_read_calls=%d actual_encoded_bytes=%d decoded_pages=%d logical_decoded=%d gather_runs=%d gather_bytes=%d sum_read_wall=%s sum_decode_wall=%s", x.n, floor, mode, len(times), times[(len(times)-1)*95/100], z.loads, z.need, z.miss, z.readCalls, z.readBytes, z.decoded, z.logicalBytes, z.runs, z.gatherBytes, z.readWall, z.decodeWall)
					if rel > 0 && z.loads == 0 {
						t.Log("sampled native reads did not select relative entries")
					}
				}
				for i, b := range want {
					_, m, e := s.headServed("b", fmt.Sprintf("r/%05d", i))
					if e != nil {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, int64(len(b)))
					if e != nil || !bytes.Equal(got, b) {
						t.Fatal("all exact current bodies", i, e)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native deep proof", e, v.Issues)
				}
			})
		}
	}
}
