package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"sort"
	"testing"
)

type ma4302Span struct {
	pack          int32
	a, z, logical int64
}
type ma4302Cost struct {
	calls          int
	bytes, logical int64
}

func ma4302Census(spans []ma4302Span, batch int, gap int64, physicalOrder bool) ma4302Cost {
	var cost ma4302Cost
	for i := 0; i < len(spans); i += batch {
		seq := append([]ma4302Span(nil), spans[i:min(i+batch, len(spans))]...)
		if physicalOrder {
			sort.SliceStable(seq, func(i, j int) bool {
				if seq[i].pack != seq[j].pack {
					return seq[i].pack < seq[j].pack
				}
				return seq[i].a < seq[j].a
			})
		}
		for k := 0; k < len(seq); {
			left, end, logical := seq[k].a, seq[k].z, seq[k].logical
			j := k + 1
			for ; j < len(seq) && j-k < packRunMaxRecords; j++ {
				next := seq[j]
				if next.pack != seq[k].pack || next.a < end || next.a-end > gap || next.z-left > int64(packRunMaxStored) || logical+next.logical > int64(packRunMaxLogical) {
					break
				}
				end = next.z
				logical += next.logical
			}
			cost.calls++
			cost.bytes += end - left
			cost.logical += logical
			k = j
		}
	}
	return cost
}

func TestMA4302ListPlacementCensus(t *testing.T) {
	useProductionLayout(t)
	e := p2New(t)
	fixed := bytes.Repeat([]byte("same physical blob"), 192)
	put := func(key string, body []byte) {
		_, err := e.s.PutObject("b", key, body, "application/octet-stream", nil)
		mustOK(t, err)
	}
	for i := range 640 {
		put(fmt.Sprintf("dense/k-%03d", i), fixed)
	}
	e.s.sealSegments()
	for g := range 12 {
		for j := range 48 {
			put(fmt.Sprintf("spread/k-%03d-%02d", j, g), fixed)
		}
		e.s.sealSegments()
	}
	var body [8192]byte
	for i := range 640 {
		for k := 0; k < len(body); k += 32 {
			p := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i*8192+k)))
			copy(body[k:], p[:])
		}
		put(fmt.Sprintf("gaps/k-%03d", i), body[:])
	}
	e.s.sealSegments()
	for _, warm := range []bool{false, true} {
		for _, kind := range []string{"dense", "spread", "gaps"} {
			if warm {
				for i := range 64 {
					k := fmt.Sprintf("%s/k-%03d", kind, i)
					if kind == "spread" {
						k = fmt.Sprintf("spread/k-%03d-%02d", i/12, i%12)
					}
					_, _, err := e.s.HeadObject("b", k)
					mustOK(t, err)
				}
			}
			page, err := e.s.ListObjectsV2("b", kind+"/", "", "", 512)
			mustOK(t, err)
			if len(page.contents) != 512 || !page.truncated {
				t.Fatal("wrong full page", kind)
			}
			req := doSignedRequest(t, e.client, e.ts.URL, e.signer, http.MethodGet, "/b?list-type=2&max-keys=512&prefix="+kind+"%2F", nil, nil)
			var out bytes.Buffer
			_, err = out.ReadFrom(req.Body)
			mustOK(t, err)
			req.Body.Close()
			if req.StatusCode != 200 || bytes.Count(out.Bytes(), []byte("<Key>")) != 512 {
				t.Fatal("signed census disagrees", kind, req.StatusCode)
			}
			var spans []ma4302Span
			hot, miss := 0, 0
			snap := e.s.packSnap()
			for _, obj := range page.contents {
				v := obj.entry
				if e.s.mcache.peek(v.manifestSHA256, v.manifestUUID) != nil {
					hot++
					continue
				}
				loc, ok := packPrimary(e.s, snap, nil, v.manifestSHA256, -1)
				if !ok {
					miss++
					continue
				}
				record := snap.locEntry(v.manifestSHA256, loc)
				h := int64(record.recHdr())
				if h <= 0 || loc.off < uint64(h) || loc.stored == 0 {
					t.Fatal("noncanonical measured location", loc)
				}
				spans = append(spans, ma4302Span{loc.pack, int64(loc.off) - h, int64(loc.off) + int64(loc.stored), int64(loc.logical)})
			}
			if len(spans)+hot+miss != 512 || miss != 0 || warm && hot != 64 || !warm && hot != 0 {
				t.Fatal("census coverage or fixture cache differs", kind, hot, miss, len(spans))
			}
			base := ma4302Census(spans, 1, 0, false)
			for _, g := range []int64{0, 4096} {
				for _, lim := range []int{8, 32, 64, 512} {
					for _, physical := range []bool{false, true} {
						got := ma4302Census(spans, lim, g, physical)
						if got.logical != base.logical || got.bytes < base.bytes || got.calls > base.calls {
							t.Fatal("placement accounting invalid", base, got)
						}
						t.Logf("MA4302 panel placement=%s hot=%d gap=%d window=%d physical=%t old_calls=%d modeled_calls=%d old_bytes=%d modeled_bytes=%d", kind, hot, g, lim, physical, base.calls, got.calls, base.bytes, got.bytes)
					}
				}
			}
		}
	}
	t.Log("MA4302 exact signed page and physical manifest census")
}
