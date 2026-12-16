package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type ma4298Wire struct {
	uuid string
	raw  []byte
	sig  repFileSignature
}

func ma4298Roots(t *testing.T, shape string, n, width int, real *repRoot) []ma4298Wire {
	t.Helper()
	out := make([]ma4298Wire, 0, n)
	for i := range n {
		r := &repRoot{}
		if shape == "real-opaque" {
			*r = *real
		} else {
			r.ObjSize = 1 << 26
			r.ObjSHA = sha256.Sum256([]byte(fmt.Sprintf("object-%d", i)))
			r.Rep = sha256.Sum256([]byte(fmt.Sprintf("head-%d", i)))
			r.Descs = make(map[[32]byte]*repDesc, 4)
			for j := range 4 {
				refs := make([]repChunkRef, width)
				var n int64
				for k := range refs {
					refs[k].Len = uint32(32768 + (k*75079)%49153)
					refs[k].SHA[0], refs[k].SHA[1] = byte(k), byte(k>>8)
					n += int64(refs[k].Len)
				}
				id := sha256.Sum256([]byte(fmt.Sprintf("profile-%d/%d", i, j)))
				r.Descs[id] = &repDesc{Size: n, Refs: refs}
			}
		}
		r.ManifestUUID = fmt.Sprintf("018f7271-0000-7000-8000-%012x", i+1)
		wire, e := r.marshal()
		mustOK(t, e)
		out = append(out, ma4298Wire{uuid: r.ManifestUUID, raw: wire, sig: repFileSignature{size: int64(len(wire)), ino: uint64(i + 1), mtime: 4}})
	}
	return out
}

func TestMA4298RootCacheHeap(t *testing.T) {
	top := os.Getenv("ZEROS3_MA4298_ROOT")
	var pin struct {
		Size   int
		Sha256 string
	}
	m, e := os.ReadFile(filepath.Join(top, "fixture.json"))
	mustOK(t, e)
	mustOK(t, json.Unmarshal(m, &pin))
	data, e := os.ReadFile(filepath.Join(top, "data", "duckdb-mixed-list.parquet"))
	mustOK(t, e)
	if len(data) != pin.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != pin.Sha256 {
		t.Fatal("public fixture digest differs")
	}
	l := &repLab{t: t, dir: t.TempDir(), mode: repModePrefer, want: map[string][]byte{}}
	l.open()
	t.Cleanup(l.close)
	mustOK(t, l.s.CreateBucket("b"))
	l.put("opaque.parquet", data)
	l.offline(func() {})
	ent, _ := l.manifest("opaque.parquet")
	public := repMustRoot(t, l.s, ent.manifestUUID)
	if len(public.Descs) == 0 {
		t.Fatal("need a real virtual fixture")
	}
	rounds := 4
	if testRace {
		rounds = 1
	}
	for _, p := range []struct {
		name        string
		roots, refs int
	}{
		{"real-opaque", 72, 0}, {"modeled-small", 64, 32}, {"modeled-mid", 48, 768}, {"modeled-large", 24, 8192},
	} {
		t.Run(p.name, func(t *testing.T) {
			wire := ma4298Roots(t, p.name, p.roots, p.refs, public)
			for _, max := range []int64{repReadCacheBytes, 1 << 30} {
				for r := range rounds {
					var kept, hit [2]int
					var off [2]int64
					for a := range 2 {
						v := (r + a) & 1
						cache := newRepReadCache(max)
						runtime.GC()
						var b, e runtime.MemStats
						runtime.ReadMemStats(&b)
						for _, row := range wire {
							parsed, err := unmarshalRepRoot(row.raw)
							mustOK(t, err)
							if parsed.ManifestUUID != row.uuid {
								t.Fatal("decoded root changed")
							}
							if v == 0 {
								for _, d := range parsed.Descs {
									d.offs = d.computeOffsets()
								}
							}
							cache.putRoot(parsed, int64(len(row.raw)), row.sig)
						}
						kept[v] = len(cache.roots)
						for _, x := range cache.roots {
							for _, d := range x.root.Descs {
								off[v] += int64(len(d.offs)) * 8
							}
						}
						for _, row := range wire {
							if got := cache.getRoot(row.uuid, row.sig); got != nil {
								hit[v]++
								if got.ManifestUUID != row.uuid {
									t.Fatal("root signature rejected correctness")
								}
								bad := row.sig
								bad.mtime++
								if cache.getRoot(row.uuid, bad) != nil {
									t.Fatal("stale signature accepted")
								}
							}
						}
						runtime.GC()
						runtime.ReadMemStats(&e)
						occupied := int64(e.HeapAlloc) - int64(b.HeapAlloc)
						if kept[v] == 0 || hit[v] != kept[v] {
							t.Fatal("unexpected root policy", kept, v, hit)
						}
						t.Logf("MA4298 heap shape=%s budget=%d round=%d arm=%d roots=%d hits=%d charge=%d nominal_offsets=%d retained=%d", p.name, max, r, v, kept[v], hit[v], cache.cost, off[v], occupied)
						runtime.KeepAlive(cache)
						runtime.KeepAlive(wire)
					}
					if kept[0] != kept[1] || hit[0] != hit[1] || off[0] < off[1] {
						t.Fatal("derived layout altered cache policy or grew table", kept, hit, off)
					}
				}
			}
		})
	}
	t.Log("MA4298 exact packed and dense signature/cache controls")
}
