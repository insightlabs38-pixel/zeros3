package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type route2741 struct {
	keys []byte
	ends []uint32
	ord  []byte
}

func (r *route2741) key(i int) []byte {
	a := uint32(0)
	if i > 0 {
		a = r.ends[i-1]
	}
	return r.keys[a:r.ends[i]]
}
func (r *route2741) find(k string) int {
	i := sort.Search(len(r.ord), func(i int) bool { return nsCmpBS(r.key(i), k) >= 0 })
	if i == len(r.ord) || nsCmpBS(r.key(i), k) != 0 {
		return -1
	}
	return int(r.ord[i])
}
func encodeRoute2741(m map[string]byte) []byte {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b := binary.AppendUvarint(nil, uint64(len(keys)))
	for _, k := range keys {
		b = binary.AppendUvarint(b, uint64(len(k)))
		b = append(b, k...)
		b = append(b, m[k])
	}
	h := sha256.Sum256(b)
	return append(b, h[:]...)
}
func decodeRoute2741(b []byte, maxRun int) (route2741, error) {
	var r route2741
	if len(b) < 33 {
		return r, fmt.Errorf("short route")
	}
	body := b[:len(b)-32]
	h := sha256.Sum256(body)
	if !bytes.Equal(h[:], b[len(b)-32:]) {
		return r, fmt.Errorf("route digest")
	}
	n, k := binary.Uvarint(body)
	if k <= 0 || n > 1000000 {
		return r, fmt.Errorf("route count")
	}
	body = body[k:]
	for i := uint64(0); i < n; i++ {
		l, k := binary.Uvarint(body)
		if k <= 0 || l == 0 || l >= uint64(len(body)-k) {
			return r, fmt.Errorf("route key")
		}
		body = body[k:]
		if len(r.ord) > 0 && bytes.Compare(r.key(len(r.ord)-1), body[:l]) >= 0 {
			return r, fmt.Errorf("route order")
		}
		if int(body[l]) >= maxRun {
			return r, fmt.Errorf("route ordinal")
		}
		r.keys = append(r.keys, body[:l]...)
		r.ends = append(r.ends, uint32(len(r.keys)))
		r.ord = append(r.ord, body[l])
		body = body[l+1:]
	}
	if len(body) != 0 {
		return r, fmt.Errorf("route tail")
	}
	return r, nil
}

// A hash selects a union of possible latest runs, not a key or a value.
// Exact target-table lookup and newest-first order resolve all collisions.
func hash2751(k string, bits uint) uint64 {
	// Stable non-cryptographic routing selector. Only exact native keys settle lookup.
	// Hash collisions union bounded run bits; never a content digest or integrity proof.
	v := uint64(14695981039346656037)
	for i := 0; i < len(k); i++ {
		v ^= uint64(k[i])
		v *= 1099511628211
	}
	v ^= v >> 33
	v *= 0xff51afd7ed558ccd
	v ^= v >> 33
	v *= 0xc4ceb9fe1a85ec53
	v ^= v >> 33
	if bits < 64 {
		v &= (uint64(1) << bits) - 1
	}
	return v
}
func compactRoute2751(latest map[string]byte, bits uint) ([]byte, map[uint64]byte) {
	m := map[uint64]byte{}
	for k, v := range latest {
		if v >= 8 {
			panic("reference requires <=8 runs")
		}
		h := hash2751(k, bits)
		m[h] |= 1 << v
	}
	keys := make([]uint64, 0, len(m))
	for h := range m {
		keys = append(keys, h)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	out := binary.AppendUvarint(nil, uint64(len(keys)))
	for _, h := range keys {
		out = binary.LittleEndian.AppendUint64(out, h)
		out = append(out, m[h])
	}
	sum := sha256.Sum256(out)
	return append(out, sum[:]...), m
}
func decodeCompact2751(raw []byte, nrun int) (map[uint64]byte, error) {
	if len(raw) < 33 || nrun <= 0 || nrun > 8 {
		return nil, fmt.Errorf("route bounds")
	}
	body := raw[:len(raw)-32]
	sum := sha256.Sum256(body)
	if !bytes.Equal(sum[:], raw[len(body):]) {
		return nil, fmt.Errorf("route digest")
	}
	n, x := binary.Uvarint(body)
	if x <= 0 || n > uint64((len(body)-x)/9) || len(body)-x != int(n)*9 {
		return nil, fmt.Errorf("route shape")
	}
	body = body[x:]
	out := make(map[uint64]byte, int(n))
	var prior uint64
	for i := uint64(0); i < n; i++ {
		h := binary.LittleEndian.Uint64(body[:8])
		m := body[8]
		if (i > 0 && h <= prior) || m == 0 || uint16(m) >= (uint16(1)<<nrun) {
			return nil, fmt.Errorf("route order/mask")
		}
		out[h] = m
		prior = h
		body = body[9:]
	}
	return out, nil
}
func TestBacklogCompactHashRoute2764(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	source := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var keys []string
	expected := map[string][]byte{}
	var group []TransactionChange
	flush := func() {
		if len(group) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: group})
			must(e)
			group = nil
		}
	}
	must(filepath.WalkDir(source, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 4096 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 8192 {
			return nil
		}
		k, e := filepath.Rel(source, p)
		if e != nil {
			return e
		}
		keys = append(keys, k)
		expected[k] = v
		group = append(group, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
		if len(group) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	if len(keys) < 4096 {
		t.Fatal("actual source rows")
	}
	for ep := 0; ep < 4; ep++ {
		for j := 0; j < 512; j++ {
			k := keys[j]
			v := append(bytes.Clone(expected[k]), []byte(fmt.Sprintf("\n// retained baseline %d\n", ep))...)
			expected[k] = v
			group = append(group, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
			if len(group) >= 128 {
				flush()
			}
		}
	}
	flush()
	capture := func() (map[string][]byte, *nsTable, int64, int64) {
		must(s.nsConsolidate(true))
		s.mu.Lock()
		g := s.ns.gen
		if g == nil {
			s.mu.Unlock()
			t.Fatal("native generation")
		}
		g.acquire()
		tab := s.ns.hist
		s.mu.Unlock()
		st, e := g.f.Stat()
		must(e)
		rows := map[string][]byte{}
		it := tab.iter("")
		for it.ok {
			rows[string(it.key)] = bytes.Clone(it.payload)
			it.next()
		}
		must(it.err)
		var historyBytes int64
		for _, n := range tab.dir.Len {
			historyBytes += int64(n)
		}
		return rows, tab, st.Size(), historyBytes
	}
	prev, base, full, baseBytes := capture()
	fullHistory := baseBytes
	defer base.g.release()
	var runs []*nsTable
	var memberships []map[string]bool
	latest := map[string]byte{}
	var deltaBytes, dirBytes int64
	allKeys := map[string]bool{}
	for k := range prev {
		allKeys[k] = true
	}
	var last *nsTable
	for ep := 0; ep < 7; ep++ {
		for j := 0; j < 64; j++ {
			i := (j*53 + ep*107) % len(keys)
			k := keys[i]
			v := append(bytes.Clone(expected[k]), []byte(fmt.Sprintf("\n// revision %d\n", ep))...)
			expected[k] = v
			group = append(group, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
		}
		flush()
		for j := 0; j < 8; j++ {
			k := keys[(ep*113+j*17)%len(keys)]
			must(s.DeleteObject("fixture", k))
			delete(expected, k)
		}
		for j := 0; j < 8; j++ {
			k := fmt.Sprintf("new/%02d/%02d", ep, j)
			v := []byte(fmt.Sprintf("source revision %d %d", ep, j))
			_, e := s.PutObject("fixture", k, v, "", nil)
			must(e)
			expected[k] = v
		}
		rows, tab, size, historyBytes := capture()
		full += size
		fullHistory += historyBytes
		if last != nil {
			last.g.release()
		}
		last = tab
		changes := map[string][]byte{}
		for k, v := range rows {
			allKeys[k] = true
			if p, ok := prev[k]; !ok || !bytes.Equal(p, v) {
				changes[k] = append([]byte{1}, v...)
			}
		}
		for k := range prev {
			if _, ok := rows[k]; !ok {
				changes[k] = []byte{0}
			}
		}
		var ordered []string
		for k := range changes {
			ordered = append(ordered, k)
		}
		sort.Strings(ordered)
		path := filepath.Join(t.TempDir(), "run")
		f, e := os.Create(path)
		must(e)
		out := &nsFileOut{bw: bufio.NewWriter(f), h: sha256.New()}
		writer := nsTableWriter{out: out}
		membership := map[string]bool{}
		for _, k := range ordered {
			must(writer.add([]byte(k), changes[k]))
			latest[k] = byte(len(runs))
			membership[k] = true
		}
		must(writer.flush())
		must(out.bw.Flush())
		must(f.Sync())
		must(f.Close())
		deltaBytes += out.n
		f, e = os.Open(path)
		must(e)
		defer f.Close()
		gen := &nsGen{f: f, id: nsGenIDs.Add(1), cache: newNSPageCache()}
		directory, e := json.Marshal(writer.dir)
		must(e)
		dirPath := path + ".directory"
		must(os.WriteFile(dirPath, directory, 0644))
		dirBytes += int64(len(directory))
		rawDir, e := os.ReadFile(dirPath)
		must(e)
		var parsed nsDirectory
		must(json.Unmarshal(rawDir, &parsed))
		run := &nsTable{g: gen, dir: parsed}
		it := run.iter("")
		count := 0
		for it.ok {
			if !bytes.Equal(it.payload, changes[string(it.key)]) {
				t.Fatal("native run row")
			}
			count++
			it.next()
		}
		must(it.err)
		if count != len(changes) {
			t.Fatal("native run coverage")
		}
		runs = append(runs, run)
		memberships = append(memberships, membership)
		prev = rows
		t.Logf("actual generation=%d native full=%d delta rows=%d native delta bytes=%d", ep, size, len(changes), out.n)
	}
	defer last.g.release()
	encoded := encodeRoute2741(latest)
	path := filepath.Join(t.TempDir(), "route")
	must(os.WriteFile(path, encoded, 0644))
	raw, e := os.ReadFile(path)
	must(e)
	route, e := decodeRoute2741(raw, len(runs))
	must(e)
	for k, v := range latest {
		if route.find(k) != int(v) {
			t.Fatal("exact latest route")
		}
	}
	var buildA, buildB runtime.MemStats
	runtime.ReadMemStats(&buildA)
	fastRoute := make(map[string]byte, len(route.ord))
	for i, u := range route.ord {
		fastRoute[string(route.key(i))] = u
	}
	runtime.ReadMemStats(&buildB)
	t.Logf("actual exact route map construction allocation=%d keys=%d", buildB.TotalAlloc-buildA.TotalAlloc, len(fastRoute))
	// Construct from complete, independently verified native changed-row coverage;
	// round-trip the real 64-bit route and a deliberately crowded 8-bit control.
	var hashRoutes [2]map[uint64]byte
	for i, bits := range []uint{64, 8} {
		encoded, expectedMask := compactRoute2751(latest, bits)
		hp := filepath.Join(t.TempDir(), fmt.Sprintf("hash-%d", bits))
		must(os.WriteFile(hp, encoded, 0644))
		rb, e := os.ReadFile(hp)
		must(e)
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		got, e := decodeCompact2751(rb, len(runs))
		must(e)
		runtime.ReadMemStats(&b)
		if len(got) != len(expectedMask) {
			t.Fatal("exact covered hash mask cardinality")
		}
		for h, m := range expectedMask {
			if got[h] != m {
				t.Fatal("exact covered hash mask")
			}
		}
		for k, j := range latest {
			if got[hash2751(k, bits)]&(1<<j) == 0 {
				t.Fatal("lost latest run")
			}
		}
		hashRoutes[i] = got
		collisions := len(latest) - len(got)
		if bits == 8 && collisions == 0 {
			t.Fatal("collision control missing")
		}
		t.Logf("actual compact hash route bits=%d changed=%d hashes=%d collisions=%d persisted=%d fullkeys=%d construction_alloc=%d", bits, len(latest), len(got), collisions, len(rb), len(raw), b.TotalAlloc-a.TotalAlloc)
	}
	for i := 0; i < 1024; i++ {
		allKeys[fmt.Sprintf("missing/%d", i)] = true
	}
	var queries []string
	for k := range allKeys {
		queries = append(queries, k)
	}
	sort.Strings(queries)
	t.Logf("actual full native cumulative all tables and metadata=%d history-table pages only=%d base history pages=%d delta history pages=%d delta directory sidecars=%d route persisted=%d route resident payload=%d keys=%d queries=%d", full, fullHistory, baseBytes, deltaBytes, dirBytes, len(raw), len(route.keys)+4*len(route.ends)+len(route.ord), len(route.ord), len(queries))
	query := func(k string, arm int) ([]byte, bool, error) {
		if arm == 0 {
			return last.get(k)
		}
		if arm >= 5 {
			bits := uint(64)
			if arm == 6 {
				bits = 8
			}
			mask := hashRoutes[arm-5][hash2751(k, bits)]
			for j := len(runs) - 1; j >= 0; j-- {
				if mask&(1<<j) == 0 {
					continue
				}
				v, ok, e := runs[j].get(k)
				if e != nil {
					return nil, false, e
				}
				if !ok {
					continue
				}
				if len(v) < 1 {
					return nil, false, fmt.Errorf("route row shape")
				}
				if v[0] == 0 {
					return nil, false, nil
				}
				return v[1:], true, nil
			}
			return base.get(k)
		}
		if arm == 3 || arm == 4 {
			j := -1
			if arm == 3 {
				j = route.find(k)
			} else if u, ok := fastRoute[k]; ok {
				j = int(u)
			}
			if j < 0 {
				return base.get(k)
			}
			v, ok, e := runs[j].get(k)
			if e != nil || !ok || len(v) < 1 {
				return nil, false, fmt.Errorf("route target: %v", e)
			}
			if v[0] == 0 {
				return nil, false, nil
			}
			return v[1:], true, nil
		}
		for j := len(runs) - 1; j >= 0; j-- {
			if arm == 2 && !memberships[j][k] {
				continue
			}
			v, ok, e := runs[j].get(k)
			if e != nil {
				return nil, false, e
			}
			if !ok {
				continue
			}
			if v[0] == 0 {
				return nil, false, nil
			}
			return v[1:], true, nil
		}
		return base.get(k)
	}
	for rep := 0; rep < 4; rep++ {
		for j := 0; j < 7; j++ {
			arm := (j + rep) % 7
			// Reset independent native caches on each arm; no active namespace mutations.
			tabs := append([]*nsTable{base, last}, runs...)
			for _, tab := range tabs {
				tab.g.cache = newNSPageCache()
				tab.g.reads.Store(0)
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			for repeat := 0; repeat < 2; repeat++ {
				for _, k := range queries {
					got, ok, e := query(k, arm)
					must(e)
					want, wok := prev[k]
					if ok != wok || ok && !bytes.Equal(got, want) {
						t.Fatal("exact native point", arm, k)
					}
				}
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&b)
			reads := int64(0)
			for _, tab := range tabs {
				reads += tab.g.reads.Load()
			}
			t.Logf("actual point arm=%d rep=%d total=%d wall=%s alloc=%d page reads=%d", arm, rep, 2*len(queries), wall, b.TotalAlloc-a.TotalAlloc, reads)
		}
	}
	for k, payload := range prev {
		got, ok, e := query(k, 4)
		must(e)
		if !ok || !bytes.Equal(got, payload) {
			t.Fatal("exact retained history route")
		}
		versions, e := last.g.decodeHistory(got)
		must(e)
		if len(versions) == 0 {
			t.Fatal("empty retained history row")
		}
	}
	for k, want := range expected {
		_, v, e := s.GetObject("fixture", k)
		must(e)
		if !bytes.Equal(v, want) {
			t.Fatal("exact current body", k)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
