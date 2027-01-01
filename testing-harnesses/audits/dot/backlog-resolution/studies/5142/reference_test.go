package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
	"time"
)

type zrange5123 struct{ off, n int64 }
type zunit5123 struct {
	model, explicit []byte
	choice          bool
	seg             int
	extra           int64
}
type zprice5123 struct {
	low, hi, price int64
	digest         [32]byte
}

func zpriceUnit5123(b []byte) int64 {
	if len(b) < zsUnitInline {
		return int64(len(b))
	}
	return packPriceLen(b) + packRecordBytes + 32
}
func zfiles5123(t *testing.T, dir string) (logical, allocated int64) {
	t.Helper()
	if e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		st, e := d.Info()
		if e != nil {
			return e
		}
		logical += st.Size()
		allocated += st.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return
}
func zprepare5123(t *testing.T, raw, plain []byte) (*repZSSkeleton, []zunit5123, []zsSeg, []uint64, []uint64) {
	t.Helper()
	var ma, ex, pa, pb bytes.Buffer
	m, e := repZSParse(bytes.NewReader(raw), &pa, &ma, repZSOptions{repZSLimits: repZstdLimits()})
	if e != nil {
		t.Fatal(e)
	}
	x, e := repZSParse(bytes.NewReader(raw), &pb, &ex, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: true})
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(plain, pa.Bytes()) || !bytes.Equal(plain, pb.Bytes()) || len(m.Skeleton.Frames) != 1 || len(x.Skeleton.Frames) != 1 || len(m.UnitSizes) != len(x.UnitSizes) {
		t.Fatal("unsupported reference layout")
	}
	sizes, e := zsBlockSizes(bytes.NewReader(raw), int64(len(raw)), m.Skeleton)
	if e != nil {
		t.Fatal(e)
	}
	segs, e := zsLayout(m.Skeleton, sizes, int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	reach, e := zsBlockReach(m.Skeleton, bytes.NewReader(ma.Bytes()), bytes.NewReader(plain))
	if e != nil {
		t.Fatal(e)
	}
	var out []zunit5123
	a, b, i := 0, 0, 0
	for si, sg := range segs {
		if sg.block < 0 {
			continue
		}
		k, l := m.Skeleton.Frames[0].Blocks[sg.block], x.Skeleton.Frames[0].Blocks[sg.block]
		if k.Type != l.Type || k.DecLen != l.DecLen || k.NSeq != l.NSeq || k.HasUnit() != l.HasUnit() {
			t.Fatal("incompatible parsed arms", si)
		}
		if k.HasUnit() {
			na, nb := int(m.UnitSizes[i]), int(x.UnitSizes[i])
			u, v := ma.Bytes()[a:a+na], ex.Bytes()[b:b+nb]
			out = append(out, zunit5123{u, v, k.Model, si, zpriceUnit5123(v) - zpriceUnit5123(u)})
			a, b, i = a+na, b+nb, i+1
		}
	}
	if a != ma.Len() || b != ex.Len() {
		t.Fatal("unit count mismatch")
	}
	return m.Skeleton, out, segs, sizes, reach
}
func zselect5123(plain []byte, sk *repZSSkeleton, units []zunit5123, segs []zsSeg, reach []uint64, queries []zrange5123, budget int64) (map[int]bool, int64, int64, int64) {
	// True incumbent CDC boundaries and per-chunk packed-price function. This
	// remains a planning proxy; actual storage and signed counters follow.
	c := newCDCChunker(bytes.NewReader(plain))
	defer c.release()
	var parts []zprice5123
	var pos int64
	for {
		p, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		n := int64(len(p))
		parts = append(parts, zprice5123{pos, pos + n, packPriceLen(p) + packRecordBytes, sha256.Sum256(p)})
		pos += n
	}
	cost := func(lo, hi int64) int64 {
		if hi <= lo {
			return 0
		}
		var v int64
		seen := map[[32]byte]bool{}
		i := sort.Search(len(parts), func(i int) bool { return parts[i].hi > lo })
		for ; i < len(parts) && parts[i].low < hi; i++ {
			if !seen[parts[i].digest] {
				seen[parts[i].digest] = true
				v += parts[i].price
			}
		}
		return v
	}
	reachAt := make([]int64, len(segs))
	for i := range reachAt {
		reachAt[i] = -1
	}
	ci := 0
	for i, sg := range segs {
		if sg.block >= 0 && sk.Frames[0].Blocks[sg.block].Type == repZSBlockCompressed {
			reachAt[i] = int64(reach[ci])
			ci++
		}
	}
	bySeg := map[int]int{}
	for i, u := range units {
		if u.choice {
			bySeg[u.seg] = i
		}
	}
	selected := map[int]bool{}
	value := func() int64 {
		var total int64
		for _, q := range queries {
			i := sort.Search(len(segs), func(i int) bool { return segs[i].off+segs[i].n > q.off })
			for i < len(segs) && segs[i].block < 0 && segs[i].off < q.off+q.n {
				i++
			}
			if i >= len(segs) || segs[i].off >= q.off+q.n {
				continue
			}
			start, lo := segs[i].plain, segs[i].plain
			for j := i; j < len(segs) && segs[j].off < q.off+q.n; j++ {
				if idx, ok := bySeg[j]; ok && !selected[idx] && reachAt[j] >= 0 {
					lo = min(lo, max(0, segs[j].plain-reachAt[j]))
				}
			}
			total += cost(lo, start)
		}
		return total
	}
	original := value()
	prev := original
	var charged int64
	// Deterministic exact marginal benefit against actual crossing queries.
	// Price-changing overlap is recomputed after every selected unit.
	for {
		best := -1
		var bestGain int64
		bestScore := float64(0)
		for i, u := range units {
			if !u.choice || selected[i] || charged+u.extra > budget {
				continue
			}
			selected[i] = true
			gain := prev - value()
			delete(selected, i)
			score := float64(gain) / float64(max(int64(1), u.extra))
			if gain > 0 && (best < 0 || score > bestScore || score == bestScore && i < best) {
				best, bestGain, bestScore = i, gain, score
			}
		}
		if best < 0 {
			break
		}
		selected[best] = true
		charged += units[best].extra
		prev -= bestGain
	}
	return selected, charged, original, prev
}
func zmixed5123(t *testing.T, base *repZSSkeleton, units []zunit5123, segs []zsSeg, sel map[int]bool, raw, plain []byte) (*repZSSkeleton, [][]byte, []uint64) {
	t.Helper()
	sk, e := repZSUnmarshal(base.Marshal(), repZstdLimits())
	if e != nil {
		t.Fatal(e)
	}
	var data [][]byte
	var flat bytes.Buffer
	for i, u := range units {
		v := u.model
		if sel[i] {
			if !u.choice {
				t.Fatal("selected unsupported block")
			}
			sk.Frames[0].Blocks[segs[u.seg].block].Model = false
			v = u.explicit
		}
		data = append(data, v)
		flat.Write(v)
	}
	var out bytes.Buffer
	_, e = repZSReplay(&out, sk.Marshal(), bytes.NewReader(flat.Bytes()), bytes.NewReader(plain), repZstdLimits())
	if e != nil || !bytes.Equal(out.Bytes(), raw) {
		t.Fatal("mixed complete original-wire proof", e)
	}
	r, e := zsBlockReach(sk, bytes.NewReader(flat.Bytes()), bytes.NewReader(plain))
	if e != nil {
		t.Fatal(e)
	}
	return sk, data, r
}

// Build actual CAS components using the existing native table/codec child
// writers. This is test-only explicit construction, not a production policy.
func zroot5123(t *testing.T, s *Store, man manifestV1, sk *repZSSkeleton, units [][]byte, sizes, reach []uint64, raw, plain []byte) *repRoot {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s.repEnsure()
	b := s.newRepBuilder(man.TotalLength, s.repDescLookup, nil)
	defer b.close()
	b.depth = 1
	b.seek = true
	// Actual pack sink for every arm, rather than a modeled packed price or
	// one file per unit; use the same incumbent native pack writer.
	b.sink.Abort()
	b.big = true
	b.sink = b.newSink()
	f, e := b.codecTemp()
	must(e)
	defer repRemoveTemp(f)
	_, e = f.Write(plain)
	must(e)
	child, e := b.encodeCodecPlain(f, int64(len(plain)))
	must(e)
	sink := repCodecSink{b: b}
	for i, u := range units {
		must(sink.Unit(i, u))
	}
	ir := sk.Marshal()
	table := binary.AppendUvarint(nil, uint64(len(ir)))
	table = append(table, ir...)
	table = binary.AppendUvarint(table, uint64(len(units)))
	table = append(table, sink.meta...)
	members, e := b.codecTable(table)
	must(e)
	r := &repObject{Kind: repKindZstd, Size: int64(len(raw)), Members: members, Recipe: binary.AppendUvarint(nil, uint64(len(members)))}
	r.Members = append(r.Members, repMember{Role: repDerived, SHA: sha256.Sum256(plain), Size: int64(len(plain)), Child: child})
	r.Recipe = repReachAppend(repSeekAppend(r.Recipe, sizes), reach)
	id, e := b.finishRep(r)
	must(e)
	must(b.flush())
	must(b.proof(id, int64(len(raw)), sha256.Sum256(raw)))
	cl, e := b.env.reachable(id)
	must(e)
	root := &repRoot{ManifestUUID: man.ManifestUUID, ObjSHA: sha256.Sum256(raw), ObjSize: int64(len(raw)), Rep: id, Descs: map[[32]byte]*repDesc{}}
	for _, oid := range cl.Order {
		if d := b.src.desc(oid); d != nil {
			root.Descs[oid] = d
		}
	}
	// Canonical descriptor floor validation, as the incumbent constructor does.
	_, e = repFloorOf(b.env, cl)
	must(e)
	return root
}
func TestNativeSelectiveZstdUnits5142(t *testing.T) {
	root := os.Getenv("ZS_ROOT5142")
	goRoot := os.Getenv("ZS_GO_ROOT")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(root, "studies/5061/out/source.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &inv); e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var corpus [][]byte
	for _, name := range []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go", "cmd/cgo/gcc.go"} {
		var v []byte
		for _, p := range inv {
			if p.Name == name {
				v, e = os.ReadFile(filepath.Join(goRoot, "src", name))
				must(e)
				h := sha256.Sum256(v)
				if len(v) != p.Bytes || hex.EncodeToString(h[:]) != p.SHA256 {
					t.Fatal("source pin", name)
				}
				break
			}
		}
		if len(v) == 0 {
			t.Fatal(name)
		}
		corpus = append(corpus, v)
	}
	engine, e := os.ReadFile(filepath.Join(root, "owner247/zeros3.go"))
	must(e)
	for fi, plain := range [][]byte{bytes.Join(corpus, nil), engine} {
		name := []string{"compiler-cgo", "actual-owner"}[fi]
		c := exec.Command("zstd", "-q", "-3", "--target-compressed-block-size=4096", "-c")
		c.Stdin = bytes.NewReader(plain)
		raw, e := c.Output()
		must(e)
		parseStart := time.Now()
		sk, units, segs, sizes, reach := zprepare5123(t, raw, plain)
		parseMS := float64(time.Since(parseStart).Microseconds()) / 1000
		var choice []int
		var base int64
		for i, u := range units {
			base += zpriceUnit5123(u.model)
			if u.choice {
				choice = append(choice, i)
			}
		}
		if len(choice) < 8 {
			t.Fatal("insufficient model blocks", name, len(choice))
		}
		gen := func(seed int64, hot bool) []zrange5123 {
			rng := rand.New(rand.NewSource(seed))
			var qs []zrange5123
			for i := 0; i < 32; i++ {
				lo := 0
				if hot && i%4 != 0 {
					lo = len(choice) * 3 / 4
				}
				u := units[choice[lo+rng.Intn(len(choice)-lo)]]
				seg := segs[u.seg]
				off := seg.off
				if i%3 == 1 {
					off += seg.n / 2
				} else if i%3 == 2 {
					off += max(0, seg.n-2048)
				}
				qs = append(qs, zrange5123{off, min(int64(4096), int64(len(raw))-off)})
			}
			return qs
		}
		training := gen(51231+int64(fi), false)
		hotTrain := gen(51232+int64(fi), true)
		held := gen(51233+int64(fi), false)
		hotHeld := gen(51234+int64(fi), true)
		planStart := time.Now()
		u, ud, uo, un := zselect5123(plain, sk, units, segs, reach, training, base/20)
		uniformPlanMS := float64(time.Since(planStart).Microseconds()) / 1000
		planStart = time.Now()
		h, hd, ho, hn := zselect5123(plain, sk, units, segs, reach, hotTrain, base/20)
		hotPlanMS := float64(time.Since(planStart).Microseconds()) / 1000
		all := map[int]bool{}
		for _, i := range choice {
			all[i] = true
		}
		t.Logf("family=%s raw=%d plain=%d blocks=%d modeled=%d base_unit_price=%d budget=%d uniform_selected=%d planned_delta=%d proxy=%d/%d hot_selected=%d planned_delta=%d proxy=%d/%d parse_ms=%.3f uniform_plan_ms=%.3f hot_plan_ms=%.3f raw_sha=%x", name, len(raw), len(plain), len(sk.Frames[0].Blocks), len(choice), base, base/20, len(u), ud, uo, un, len(h), hd, ho, hn, parseMS, uniformPlanMS, hotPlanMS, sha256.Sum256(raw))
		for ai, sel := range []map[int]bool{nil, u, h, all} {
			label := []string{"model", "uniform5", "hot5", "explicit"}[ai]
			t.Run(name+"/"+label, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				mixed, data, r := zmixed5123(t, sk, units, segs, sel, raw, plain)
				// Match native constructor admission bounds before storing
				// any test arm. An all-explicit or mixed arm may legitimately
				// refuse; do not force a signed publication outside policy.
				irBytes := len(mixed.Marshal())
				var descBytes, metaBytes, packed int64
				for _, u := range data {
					descBytes += int64(len(u))
					metaBytes += int64(len(binary.AppendUvarint(nil, uint64(len(u)))))
					if len(u) < gzUnitInline {
						metaBytes += int64(len(u))
					} else {
						metaBytes += 32
					}
					if len(u) >= zsUnitInline {
						packed += packPriceLen(u) + packRecordBytes
					}
				}
				checkSink := repCodecSink{descriptionBytes: descBytes, meta: make([]byte, metaBytes)}
				admit := checkSink.admitDescription(int64(len(raw)), irBytes)
				if ai != 0 {
					meta := int64(irBytes) + metaBytes + 20
					admit = nil
					if meta > maxZsTable || packed+meta > int64(len(raw))+64<<10 {
						admit = errRepUnsupported
					}
				}
				if admit != nil {
					t.Logf("family=%s arm=%s selected=%d status=native_budget_refused packed_units=%d metadata_bytes=%d reason=%v", name, label, len(sel), packed, int64(irBytes)+metaBytes+20, admit)
					return
				}
				dir := t.TempDir()
				s, e := openStoreWith(dir, true, nsCheckpointDefault(), true)
				must(e)
				defer s.Close()
				must(s.CreateBucket("source-fixture"))
				obj, e := s.PutObject("source-fixture", "frame.zst", raw, "application/zstd", nil)
				must(e)
				man, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
				must(e)
				before, beforeAlloc := zfiles5123(t, dir)
				buildStart := time.Now()
				native := zroot5123(t, s, man, mixed, data, sizes, r, raw, plain)
				buildMS := float64(time.Since(buildStart).Microseconds()) / 1000
				after, afterAlloc := zfiles5123(t, dir)
				previous, e := s.authLoad(native.ObjSHA)
				must(e)
				g := uint64(1)
				if previous != nil {
					g = previous.Gen + 1
				}
				rec := &authRecord{SHA: native.ObjSHA, Size: native.ObjSize, Gen: g, Form: authFormRep, Root: native}
				_, _, e = s.authProveContext(context.Background(), rec, nil, 0)
				must(e)
				must(s.authPublish(rec))
				owns, e := s.authOwnChunks(rec)
				must(e)
				source := s.newRepSource(nil, nil)
				seen := map[[32]byte]bool{}
				var logical int64
				for _, p := range owns {
					sum, e := decodeHexSHA256(p.SHA256)
					must(e)
					if seen[sum] {
						continue
					}
					seen[sum] = true
					_, e = source.chunk(sum, p.Length)
					must(e)
					logical += p.Length
				}
				stored := source.stats.StoredBytes
				source.close()
				cred := Credentials{AccessKeyID: "test-archive-local", SecretAccessKey: "test-private-scratch-archive"}
				srv := httptest.NewServer(NewServer(s, cred, defaultRegion))
				defer srv.Close()
				cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: defaultRegion, HTTPClient: srv.Client()}
				read := func(q zrange5123) (repReadStats, repCodecTrace) {
					var a repReadStats
					var b repCodecTrace
					repSourceObserver = func(x repReadStats, y repCodecTrace) {
						a.Chunks += x.Chunks
						a.StoredBytes += x.StoredBytes
						a.LogicalBytes += x.LogicalBytes
						b.add(y)
					}
					resp, got, e := cfg.signAndDo(context.Background(), http.MethodGet, "/source-fixture/frame.zst", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", q.off, q.off+q.n-1)})
					repSourceObserver = nil
					must(e)
					if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, raw[q.off:q.off+q.n]) {
						t.Fatal("signed precise range", resp.StatusCode, q)
					}
					return a, b
				}
				s.SetWindowCache(0)
				for pi, qs := range [][]zrange5123{held, hotHeld} {
					for repeat := 0; repeat < 3; repeat++ {
						if repeat == 1 {
							s.SetWindowCache(16 << 20)
						}
						var a repReadStats
						var b repCodecTrace
						start := time.Now()
						for _, q := range qs {
							x, y := read(q)
							a.Chunks += x.Chunks
							a.StoredBytes += x.StoredBytes
							a.LogicalBytes += x.LogicalBytes
							b.add(y)
						}
						st := s.WindowCacheStats()
						t.Logf("family=%s arm=%s profile=%d repeat=%d cache_hits=%d stored_fetch=%d logical_fetch=%d chunks=%d plain=%d unit_bytes=%d rebuilt=%d ms=%.3f exact=true", name, label, pi, repeat, st.Hits, a.StoredBytes, a.LogicalBytes, a.Chunks, b.PlainBytes, b.UnitBytes, b.OutBytes, float64(time.Since(start).Microseconds())/1000)
						if repeat == 0 && b.Restarts == 0 {
							t.Fatal("not native codec range")
						}
					}
					s.SetWindowCache(0)
				}
				// Chronological drift: preserve the same warm cache across
				// uniform -> hot -> uniform, including disjoint held-out sets.
				s.SetWindowCache(16 << 20)
				for phase, qs := range [][]zrange5123{held, hotHeld, held} {
					var a repReadStats
					var b repCodecTrace
					start := time.Now()
					for _, q := range qs {
						x, y := read(q)
						a.Chunks += x.Chunks
						a.StoredBytes += x.StoredBytes
						a.LogicalBytes += x.LogicalBytes
						b.add(y)
					}
					t.Logf("family=%s arm=%s drift_phase=%d cache_hits=%d stored_fetch=%d logical_fetch=%d chunks=%d plain=%d ms=%.3f exact=true", name, label, phase, s.WindowCacheStats().Hits, a.StoredBytes, a.LogicalBytes, a.Chunks, b.PlainBytes, float64(time.Since(start).Microseconds())/1000)
				}
				s.SetWindowCache(0)
				// Validate whole object and closure, then ordinary local maintenance.
				// Retired CDC bytes may remain if the real native grace policy refuses;
				// report actual file/closure observations instead of presuming reclaim.
				resp, got, e := cfg.signAndDo(context.Background(), http.MethodGet, "/source-fixture/frame.zst", nil, nil)
				must(e)
				if resp.StatusCode != http.StatusOK || !bytes.Equal(raw, got) {
					t.Fatal("signed whole")
				}
				check, e := s.Verify(true)
				must(e)
				if !check.OK() {
					t.Fatal(check)
				}
				pre, preAlloc := zfiles5123(t, dir)
				_, e = s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxSourcePacks: 64, MaxLivePercent: 100, Compress: true, Wait: time.Second})
				must(e)
				post, postAlloc := zfiles5123(t, dir)
				// A retired digest's native addressability is not the same
				// as its old physical pack extent having been reclaimed.
				oldOnly, absent := 0, 0
				oldSeen := map[[32]byte]bool{}
				for _, p := range man.Chunks {
					sum, e := decodeHexSHA256(p.SHA256)
					must(e)
					if seen[sum] || oldSeen[sum] {
						continue
					}
					oldSeen[sum] = true
					oldOnly++
					_, e = s.casStat(sum)
					if errors.Is(e, fs.ErrNotExist) {
						absent++
					} else {
						must(e)
					}
				}

				check, e = s.Verify(true)
				must(e)
				if !check.OK() {
					t.Fatal(check)
				}
				_, _ = read(held[0])
				t.Logf("family=%s arm=%s selected=%d construction_ms=%.3f construction_logical_delta=%d construction_allocated_delta=%d retained_closure_logical=%d retained_closure_pack_record_bytes=%d distinct_chunks=%d pre_gc=%d post_gc=%d pre_gc_alloc=%d post_gc_alloc=%d old_raw_only=%d old_raw_not_addressable=%d exact_post_maintenance=true", name, label, len(sel), buildMS, after-before, afterAlloc-beforeAlloc, logical, stored, len(seen), pre, post, preAlloc, postAlloc, oldOnly, absent)
			})
		}
	}
}
