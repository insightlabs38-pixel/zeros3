package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogBundleEncoderProvenance2612(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	owner, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(owner)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner source")
	}
	elf, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "bin", "go"))
	must(e)
	if !bytes.Equal(elf[:4], []byte{0x7f, 69, 76, 70}) {
		t.Fatal("actual ELF")
	}
	var input [][]byte
	for i := 0; i < 64; i++ {
		for _, r := range [][]byte{owner, elf} {
			off := i * 65536
			input = append(input, r[off:off+65536], r[off+65536-8192:off+65536])
		}
	}
	for _, mode := range []string{"canonical", "alternate", "mixed"} {
		t.Run(mode, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			b, e := s.newPackBuilder(tierHot, newCompressor(true), len(input))
			must(e)
			type item struct {
				sum    [32]byte
				data   []byte
				origin string
			}
			var items []item
			seen := map[[32]byte]bool{}
			for i, p := range input {
				sum := sha256.Sum256(p)
				if seen[sum] {
					continue
				}
				seen[sum] = true
				origin := "canonical"
				if mode == "alternate" || mode == "mixed" && i%3 == 1 {
					var alt bytes.Buffer
					fw, e := flate.NewWriter(&alt, flate.BestSpeed)
					must(e)
					_, e = fw.Write(p)
					must(e)
					must(fw.Close())
					if alt.Len() < len(p) {
						b.addEncoded(sum, len(p), alt.Bytes(), packCodecDeflate)
						origin = "alternate"
					} else {
						b.addEncoded(sum, len(p), p, packCodecRaw)
						origin = "raw"
					}
				} else if mode == "mixed" && i%3 == 2 {
					b.addEncoded(sum, len(p), p, packCodecRaw)
					origin = "raw"
				} else {
					b.Add(sum, p)
				}
				items = append(items, item{sum, p, origin})
			}
			path, entries, e := b.Finish()
			must(e)
			info, e := s.publishPack(tierHot, path, entries)
			must(e)
			must(s.Close())
			s, e = OpenStore(s.root)
			must(e)
			defer s.Close()
			st := s.packSnap()
			h := &packHandles{scratch: true}
			defer h.close()
			comp := newCompressor(true)
			matching, eligible, claimedMatching := 0, 0, 0
			var mismatch, stockBytes, storedBytes int64
			for _, it := range items {
				loc, ok := st.lookup(it.sum)
				if !ok {
					t.Fatal("native pack absent")
				}
				data, payload, e := st.readPackedRecordP(it.sum, loc, h, nil, false)
				must(e)
				if !bytes.Equal(data, it.data) {
					t.Fatal("verified stored bytes")
				}
				held := bytes.Clone(payload)
				rec, e := s.codeBundleChunk(bundleChunkDesc{sha: it.sum, length: uint32(len(it.data))}, comp, h, nil)
				must(e)
				same := loc.codec == rec.codec && bytes.Equal(held, rec.payload)
				if same {
					matching++
				} else {
					mismatch += int64(len(it.data))
				}
				if it.origin == "canonical" {
					eligible++
					if !same {
						t.Fatal("known current canonical encoder failed exact control")
					}
					claimedMatching++
				}
				stockBytes += int64(len(rec.payload))
				storedBytes += int64(len(held))
			}
			for rep := 0; rep < 4; rep++ {
				digests := map[string][32]byte{}
				for _, arm := range []string{"stock", "known-origin-only"} {
					start := time.Now()
					out := sha256.New()
					var total int64
					var count int
					for _, it := range items {
						desc := bundleChunkDesc{sha: it.sum, length: uint32(len(it.data))}
						var rec bundleCodedChunk
						if arm == "known-origin-only" && it.origin == "canonical" {
							loc, ok := st.lookup(it.sum)
							if !ok {
								t.Fatal("lost loc")
							}
							_, p, e := st.readPackedRecordP(it.sum, loc, h, nil, false)
							must(e)
							rec = bundleCodedChunk{payload: p, codec: loc.codec}
							count++
						} else {
							rec, e = s.codeBundleChunk(desc, comp, h, nil)
							must(e)
						}
						// Exact incumbent payload and codec framing, not just logical bytes.
						var framing bytes.Buffer
						must(writeBundleChunkRecord(&framing, make([]byte, bundleChunkHdr), desc, rec.payload, rec.codec))
						_, e = io.Copy(out, &framing)
						must(e)
						total += int64(len(rec.payload))
					}
					var digest [32]byte
					copy(digest[:], out.Sum(nil))
					digests[arm] = digest
					t.Logf("mode=%s pack=%s rep=%d arm=%s native records=%d total payload=%d wire sha=%x carried=%d wall=%s", mode, info.id, rep, arm, len(items), total, digest, count, time.Since(start))
				}
				if digests["stock"] != digests["known-origin-only"] {
					t.Fatal("reference changed native record framing")
				}
			}
			t.Logf("mode=%s native records=%d byte-identical=%d known current identity=%d/%d nonidentical logical=%d stock payload=%d stored payload=%d", mode, len(items), matching, claimedMatching, eligible, mismatch, stockBytes, storedBytes)
		})
	}
}
