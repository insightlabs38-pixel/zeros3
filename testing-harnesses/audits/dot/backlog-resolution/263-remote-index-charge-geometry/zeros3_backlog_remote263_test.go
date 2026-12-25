package main

import (
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"
)

type remote263Charge struct{ wire, retained int64 }

func TestBacklogRemote263Charges(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var charges []remote263Charge
	for _, family := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, family))
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range []int{8, 32, 128, 512} {
			for trial := 0; trial < 3; trial++ {
				var comp *packCompressor
				if trial == 2 {
					comp = newBlockCompressor(true, 16)
				}
				b, e := s.newPackBuilder(tierHot, comp, n)
				if e != nil {
					t.Fatal(e)
				}
				have := map[[32]byte]bool{}
				for i := 0; i < n; i++ {
					off := ((i + trial*n) * 7919) % (len(raw) - (64 << 10))
					data := raw[off : off+(64<<10)]
					sum := sha256.Sum256(data)
					if have[sum] {
						continue
					}
					have[sum] = true
					b.Add(sum, data)
				}
				path, entries, e := b.Finish()
				if e != nil {
					t.Fatal(e)
				}
				f, e := os.Open(path)
				if e != nil {
					t.Fatal(e)
				}
				st, e := f.Stat()
				if e != nil {
					t.Fatal(e)
				}
				id := hex.EncodeToString(b.sum[:])
				idx, e := buildRemoteReadIndex(f, st.Size(), id, 0)
				f.Close()
				if e != nil {
					t.Fatal(e)
				}
				if e = os.Remove(path); e != nil {
					t.Fatal(e)
				}
				if len(idx) == 0 {
					t.Logf("family=%s records=%d codec=%t no read-index", filepath.Base(family), len(entries), comp != nil)
					continue
				}
				ri, e := parseRemoteReadIndex(idx)
				if e != nil {
					t.Fatal(e)
				}
				// The parsed entries alias the wire bytes; count that backing exactly once.
				lower := int64(len(idx)) + int64(unsafe.Sizeof(*ri)) + int64(cap(ri.entries))*int64(unsafe.Sizeof(remoteReadEntry{}))
				if lower < int64(len(idx)) || ri.bytes != int64(len(idx)) {
					t.Fatal("retained geometry")
				}
				charges = append(charges, remote263Charge{ri.bytes, lower})
				t.Logf("family=%s records=%d indexed=%d codec=%t wire=%d retained_lower=%d payload=%d", filepath.Base(family), len(entries), len(ri.entries), comp != nil, ri.bytes, lower, st.Size())
			}
		}
	}
	if len(charges) < 8 {
		t.Fatal("too few actual sidecars", len(charges))
	}
	var wire, retained int64
	for _, c := range charges {
		wire += c.wire
		retained += c.retained
	}
	t.Logf("actual_indexes=%d total_wire=%d total_retained_lower=%d", len(charges), wire, retained)
	for _, cap := range []int64{wire / 8, wire / 4, wire / 2, wire, remoteReadIndexCacheBytes} {
		for _, pattern := range []string{"burst", "random", "phase"} {
			trace := make([]int, 32768)
			r := rand.New(rand.NewSource(263))
			for i := range trace {
				switch pattern {
				case "burst":
					trace[i] = (i / 32) % len(charges)
				case "random":
					trace[i] = r.Intn(len(charges))
				default:
					trace[i] = (i/8192*5 + r.Intn(min(8, len(charges)))) % len(charges)
				}
			}
			for _, honest := range []bool{false, true} {
				var used, physical, peak int64
				var hit, miss, evictions int
				var order []int
				have := map[int]bool{}
				price := func(i int) int64 {
					if honest {
						return charges[i].retained
					}
					return charges[i].wire
				}
				for _, i := range trace {
					if have[i] {
						hit++
						j := slices.Index(order, i)
						order = append(slices.Delete(order, j, j+1), i)
					} else {
						miss++
						have[i] = true
						order = append(order, i)
						used += price(i)
						physical += charges[i].retained
						for used > cap && len(order) > 1 {
							old := order[0]
							order = order[1:]
							delete(have, old)
							used -= price(old)
							physical -= charges[old].retained
							evictions++
						}
					}
					peak = max(peak, physical)
				}
				t.Logf("controlled_cap=%d pattern=%s honest=%t hits=%d misses=%d evictions=%d physical_peak_lower=%d", cap, pattern, honest, hit, miss, evictions, peak)
			}
		}
	}
}
