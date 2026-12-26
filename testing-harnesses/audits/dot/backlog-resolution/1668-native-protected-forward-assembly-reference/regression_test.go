package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The verified native composition supplies an authentic future chunk sequence.
// Grouping is only a test reference over existing protected pack readers.
func TestBacklogProtectedForwardAssembly1668(t *testing.T) {
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("reference"))
	corpus, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	const sources = 24
	const sourceSize = 128 << 10
	var srcs []ComposeSource
	for i := 0; i < sources; i++ {
		key := fmt.Sprintf("source/%02d", i)
		_, e = s.PutObject("reference", key, corpus[i*sourceSize:(i+1)*sourceSize], "application/octet-stream", nil)
		ok(e)
		srcs = append(srcs, ComposeSource{Bucket: "reference", Key: key})
		s.sealSegments()
	}
	type body struct {
		key  string
		m    manifestV1
		want [32]byte
	}
	var bodies []body
	for _, pattern := range []string{"fragmented", "concentrated"} {
		req := ComposeRequest{Version: 2, Bucket: "reference", Key: pattern, Sources: srcs, CutAtRanges: true}
		h := sha256.New()
		// Same source multiset in each arm; the distinction is locality.
		for j := 0; j < 4; j++ {
			for i := 0; i < sources; i++ {
				id := i
				if pattern == "concentrated" {
					id = (j*sources + i) / 4
				}
				idx := id
				req.Ranges = append(req.Ranges, ComposeRange{Source: &idx})
				h.Write(corpus[id*sourceSize : (id+1)*sourceSize])
			}
		}
		var want [32]byte
		copy(want[:], h.Sum(nil))
		req.SHA256 = hex.EncodeToString(want[:])
		res, e := s.Compose(context.Background(), req)
		ok(e)
		_, m, e := s.HeadObject("reference", pattern)
		ok(e)
		if m.ObjectSHA256 != req.SHA256 || m.TotalLength != sources*4*sourceSize {
			t.Fatal("native composed identity")
		}
		t.Logf("assemble1668 actual %s size=%d reused=%d rows=%d", pattern, res.Size, res.Reused, len(m.Chunks))
		bodies = append(bodies, body{pattern, m, want})
		s.sealSegments()
	}
	rr, e := s.reachabilityScan(false, nil)
	ok(e)
	opt := defaultCompactOptions()
	opt.TargetBytes = 512 << 10
	opt.MinBytes = 32 << 10
	opt.PackSmall = true
	_, e = s.compactLive(rr.liveSet(), opt)
	ok(e)
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	mark := func() (*liveSet, error) {
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return rr.liveSet(), nil
	}
	report, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if report.Meta == nil || !report.Meta.Published || report.Uncovered != 0 {
		t.Fatalf("actual native protection %+v", report)
	}
	type row struct {
		sum  [32]byte
		n    int64
		pack string
	}
	type recipe struct {
		body
		rows []row
	}
	var recipes []recipe
	covered := map[string]bool{}
	for _, e := range s.protMeta.ents {
		if e.kind == protEntPack {
			covered[handoffPackID(e.path)] = true
		}
	}
	st := s.packSnap()
	for _, b := range bodies {
		rr := recipe{body: b}
		for _, ref := range b.m.Chunks {
			sum, e := decodeHexSHA256(ref.SHA256)
			ok(e)
			loc, yes := packPrimary(s, st, nil, sum, ref.Length)
			if !yes || int(loc.pack) >= len(st.packs) || !covered[st.packs[loc.pack].id] {
				t.Fatal("actual composed chunk not in protected pack")
			}
			rr.rows = append(rr.rows, row{sum, ref.Length, st.packs[loc.pack].id})
		}
		recipes = append(recipes, rr)
	}
	ok(s.Close())
	ok(os.Rename(root, filepath.Join(dir, "offline")))
	for _, nd := range []int{3, 2} {
		p, _, e := protRestorePlaces(domains[:nd], "")
		ok(e)
		sets, e := scanProtSets(p)
		ok(e)
		for _, rec := range recipes {
			for _, window := range []int64{0, 512 << 10, 2 << 20, 4 << 20} {
				type reader struct {
					id string
					r  *protReader
					es []packEntry
					ix map[[32]byte]int
				}
				var cache []reader
				var opens, decoded int
				var helper, peak int64
				closeReader := func(l reader) { helper += l.r.read; decoded += l.r.missed; l.r.close() }
				get := func(x row) []byte {
					at := slices.IndexFunc(cache, func(l reader) bool { return l.id == x.pack })
					if at < 0 {
						rd, _, es, e := protSetReadAny(x.pack, sets, p)
						ok(e)
						opens++
						l := reader{x.pack, rd, es, make(map[[32]byte]int, len(es))}
						for i, e := range es {
							l.ix[e.sha] = i
						}
						if len(cache) == 2 {
							closeReader(cache[1])
							cache = cache[:1]
						}
						cache = append(cache, l)
						at = len(cache) - 1
					}
					l := cache[at]
					copy(cache[1:at+1], cache[:at])
					cache[0] = l
					i, yes := l.ix[x.sum]
					if !yes {
						t.Fatal("native pack hint wrong")
					}
					e := l.es[i]
					out := make([]byte, e.stored)
					_, err := l.r.ReadAt(out, int64(e.off))
					ok(err)
					b, err := decodePackPayloadD(e.codec, out, e.logical, e.sha, nil, fileDictFunc(l.r, l.es), true)
					ok(err)
					if int64(len(b)) != x.n || sha256.Sum256(b) != x.sum {
						t.Fatal("native piece proof")
					}
					return b
				}
				start := time.Now()
				h := sha256.New()
				for lo := 0; lo < len(rec.rows); {
					hi := lo + 1
					used := rec.rows[lo].n
					if window > 0 {
						for hi < len(rec.rows) && used+rec.rows[hi].n <= window {
							used += rec.rows[hi].n
							hi++
						}
					}
					if window == 0 {
						b := get(rec.rows[lo])
						h.Write(b)
						peak = max(peak, int64(len(b)))
					} else {
						groups := map[string][]int{}
						var order []string
						for i := lo; i < hi; i++ {
							id := rec.rows[i].pack
							if _, yes := groups[id]; !yes {
								order = append(order, id)
							}
							groups[id] = append(groups[id], i)
						}
						out := make([][]byte, hi-lo)
						seen := map[[32]byte][]byte{}
						var retained int64
						for _, id := range order {
							for _, i := range groups[id] {
								x := rec.rows[i]
								b := seen[x.sum]
								if b == nil {
									b = get(x)
									seen[x.sum] = b
									retained += int64(len(b))
								}
								out[i-lo] = b
							}
						}
						peak = max(peak, retained)
						for _, b := range out {
							h.Write(b)
						}
					}
					lo = hi
				}
				for _, l := range cache {
					closeReader(l)
				}
				if !bytes.Equal(h.Sum(nil), rec.want[:]) {
					t.Fatal("native full composed exact proof")
				}
				t.Logf("assemble1668 domains=%d pattern=%s window=%d output=%d opens=%d helper=%d reconstructed=%d retained=%d wall_ms=%.3f", nd, rec.key, window, rec.m.TotalLength, opens, helper, decoded, peak, float64(time.Since(start).Microseconds())/1000)
			}
		}
		p.close()
	}
}
