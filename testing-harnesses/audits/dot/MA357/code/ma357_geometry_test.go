package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMA357NativeBundleGeometry(t *testing.T) {
	r := newDF22Remote(t)
	defer func() { ma357Observe = nil }()
	for _, size := range []int{1200000, 2400000} {
		dir, bodies := df22Store(t, 16, size)
		df22Init(t, dir, r, fmt.Sprintf("matrix/size%d", size))
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		opt.BundleBelow = 2 << 20
		opt.BundleTarget = 5 << 20
		off, e := s.remoteOffload(opt)
		if e != nil || off.Packs == 0 || size == 1200000 && off.Bundles == 0 {
			t.Fatal("offload", e, off)
		}
		rs, e := remoteStoreFor(dir)
		if e != nil {
			t.Fatal(e)
		}
		keys := slices.Sorted(maps.Keys(bodies))
		for _, n := range []int{4096, 16384, 65536, 0} {
			s.purgeReadCaches()
			for repeat := range 2 {
				var ob ma357Geometry
				prior := rs.snapshot()
				ma357Observe = ob.note
				requests := 8
				if n == 0 {
					requests = 2
				}
				for j := 0; j < requests; j++ {
					for i, k := range keys {
						full := bodies[k]
						entry, m, e := s.headServed("b", k)
						if e != nil || entry.size != int64(len(full)) {
							t.Fatal("head", k, e)
						}
						w := n
						if w == 0 {
							w = len(full)
						}
						start := 0
						if len(full) > w {
							start = (i*23337 + 7 + n*37 + j*172357) % (len(full) - w + 1)
						}
						rd := s.openServedReader(m, byteRange{int64(start), int64(start + w - 1)})
						response := make([]byte, 0, w)
						for {
							d, e := rd.next()
							if e == io.EOF {
								break
							}
							if e != nil {
								rd.close()
								t.Fatal("read", k, e)
							}
							response = append(response, d...)
						}
						rd.close()
						if !bytes.Equal(response, full[start:start+w]) {
							t.Fatal("range", k)
						}
					}
				}
				ma357Observe = nil
				stats := remoteStatsDelta(rs.snapshot(), prior)
				fmt.Printf("MA357 size=%d range=%d repeat=%d requests=%d nonempty=%d bundle=%d multi=%d dense=%d potentialExtraPages=%d GET=%d cached=%d\n", size, n, repeat, len(keys)*requests, ob.flushes, ob.bundles, ob.multi, ob.dense, ob.extra, stats.Gets, stats.PageHits)
			}
		}
		ma357History(t, s, rs, size, keys)
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}

type ma357Geometry struct{ flushes, bundles, multi, dense, extra int }

func (o *ma357Geometry) note(m map[*remoteBody][][2]int64) {
	if len(m) == 0 {
		return
	}
	o.flushes++
	type identity struct {
		root, key, sha string
		size           int64
	}
	type group struct {
		bodies int
		ranges [][2]int64
	}
	found := make(map[identity]group)
	for b, rs := range m {
		if !strings.HasPrefix(b.side.Key, "bundles/") {
			continue
		}
		k := identity{b.root, b.side.Key, b.side.ObjectSHA256, b.side.ObjectSize}
		g := found[k]
		g.bodies++
		g.ranges = append(g.ranges, rs...)
		found[k] = g
	}
	for _, g := range found {
		o.bundles++
		if g.bodies < 2 {
			continue
		}
		o.multi++
		pages := map[int64]bool{}
		lo, hi := int64(1<<62), int64(-1)
		for _, q := range g.ranges {
			a, b := q[0]/remotePageBytes, (q[1]-1)/remotePageBytes
			lo, hi = min(lo, a), max(hi, b)
			for j := a; j <= b; j++ {
				pages[j] = true
			}
		}
		if hi >= lo {
			gap := int(hi-lo+1) - len(pages)
			o.extra += gap
			if gap == 0 {
				o.dense++
			}
		}
	}
}

// This repeats DF22's independent input generator to keep a ground truth
// for all archived payloads without reading them through the system first.
func ma357History(t *testing.T, s *Store, rs *remoteStore, size int, keys []string) {
	rng := rand.New(rand.NewPCG(22, 1))
	shared := make([]byte, size/2)
	for i := range shared {
		shared[i] = byte(rng.IntN(256))
	}
	hist := make(map[string][][]byte)
	for i := 0; i < 16; i++ {
		body := make([]byte, size)
		for k := range body {
			body[k] = byte(rng.IntN(256))
		}
		if i%3 == 0 {
			copy(body[size/4:], shared)
		}
		key := "obj-" + strings.Repeat("x", i/4%3) + string(rune('a'+i/4%26)) + "-" + time.Duration(i/4).String()
		hist[key] = append(hist[key], body)
	}
	for _, sample := range []int{4096, 65536, 0} {
		s.purgeReadCaches()
		var ob ma357Geometry
		ma357Observe = ob.note
		before := rs.snapshot()
		number := 0
		for ix, k := range keys {
			versions, _, err := s.ListVersions("b", k)
			if err != nil || len(versions) != len(hist[k])-1 {
				t.Fatal("archive mismatch", len(versions), len(hist[k]), err)
			}
			for i, v := range versions {
				full := hist[k][i]
				m, err := s.servedManifest(v.manifestUUID, v.manifestSHA256)
				if err != nil {
					t.Fatal(err)
				}
				for j := range 4 {
					n := sample
					if n == 0 {
						n = len(full)
					}
					begin := (ix*23337 + i*41017 + j*172357) % (len(full) - n + 1)
					rd := s.openServedReader(m, byteRange{int64(begin), int64(begin + n - 1)})
					out := make([]byte, 0, n)
					for {
						b, e := rd.next()
						if e == io.EOF {
							break
						}
						if e != nil {
							rd.close()
							t.Fatal(e)
						}
						out = append(out, b...)
					}
					rd.close()
					if !bytes.Equal(out, full[begin:begin+n]) {
						t.Fatalf("history %s/%d range %d+%d not exact", k, i, begin, n)
					}
					number++
				}
			}
		}
		ma357Observe = nil
		delta := remoteStatsDelta(rs.snapshot(), before)
		fmt.Printf("MA357HIST size=%d range=%d requests=%d nonempty=%d bundle=%d multi=%d dense=%d potentialExtraPages=%d GET=%d cached=%d\n", size, sample, number, ob.flushes, ob.bundles, ob.multi, ob.dense, ob.extra, delta.Gets, delta.PageHits)
	}
}
