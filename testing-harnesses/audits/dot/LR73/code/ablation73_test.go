package main

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"testing"
)

func TestLR73EnvelopeAblation(t *testing.T) {
	hs := hist72(t)
	names := make([]string, 0, len(hs))
	for n := range hs {
		names = append(names, n)
	}
	sort.Strings(names)
	pc := newPackCompressor()
	pr := func(b []byte) int { q, _ := pc.encode(b); return len(q) }
	fmt.Println("ELIDE73\tfamily\tversions\tunique_frames\tstock_payload_B\tsignature_delta_B\trefs_delta_B\tjoint_delta_B\twhole_blob_delta_B\tpure_frames\tpure_layout_mark_delta_B")
	for _, name := range names {
		seen := map[[32]byte]bool{}
		base, shape, refs, joint, blob, pure, mark := 0, 0, 0, 0, 0, 0, 0
		for _, x := range hs[name] {
			a := nativeAsset73(t, x)
			j, start := 0, 0
			for i, b := range a.parts {
				end := a.cuts[i]
				for j < len(a.sig) && a.sig[j].lo < start {
					j++
				}
				k := j
				for k < len(a.sig) && a.sig[k].hi <= end {
					k++
				}
				key := sha256.Sum256(b)
				if !seen[key] {
					seen[key] = true
					w := pr(b)
					base += w
					var s [repCLNumStreams][]byte
					raw, e := repIXSplitCompInto(b, s[:])
					if e != nil {
						t.Fatal(e)
					}
					ss := s
					ss[repCLStE] = nil
					refs += w - pr(repIXPackComp(raw, ss[:]))
					if k > j {
						var p []byte
						prev := 0
						for _, q := range a.sig[j:k] {
							lo, hi := q.lo-start, q.hi-start
							p = append(p, raw[prev:lo]...)
							prev = hi
						}
						p = append(p, raw[prev:]...)
						shape += w - pr(repIXPackComp(p, s[:]))
						joint += w - pr(repIXPackComp(p, ss[:]))
					} else {
						joint += w - pr(repIXPackComp(raw, ss[:]))
					}
					if len(a.blobs) > 0 {
						lo := max(0, a.blobs[0].pre-start)
						hi := min(end, a.blobs[len(a.blobs)-1].hi) - start
						if hi > lo {
							q := append(append([]byte(nil), raw[:lo]...), raw[hi:]...)
							blob += w - pr(repIXPackComp(q, s[:]))
							if lo == 0 && hi == len(raw) {
								loc := selectLoc73(a.blobs, start, end)
								if len(loc) == len(s[repCLStL]) && len(loc) > 0 && loc[0].pre == start && loc[len(loc)-1].hi == end {
									valid := true
									for _, v := range s[repCLStL] {
										if v >= repCLnumBlobKinds {
											valid = false
											break
										}
									}
									if valid {
										v := s
										v[repCLStL] = nil
										pure++
										mark += w - pr(repIXPackComp(raw, v[:]))
									}
								}
							}
						}
					}
				}
				j, start = k, end
			}
		}
		fmt.Printf("ELIDE73\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", name, len(hs[name]), len(seen), base, shape, refs, joint, blob, pure, mark)
	}
}
