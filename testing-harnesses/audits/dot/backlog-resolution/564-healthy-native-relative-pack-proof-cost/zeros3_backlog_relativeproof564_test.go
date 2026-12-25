package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogRelativeProof564(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct{ name, path string }{{"Go", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}, {"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.path))
		if e != nil {
			t.Fatal(e)
		}
		for _, arm := range []struct {
			name     string
			coded    bool
			blockLog uint8
		}{{"raw", false, 0}, {"independent-block16KiB", true, 14}, {"native-reference-auto", true, 0}} {
			t.Run(f.name+"/"+arm.name, func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				var bodies [][]byte
				var shas [][32]byte
				chunks := map[[32]byte]int64{}
				for i := 0; i < 512; i++ {
					off := i * 7919 % (len(raw) - 16384)
					b := raw[off : off+16384]
					sha := sha256.Sum256(b)
					key := fmt.Sprintf("r/%05d", i)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: 16384, overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					ent, e := s.lookupObject("b", key)
					if e != nil {
						t.Fatal(e)
					}
					man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.authEnsurePin(&authObj{sha: sha, man: man}); e != nil {
						t.Fatal("actual native pin", e)
					}
					ps, e := chunkPieces(man)
					if e != nil {
						t.Fatal(e)
					}
					for _, p := range ps {
						chunks[p.SHA] = p.Len
					}
					bodies = append(bodies, b)
					shas = append(shas, sha)
				}
				var batch []compactCandidate
				for sha, n := range chunks {
					batch = append(batch, compactCandidate{sum: sha, size: n})
				}
				slices.SortFunc(batch, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
				var comp *packCompressor
				if arm.coded {
					comp = newBlockCompressor(true, arm.blockLog)
				}
				path, entries, e := s.stagePack(tierHot, batch, s.casRead, func(_ compactCandidate, e error) error { return e }, comp)
				if e != nil {
					t.Fatal(e)
				}
				pi, e := s.publishPack(tierHot, path, entries)
				if e != nil {
					t.Fatal("actual verified native pack", e)
				}
				codes := map[byte]int{}
				for _, v := range entries {
					codes[v.codec]++
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				// Measure existing eligibility ONLY; no tag or proof logic has been altered.
				eligible := 0
				for sha, n := range chunks {
					b, tag := s.casProofRead(sha)
					if tag != nil {
						if int64(len(b)) != n || sha256.Sum256(b) != sha {
							t.Fatal("ordinary exact tagged read")
						}
						eligible++
					}
				}
				t.Logf("family=%s arm=%s actual_pack_bytes=%d native_records=%d codecs=%v unique_chunks=%d current_tag_eligible=%d", f.name, arm.name, pi.size, len(entries), codes, len(chunks), eligible)
				for _, shared := range []bool{false, true} {
					var set *authProofSet
					if shared {
						set = s.newAuthProofSet()
					}
					for rep := 0; rep < 2; rep++ {
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						var fetched int64
						for i, sha := range shas {
							rec, e := s.authLoad(sha)
							if e != nil || rec == nil {
								t.Fatal("ordinary pin", e)
							}
							var out bytes.Buffer
							var n int64
							if shared {
								n, _, e = set.prove(t.Context(), rec, nil, 0, &out)
							} else {
								n, _, e = s.authProveWithOutput(t.Context(), rec, nil, 0, &out)
							}
							if e != nil || !bytes.Equal(out.Bytes(), bodies[i]) {
								t.Fatal("every actual proof output exact", e, i)
							}
							fetched += n
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&z)
						t.Logf("family=%s arm=%s shared=%v rep=%d actual_proofs=%d native_logical_fetched=%d allocated=%d wall=%s", f.name, arm.name, shared, rep, len(shas), fetched, z.TotalAlloc-a.TotalAlloc, wall)
					}
					if set != nil {
						set.close()
					}
				}
				for i, b := range bodies {
					ent, m, e := s.headServed("b", fmt.Sprintf("r/%05d", i))
					if e != nil || ent.size != int64(len(b)) {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || !bytes.Equal(got, b) {
						t.Fatal("original native body", i, e)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native deep", e, v.Issues)
				}
			})
		}
	}
}
