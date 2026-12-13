package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"testing"
)

func lr800Input(t *testing.T, env string) ([]byte, map[string][]byte) {
	t.Helper()
	f, e := os.Open(os.Getenv(env))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	body, e := io.ReadAll(z)
	if e != nil {
		t.Fatal(e)
	}
	r := tar.NewReader(bytes.NewReader(body))
	files := make(map[string][]byte)
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 8192 || h.Size > 4<<20 {
			continue
		}
		i := bytes.IndexByte([]byte(h.Name), '/')
		if i < 0 {
			continue
		}
		d, e := io.ReadAll(r)
		if e != nil {
			t.Fatal(e)
		}
		files[h.Name[i+1:]] = d
	}
	return body, files
}

func lr800Add(t *testing.T, s *Store, tbl *digestTable, id int, parts ...[]byte) wholeMember {
	t.Helper()
	var readers []io.Reader
	var n int64
	for _, p := range parts {
		readers = append(readers, bytes.NewReader(p))
		n += int64(len(p))
	}
	h := sha256.New()
	ing, e := s.ingestStream(io.TeeReader(io.MultiReader(readers...), h), true, ingestOptions{size: n, overlapFlush: true})
	if e != nil {
		t.Fatal(e)
	}
	obj, e := s.commitIngested("b", fmt.Sprint(id), ing, "application/octet-stream", nil, putCondition{})
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	w := wholeMember{total: n}
	copy(w.want[:], h.Sum(nil))
	for _, c := range m.Chunks {
		d, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			t.Fatal(e)
		}
		k, _ := tbl.add(d, c.Length)
		w.refs = append(w.refs, uint32(k))
	}
	return w
}
func lr800Cost(s *Store, tbl *digestTable) func(uint32) int64 {
	snap := s.packSnap()
	return func(c uint32) int64 {
		d := tbl.keys[c]
		if l, ok := snap.lookup(d); ok {
			return int64(l.stored) + snap.locEntry(d, l).recHdr()
		}
		return tbl.lens[c]
	}
}
func lr800Choose(tbl *digestTable, ms []wholeMember, ids []int32, stock *wholePlan, budget int64, cost func(uint32) int64) (*wholePlan, string) {
	if len(ids) != 2 || budget <= 0 || len(stock.seqR) < 128 || len(stock.seqR) > 8192 {
		return stock, "shape"
	}
	var src [2][]uint32
	keys := make(map[uint32]uint32)
	var global []uint32
	for j, g := range ids {
		src[j] = make([]uint32, 0, len(ms[g].refs))
		for _, c := range ms[g].refs {
			v, ok := keys[c]
			if !ok {
				v = uint32(len(global))
				keys[c] = v
				global = append(global, c)
			}
			src[j] = append(src[j], v)
		}
	}
	if len(stock.reads)*100 < len(global)*105 {
		return stock, "little-reuse-pressure"
	}
	cs := make([]int64, len(global))
	local := &digestTable{keys: make([][32]byte, len(global)), lens: make([]int64, len(global))}
	for i, c := range global {
		cs[i] = cost(c)
		local.lens[i] = tbl.lens[c]
	}
	m, c, _, _, _, ok := lr796Sparse(src[0], src[1], cs, 1<<17)
	if !ok {
		return stock, "match-cap"
	}
	q := lr794SamePolicy(local, m, c, budget)
	var old, new int64
	for _, c := range stock.reads {
		old += cs[keys[c]]
	}
	for i, c := range q.reads {
		new += cs[c]
		q.reads[i] = global[c]
	}
	if len(q.reads) > len(stock.reads) || new*10 > old*9 {
		return stock, "no-material-gain"
	}
	for i, j := range q.seqM {
		q.seqM[i] = uint32(ids[j])
	}
	return q, "selected"
}

func TestLR800NaturalVerificationCoverage(t *testing.T) {
	cm0, files0 := lr800Input(t, "LR790_CMAKE_0")
	cm1, files1 := lr800Input(t, "LR790_CMAKE_1")
	cu0, _ := lr800Input(t, "LR790_CURL_0")
	cu1, _ := lr800Input(t, "LR790_CURL_1")
	var common []string
	for k := range files0 {
		if _, ok := files1[k]; ok {
			common = append(common, k)
		}
	}
	sort.Slice(common, func(i, j int) bool {
		a, b := common[i], common[j]
		if len(files0[a]) != len(files0[b]) {
			return len(files0[a]) > len(files0[b])
		}
		return a < b
	})
	common = common[:min(100, len(common))]
	for _, lane := range []struct {
		name    string
		parts   [][][]byte
		members bool
		want    bool
	}{
		{"natural-release-tars", [][][]byte{{cm0}, {cm1}, {cu0}, {cu1}}, false, false},
		{"natural-cmake-large-members", nil, true, false},
		{"controlled-cmake-rotation-plus-curl", [][][]byte{{cm0, cm1}, {cm1, cm0}, {cu0}, {cu1}}, false, true},
	} {
		t.Run(lane.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			tab := newDigestTable(0)
			var ms []wholeMember
			add := func(a ...[]byte) { ms = append(ms, lr800Add(t, s, tab, len(ms), a...)) }
			if lane.members {
				for _, k := range common {
					add(files0[k])
					add(files1[k])
				}
			} else {
				for _, p := range lane.parts {
					add(p...)
				}
			}
			scratch := wholeScratch(tab)
			groups := wholeGroups(tab, ms, s.wholeOrder(tab, ms))
			cost := lr800Cost(s, tab)
			for _, budget := range []int64{1 << 20, 8 << 20, 64 << 20} {
				all := planWholeGroups(tab, ms, groups, budget, scratch)
				var concat []uint32
				var pick, stockReads, altReads int
				var stockBytes, altBytes int64
				reasons := map[string]int{}
				for _, g := range groups {
					p := planWholeGroups(tab, ms, [][]int32{g}, budget, scratch)
					concat = append(concat, p.reads...)
					q, reason := lr800Choose(tab, ms, g, p, budget, cost)
					reasons[reason]++
					if q.peak > budget || len(p.seqR) != len(q.seqR) {
						t.Fatal("invalid alternative")
					}
					stockReads += len(p.reads)
					altReads += len(q.reads)
					for _, c := range p.reads {
						stockBytes += cost(c)
					}
					for _, c := range q.reads {
						altBytes += cost(c)
					}
					if reason == "selected" {
						pick++
						// runWhole takes the full member array, so compact this two-member
						// schedule to its own members before validating all original hashes.
						a, b := uint32(g[0]), uint32(g[1])
						for i, j := range q.seqM {
							switch j {
							case a:
								q.seqM[i] = 0
							case b:
								q.seqM[i] = 1
							default:
								t.Fatal("unexpected member")
							}
						}
						s.runWhole(tab, []wholeMember{ms[a], ms[b]}, q, 2, func(j int, k, d string) { t.Errorf("member %d %s %s", j, k, d) })
					}
				}
				if !slices.Equal(concat, all.reads) {
					t.Fatal("group anchoring changed stock read order")
				}
				if budget == 64<<20 && lane.want && pick == 0 {
					t.Fatal("positive control never selected")
				}
				t.Logf("LR800 %s budget=%d roots=%d groups=%d selected=%d reads=%d/%d stored_est=%d/%d reasons=%v", lane.name, budget, len(ms), len(groups), pick, stockReads, altReads, stockBytes, altBytes, reasons)
			}
		})
	}
}
