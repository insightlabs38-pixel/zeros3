package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu880() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type row880 struct {
	wire []byte
	p    journalPutPayloadV2
	sum  [32]byte
}

func TestBacklogRootMetadata880(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_880_ROOT")
	raw, e := os.ReadFile(filepath.Join(work, "elf116-corpus", "rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	for _, size := range []int{64, 512, 4096} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			must(s.CreateBucket("b"))
			const n = 1024
			want := map[string][]byte{}
			for j := 0; j < n; j++ {
				k := fmt.Sprintf("key-%05d", j)
				at := (j*7919 + size*19) % (len(raw) - size)
				body := raw[at : at+size]
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				must(e)
				want[k] = body
			}
			// Normal overwrites exercise previous-root metadata and exact retained history.
			for j := 0; j < 64; j++ {
				k := fmt.Sprintf("key-%05d", j)
				at := (j*19919 + 1317) % (len(raw) - size)
				body := raw[at : at+size]
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "text/plain", nil, putCondition{})
				}
				done()
				must(e)
				want[k] = body
			}
			s.sealSegments()
			var rows []row880
			_, _, _, ae, e := replayJournalFn(s.journal.log, false, func(r journalRecord) error {
				if !bytes.HasPrefix(r.payload, []byte(journalBinPut2)) {
					return nil
				}
				var p journalPutPayloadV2
				sum, e := decodeJournalBinPut(r.payload, &p)
				if e != nil {
					return e
				}
				rows = append(rows, row880{bytes.Clone(r.payload), p, sum})
				return nil
			})
			must(e)
			must(ae)
			if len(rows) != n+64 {
				t.Fatal("actual compact PUT frame coverage", len(rows))
			}
			var physicalManifest, frameBytes, duplicate, possibleRecordOverhead, thisPacked int64
			verify := func(x row880, h *packHandles) (int, int64, bool, error) {
				b, e := s.loadManifestBytesH(x.p.ManifestUUID, x.sum, h)
				if e != nil {
					return 0, 0, false, e
				}
				if sha256.Sum256(b) != x.sum {
					return 0, 0, false, fmt.Errorf("actual manifest identity")
				}
				var man manifestV1
				if e = unmarshalManifest(b, &man); e != nil {
					return 0, 0, false, e
				}
				p := x.p
				if p.ManifestUUID != man.ManifestUUID || p.VersionID != man.VersionID || p.ETag != man.ETag || p.ContentType != man.ContentType || p.Size != man.TotalLength {
					return 0, 0, false, fmt.Errorf("root shared metadata mismatch")
				}
				// Reconstruct only the existing native canonical payload for analysis, never write any frame.
				got := encodeJournalBinPutGen(p, x.sum, true)
				if !bytes.Equal(got, x.wire) {
					return 0, 0, false, fmt.Errorf("native canonical payload identity")
				}
				r := appendJournalBinRoot(nil, man.ManifestUUID, man.VersionID, man.ETag, man.ContentType, man.TotalLength, x.sum, true)
				// Retain UUID + full manifest digest and one flag; charge proposed 4B framing.
				dup := max(0, len(r)-(16+32+1+4))
				_, ok := s.packLookup(x.sum)
				return len(b), int64(dup), ok, nil
			}
			// Actual manifest packed record header/index measured separately, no physical rewrite here.
			for _, x := range rows {
				n, du, ok, e := verify(x, nil)
				must(e)
				physicalManifest += int64(n)
				frameBytes += int64(len(x.wire))
				duplicate += du
				if ok {
					loc, _ := s.packLookup(x.sum)
					possibleRecordOverhead += s.packSnap().packs[loc.pack].recordBytes()
					thisPacked++
				}
			}
			_, _, totalPack := s.packTotals()
			t.Logf("rootmeta880 size=%d frames=%d payload_bytes=%d manifest_bytes=%d packed_manifests=%d duplicated_fields_minus_framing=%d modeled_header_index_elision=%d actual_pack_bytes=%d", size, len(rows), frameBytes, physicalManifest, thisPacked, duplicate, possibleRecordOverhead, totalPack)
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					st, c := time.Now(), cpu880()
					h := &packHandles{scratch: true}
					for _, x := range rows {
						if mode == 0 {
							var p journalPutPayloadV2
							sum, e := decodeJournalBinPut(x.wire, &p)
							must(e)
							if sum != x.sum || p.ManifestUUID != x.p.ManifestUUID {
								t.Fatal("native decode identity")
							}
						} else {
							_, _, _, e := verify(x, h)
							must(e)
						}
					}
					h.close()
					used, wall := cpu880()-c, time.Since(st)
					runtime.ReadMemStats(&b)
					t.Logf("rootmeta880 timing size=%d rep=%d mode=%d frames=%d alloc=%d cpu=%s wall=%s", size, rep, mode, len(rows), b.TotalAlloc-a.TotalAlloc, used, wall)
				}
			}
			for k, w := range want {
				_, sm, e := s.headServed("b", k)
				must(e)
				got, e := s.readServedRange(sm, 0, int64(len(w)))
				if e != nil || !bytes.Equal(got, w) {
					t.Fatal("original complete body", k, e)
				}
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("native deep", e, deep.Issues)
			}
		})
	}
}
