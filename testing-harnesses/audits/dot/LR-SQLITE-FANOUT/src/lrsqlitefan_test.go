package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"sort"
	"sync/atomic"
	"testing"
)

var lrSQLiteFan atomic.Int64

type lrsfMem map[[32]byte][]byte

func (m lrsfMem) Size(k [32]byte) (int64, error) {
	b, ok := m[k]
	if !ok {
		return 0, errRepMissing
	}
	return int64(len(b)), nil
}
func (m lrsfMem) ReadAt(k [32]byte, p []byte, o int64) (int, error) {
	b, ok := m[k]
	if !ok {
		return 0, errRepMissing
	}
	return bytes.NewReader(b).ReadAt(p, o)
}
func lrsfBad(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestLRSQLiteFanout(t *testing.T) {
	for _, ps := range []int{512, 4096} {
		t.Run(fmt.Sprint(ps), func(t *testing.T) {
			type bill struct{ pages, node map[[32]byte]int64 }
			h := map[int64][]bill{}
			priced := map[[32]byte]int64{}
			for _, st := range []string{"initial", "mutated", "incremental", "rebuilt"} {
				path := fmt.Sprintf("../../lr-sqlite-relocation/data/%d/%s.db", ps, st)
				b, e := os.ReadFile(path)
				lrsfBad(t, e)
				want := sha256.Sum256(b)
				for _, fan := range []int64{16, 32, 64, 128, 256} {
					lrSQLiteFan.Store(fan)
					m := lrsfMem{}
					pages, node := map[[32]byte]int64{}, map[[32]byte]int64{}
					add := func(k [32]byte, v []byte) int64 {
						if m[k] == nil {
							m[k] = bytes.Clone(v)
						}
						if n := priced[k]; n != 0 {
							return n
						}
						n := packPriceLen(v) + packRecordBytes
						priced[k] = n
						return n
					}
					head, nodes, e := sqliteEncode(bytes.NewReader(b), int64(len(b)), func(id [32]byte, v []byte, isNode bool) error {
						cost := add(id, v)
						if isNode {
							node[id] = cost
						} else {
							pages[id] = cost
						}
						return nil
					})
					lrsfBad(t, e)
					rep := &repObject{Kind: repKindSQLite, Size: int64(len(b)), Recipe: head}
					for _, id := range nodes {
						rep.Members = append(rep.Members, repMember{Role: repStored, SHA: id, Size: int64(len(m[id]))})
					}
					raw, e := rep.marshal()
					lrsfBad(t, e)
					id := sha256.Sum256(raw)
					node[id] = add(id, raw)
					env := &repEnv{Src: m, Limits: repProdLimits}
					var out bytes.Buffer
					n, sha, e := env.reconstruct(id, &out)
					lrsfBad(t, e)
					if n != int64(len(b)) || sha != want || !bytes.Equal(out.Bytes(), b) {
						t.Fatal("reconstructed native SQLite differs")
					}
					h[fan] = append(h[fan], bill{pages, node})
					for _, lane := range []struct {
						name string
						n, q int64
					}{
						{"spread-4k", 4096, 240}, {"edge-4k", 4096, 128}, {"spread-64k", 64 << 10, 128},
					} {
						var obs []int64
						qn := lane.q
						if lane.name == "edge-4k" {
							qn = min(qn, int64(len(b))/(64*int64(ps))-1)
						}
						for ix := int64(0); ix < qn; ix++ {
							off := (int64(len(b)) - lane.n) * ix / max(1, qn-1)
							if lane.name == "edge-4k" {
								off = (ix+1)*64*int64(ps) - 17
							}
							end := min(off+lane.n, int64(len(b)))
							if off < 0 || off >= end {
								t.Fatal("bad sample coordinates")
							}
							first, last := (off/int64(ps))/fan, ((end-1)/int64(ps))/fan
							var c int64
							for _, nid := range nodes[first : last+1] {
								c += node[nid]
							}
							obs = append(obs, c)
						}
						sort.Slice(obs, func(i, j int) bool { return obs[i] < obs[j] })
						var all int64
						for _, x := range obs {
							all += x
						}
						t.Logf("LRSF fixture=%d state=%s fan=%d lane=%s requests=%d metaSum=%d meta95=%d coldMeta95=%d rootPaid=%d nodes=%d sha=%x rep=%x", ps, st, fan, lane.name, len(obs), all, obs[(len(obs)*95-1)/100], obs[(len(obs)*95-1)/100]+node[id], node[id], len(nodes), sha, id)
					}
				}
			}
			for _, fan := range []int64{16, 32, 64, 128, 256} {
				hs := h[fan]
				for _, keep := range []int{1, 3, 4} {
					pm, nm := map[[32]byte]int64{}, map[[32]byte]int64{}
					for _, z := range hs[len(hs)-keep:] {
						for i, v := range z.pages {
							pm[i] = v
						}
						for i, v := range z.node {
							nm[i] = v
						}
					}
					var page, meta int64
					for _, v := range pm {
						page += v
					}
					for id, v := range nm {
						if pm[id] == 0 {
							meta += v
						}
					}
					t.Logf("LRSF fixture=%d keep=%d fan=%d body=%d metadata=%d total=%d records=%d", ps, keep, fan, page, meta, page+meta, len(nm))
				}
			}
		})
	}
}
