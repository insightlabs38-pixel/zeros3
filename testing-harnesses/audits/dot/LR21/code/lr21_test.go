package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// Test-only instrumentation is in a separate ephemeral build, never in a
// published production patch. It covers exactly the stock rollover boundary.
var lr21RolloverEvents atomic.Int64

func lr21Snapshot(t *testing.T, tag byte, values map[uint64][]byte) []byte {
	t.Helper()
	mb := &repMerkleBuilder{ids: map[string][]byte{}, hash: merkleHashes[tag].sum}
	keys := make([]uint64, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	id := mb.build(keys, 64, func(k uint64) []byte { return values[k] })
	out := bytes.Buffer{}
	if err := merkleSnapshot(repTestMStore{mb}, id, &out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func lr21GitValues(t *testing.T, raw []byte) map[uint64][]byte {
	t.Helper()
	out := map[uint64][]byte{}
	for _, rec := range bytes.Split(raw, []byte{0}) {
		if len(rec) == 0 {
			continue
		}
		i := bytes.IndexByte(rec, '\t')
		if i < 0 {
			t.Fatal("a Git tree entry has no pathname")
		}
		h := sha256.Sum256(rec[i+1:])
		k := binary.BigEndian.Uint64(h[:8])
		if _, dup := out[k]; dup {
			t.Fatal("64-bit fixture pathname key collision")
		}
		out[k] = rec
	}
	return out
}

func lr21GitFixture(t *testing.T, tag byte, part string) [][]byte {
	t.Helper()
	dir := filepath.Join(os.Getenv("LR21_FIXTURES"), part)
	rs, e := filepath.Glob(filepath.Join(dir, "*.tree"))
	if e != nil || len(rs) < 12 {
		t.Fatalf("missing authentic %s fixture: %v %d files", part, e, len(rs))
	}
	var out [][]byte
	for _, p := range rs {
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, lr21Snapshot(t, tag, lr21GitValues(t, raw)))
	}
	return out
}

func lr21Synthetic(t *testing.T, tag byte, layout string) [][]byte {
	t.Helper()
	r := rand.New(rand.NewSource(210009))
	v := map[uint64][]byte{}
	add := func(k uint64) {
		val := make([]byte, 19+r.Intn(35))
		if k%11 == 0 {
			val = make([]byte, 411+r.Intn(180))
		}
		if _, e := r.Read(val); e != nil {
			t.Fatal(e)
		}
		v[k] = val
	}
	const n = 1560
	order := make([]uint64, n)
	for i := range order {
		// Stable path-like key order, with groups rotated sequentially.
		h := sha256.Sum256(binary.BigEndian.AppendUint64(nil, uint64(i)))
		order[i] = binary.BigEndian.Uint64(h[:8])
		add(order[i])
	}
	var out [][]byte
	for rev := 0; rev < 29; rev++ {
		for j := range 12 {
			add(order[(rev*139+j*109)%n])
		}
		if layout == "rotate" && (rev == 6 || rev == 13 || rev == 20) {
			first := ((rev - 6) / 7) * 300
			for i := first; i < first+340; i++ {
				k := order[i]
				delete(v, k)
				h := sha256.Sum256(binary.BigEndian.AppendUint64(nil, uint64(4000+i+rev*n)))
				order[i] = binary.BigEndian.Uint64(h[:8])
				add(order[i])
			}
		}
		out = append(out, lr21Snapshot(t, tag, v))
	}
	return out
}

type lr21Root struct {
	key  string
	root *repRoot
	req  map[[32]byte]int64
	comp map[[32]byte]int64
	sec  map[[32]byte]int64
}

func lr21ReadRoot(t *testing.T, l *repLab, key string, raw []byte, srcNodes *merkleScan) lr21Root {
	t.Helper()
	e, _ := l.manifest(key)
	r := repMustRoot(t, l.s, e.manifestUUID)
	src := l.s.newRepSource(r.Descs, nil)
	defer src.close()
	env := &repEnv{Src: src, Limits: repProdLimits}
	c, err := env.open(r.Rep)
	if err != nil || c.Rep.Kind != repKindMerkle {
		t.Fatalf("%s missing native root: %v", key, err)
	}
	n, h, err := env.reconstruct(r.Rep, io.Discard)
	if err != nil || n != int64(len(raw)) || h != sha256.Sum256(raw) {
		t.Fatalf("%s: replay len=%d sum=%x err=%v", key, n, h, err)
	}
	reach, err := env.reachable(r.Rep)
	if err != nil {
		t.Fatal(err)
	}
	row := lr21Root{key: key, root: r, req: map[[32]byte]int64{}, comp: map[[32]byte]int64{}, sec: map[[32]byte]int64{}}
	for _, node := range srcNodes.nodes {
		if _, ok := reach.Role[node.sha]; !ok {
			t.Fatalf("%s missing live node %x", key, node.sha)
		}
		row.req[node.sha] = int64(node.ln)
	}
	for _, id := range reach.Order {
		if seen, ok := row.req[id]; ok {
			row.comp[id] = seen
			continue
		}
		num, e := src.Size(id)
		if e != nil {
			t.Fatalf("%s closure size: %v", key, e)
		}
		row.comp[id] = num
	}
	for _, idx := range c.Rep.Indexes {
		v, ok := row.comp[idx.Ref]
		if !ok {
			t.Fatal("index is absent from closure")
		}
		row.sec[idx.Ref] = v
	}
	return row
}
func lr21Union(t *testing.T, kind string, selected []lr21Root) {
	t.Helper()
	all, want, sects, recipes := map[[32]byte]int64{}, map[[32]byte]int64{}, map[[32]byte]int64{}, map[[32]byte]int64{}
	var rootBytes int64
	for _, r := range selected {
		recipes[r.root.Rep] = r.comp[r.root.Rep]
		for k, v := range r.comp {
			all[k] = v
		}
		for k, v := range r.req {
			want[k] = v
		}
		for k, v := range r.sec {
			sects[k] = v
		}
		raw, e := r.root.marshal()
		if e != nil {
			t.Fatal(e)
		}
		rootBytes += int64(len(raw))
	}
	sum := func(m map[[32]byte]int64) (n int64) {
		for _, v := range m {
			n += v
		}
		return
	}
	var slack int64
	for id, v := range all {
		if _, seen := want[id]; !seen {
			if _, sec := sects[id]; !sec {
				if _, recipe := recipes[id]; !recipe {
					slack += v
				}
			}
		}
	}
	t.Logf("LR21UNION %s roots=%d secs=%d secB=%d live_nodes=%d live_nodeB=%d closure=%d closureB=%d rootMetaB=%d stale_targetB=%d",
		kind, len(selected), len(sects), sum(sects), len(want), sum(want), len(all), sum(all), rootBytes, slack)
}
func lr21Physical(t *testing.T, l *repLab, set string) {
	t.Helper()
	s, e := l.s.computeStats(statsScope{})
	if e != nil {
		t.Fatal(e)
	}
	var allocatedB int64
	err := filepath.Walk(l.dir, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("platform did not report allocated blocks")
		}
		allocatedB += stat.Blocks * 512
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("LR21PHYS %s repChunkB=%d repMetaB=%d repRoots=%d storeFileB=%d chunkFileB=%d uniqueLogicalB=%d allocatedB=%d",
		set, s.RepresentationReachableChunkBytes, s.RepresentationMetadataFileBytes, s.RepresentationRootCount, s.ActualStoreFileBytes, s.ChunkStoreFileBytes, s.UniqueReachableChunkBytes, allocatedB)
}

func TestLR21Native(t *testing.T) {
	part := os.Getenv("LR21_CORPUS")
	layout := os.Getenv("LR21_LAYOUT")
	tag := byte(1)
	if layout == "direct" {
		tag = 3
	}
	var p [][]byte
	if layout == "git" || layout == "direct" {
		p = lr21GitFixture(t, tag, part)
	} else {
		p = lr21Synthetic(t, tag, layout)
	}
	l := newRepLab(t, repModePrefer)
	roll0 := lr21RolloverEvents.Load()
	var buildN int64
	rows := make([]lr21Root, len(p))
	sizes := map[[32]byte]int64{}
	secSeen := map[[32]byte]bool{}
	var wireUnique int64
	for i, raw := range p {
		key := fmt.Sprintf("rev%03d", i)
		m, e := scanMerkle(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		b0 := time.Now()
		r0 := lr21RolloverEvents.Load()
		l.put(key, raw)
		buildN += time.Since(b0).Nanoseconds()
		row := lr21ReadRoot(t, l, key, raw, m)
		for k, v := range row.comp {
			sizes[k] = v
		}
		for k, v := range row.sec {
			if !secSeen[k] {
				secSeen[k] = true
				wireUnique += v
			}
		}
		rows[i] = row
		t.Logf("LR21REV ordinal=%d sections=%d graph=%d closure=%d rollover=%d object=%x",
			i, len(row.sec), len(row.req), len(row.comp), lr21RolloverEvents.Load()-r0, sha256.Sum256(raw))
	}
	t.Logf("LR21META real=%t tag=%d revisions=%d rollovers=%d sumBuildNs=%d writtenUnionSections=%d writtenUnionSectionB=%d uniqueCandidateComponents=%d", layout == "git" || layout == "direct", tag, len(rows), lr21RolloverEvents.Load()-roll0, buildN, len(secSeen), wireUnique, len(sizes))
	if tag == 3 && (lr21RolloverEvents.Load() != roll0 || len(secSeen) != 0) {
		t.Fatal("direct SHA-256 unexpectedly created owning sections")
	}
	lr21Union(t, "all", rows)
	for _, keep := range []int{8, 3, 1} {
		lr21Union(t, fmt.Sprintf("last%d", keep), rows[len(rows)-keep:])
	}
	lr21Union(t, "pinned", []lr21Root{rows[0], rows[len(rows)/2], rows[len(rows)-1]})
	lr21Physical(t, l, "all")
	if os.Getenv("LR21_PRUNE") != "1" {
		return
	}
	alive := len(rows)
	for _, keep := range []int{8, 3, 1} {
		i := len(rows) - alive
		j := len(rows) - keep
		for _, r := range rows[i:j] {
			if e := l.s.DeleteObject("b", r.key); e != nil {
				t.Fatal(e)
			}
			delete(l.want, r.key)
		}
		l.offline(func() {
			zero := 0
			for _, r := range rows[i:j] {
				if _, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: r.key, KeepLast: &zero}, true); e != nil {
					t.Fatal(e)
				}
			}
			g, e := gcCollect(l.dir, true)
			if e != nil || !g.LiveSetOK {
				t.Fatalf("GC: %v %+v", e, g)
			}
			t.Logf("LR21GC last%d payloadReclaimB=%d diskReclaimB=%d repRootsDeleted=%d", keep, g.ReclaimablePayloadBytes, g.ReclaimableDiskBytes, g.RepresentationRootsDeleted)
		})
		for off, r := range rows[j:] {
			m, e := scanMerkle(bytes.NewReader(p[j+off]), int64(len(p[j+off])))
			if e != nil {
				t.Fatal(e)
			}
			got := lr21ReadRoot(t, l, r.key, p[j+off], m)
			if got.root.Rep != r.root.Rep {
				t.Fatal("retained representation changed across prune and reopen")
			}
		}
		l.exact(fmt.Sprintf("after actual pruning to %d revisions", keep))
		lr21Physical(t, l, fmt.Sprintf("last%d", keep))
		alive = keep
	}
}
