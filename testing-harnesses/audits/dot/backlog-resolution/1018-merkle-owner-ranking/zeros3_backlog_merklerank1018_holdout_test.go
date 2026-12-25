package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func actualMerkle1018Holdout(raw []byte, keys []uint64, version map[uint64]int) []byte {
	mb := &repMerkleBuilder{ids: map[string][]byte{}, hash: merkleHashes[1].sum}
	val := func(k uint64) []byte {
		n := 64 + int(k%65)
		off := int((k >> 4) % uint64(len(raw)-n))
		off = (off + version[k]*7919) % (len(raw) - n)
		return raw[off : off+n]
	}
	ks := slices.Clone(keys)
	sort.Slice(ks, func(i, j int) bool { return ks[i] < ks[j] })
	root := mb.build(ks, 64, val)
	var out bytes.Buffer
	if e := merkleSnapshot(repTestMStore{mb}, root, &out); e != nil {
		panic(e)
	}
	return out.Bytes()
}
func TestBacklogMerkleRank1018Holdout(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1018_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	n := 4096
	if os.Getenv("ZEROS3_1018_SMALL") != "" {
		n = 1024
	}
	keys := make([]uint64, n)
	for i := range keys {
		sum := sha256.Sum256(binary.LittleEndian.AppendUint64([]byte("native merkle fixture key"), uint64(i)))
		keys[i] = binary.LittleEndian.Uint64(sum[:8])
	}
	versions := map[uint64]int{}
	for r := 0; r < 8; r++ {
		for j := 0; j < 51; j++ {
			versions[keys[(r*997+j*131)%n]]++
		}
		src := actualMerkle1018Holdout(raw, keys, versions)
		if _, e = s.PutObject("b", fmt.Sprintf("rev-%d", r), src, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	for phase := 0; phase < 2; phase++ {
		if phase == 1 {
			for j := 0; j < 3; j++ {
				k := fmt.Sprintf("rev-%d", j)
				if e = s.DeleteObject("b", k); e != nil {
					t.Fatal(e)
				}
				zero := 0
				pl, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero})
				if e != nil {
					t.Fatal(e)
				}
				if e = s.ApplyHistoryPrune(&pl); e != nil {
					t.Fatal(e)
				}
			}
			s.sealSegments()
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			s.setRepMode(repModePrefer)
		}
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("native deep", e, vr.Issues)
		}
		s.repEnsure()
		s.rep.catMu.RLock()
		cat := s.rep.cat
		if cat == nil || cat.nSections() == 0 {
			t.Fatal("no actual indexed roots")
		}
		shared := 0
		maxOwners := 0
		for _, sec := range cat.secs {
			if len(sec.reps) > 1 {
				shared++
			}
			maxOwners = max(maxOwners, len(sec.reps))
		}
		if shared == 0 || maxOwners < 2 {
			t.Fatal("no genuinely shared section", shared, maxOwners)
		}
		for _, mode := range []string{"sparse", "dense", "unrelated"} {
			v := map[uint64]int{}
			for k, x := range versions {
				v[k] = x
			}
			edit := 24
			if mode == "dense" {
				edit = n / 4
			}
			if mode == "unrelated" {
				edit = n
			}
			for j := 0; j < edit; j++ {
				v[keys[(phase*997+j)%n]] += 25
			}
			src := actualMerkle1018Holdout(raw, keys, v)
			want := sha256.Sum256(src)
			m, e := scanMerkle(bytes.NewReader(src), int64(len(src)))
			if e != nil {
				t.Fatal(e)
			}
			memo := map[[32]byte]repSectionRank{}
			hits := 0
			for _, node := range m.nodes {
				tgot, ok, e := cat.resolve(repMerkleDomain(m.tag, len(m.root)), []byte(node.id))
				if e != nil || !ok || tgot != node.sha {
					continue
				}
				hits++
				var best []repIndex
				var owner [32]byte
				for _, o := range cat.owners(repMerkleDomain(m.tag, len(m.root)), []byte(node.id)) {
					if o.Target != node.sha {
						continue
					}
					for _, id := range o.Reps {
						s := cat.sections(id)
						if best == nil || len(s) < len(best) || len(s) == len(best) && bytes.Compare(id[:], owner[:]) < 0 {
							best = s
							owner = id
						}
					}
				}
				got := cat.bestMerkleSections(repMerkleDomain(m.tag, len(m.root)), node.id, node.sha, memo)
				if !slices.Equal(best, got) {
					t.Fatal("rank oracle")
				}
			}
			if mode == "sparse" && hits < 100 {
				t.Fatal("insufficient actual sharing", hits)
			}
			for trial := 0; trial < 4; trial++ {
				var result [2][]byte
				var hashes [2][32]byte
				var comp [2]map[[32]byte][]byte
				var desc [2]map[[32]byte]*repDesc
				var elapsed [2]int64
				var alloc [2]uint64
				for j := 0; j < 2; j++ {
					arm := (trial + j) % 2
					b := s.newRepBuilder(int64(len(src)), s.repDescLookup, cat)
					b.sink.Abort()
					b.src.mem = map[[32]byte][]byte{}
					b.sink = repMemSink(b.src.mem)
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var r *repObject
					if arm == 0 {
						r, e = b.encodeMerkleStock1018(bytes.NewReader(src), int64(len(src)), cat)
					} else {
						r, e = b.encodeMerkle(bytes.NewReader(src), int64(len(src)), cat)
					}
					if e != nil {
						t.Fatal(e)
					}
					elapsed[arm] = time.Since(at).Nanoseconds()
					runtime.ReadMemStats(&z)
					alloc[arm] = z.TotalAlloc - a.TotalAlloc
					result[arm], e = r.marshal()
					if e != nil {
						t.Fatal(e)
					}
					hashes[arm], e = b.finishRep(r)
					if e != nil {
						t.Fatal(e)
					}
					if e = b.proof(hashes[arm], int64(len(src)), want); e != nil {
						t.Fatal("exact native proof", e)
					}
					comp[arm] = b.src.mem
					desc[arm] = b.descs
					b.close()
				}
				if hashes[0] != hashes[1] || !bytes.Equal(result[0], result[1]) || !reflect.DeepEqual(comp[0], comp[1]) || !reflect.DeepEqual(desc[0], desc[1]) {
					t.Fatal("exact representation/components")
				}
				t.Logf("merklerank1018 phase=%d mode=%s trial=%d nodes=%d known=%d shared_sections=%d max_section_owners=%d rank_memo=%d stock_ns=%d candidate_ns=%d stock_alloc=%d candidate_alloc=%d", phase, mode, trial, len(m.nodes), hits, shared, maxOwners, len(memo), elapsed[0], elapsed[1], alloc[0], alloc[1])
			}
		}
		s.rep.catMu.RUnlock()
	}
}
