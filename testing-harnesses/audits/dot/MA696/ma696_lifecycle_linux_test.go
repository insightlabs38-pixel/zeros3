package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
)

func TestMA696PackedNativeLifecycle(t *testing.T) {
	in, out := os.Getenv("MA696_MANIFEST"), os.Getenv("MA696_CAPTURE")
	if in == "" || out == "" {
		t.Skip("supply owned fixtures")
	}
	raw, e := os.ReadFile(in)
	mustOK(t, e)
	type row struct {
		key, path string
		seq       int
	}
	var rows []row
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, row{f[0], f[5], v})
	}
	slices.SortStableFunc(rows, func(a, b row) int { return a.seq - b.seq })
	l := newAuthLab(t)
	versions := 0
	last := map[string][]byte{}
	for _, r := range rows {
		b, e := os.ReadFile(r.path)
		mustOK(t, e)
		if bytes.Equal(last[r.key], b) {
			continue
		}
		l.put(r.key, b)
		last[r.key] = b
		versions++
	}
	l.reclaim()
	s := l.s
	root := s.root
	pol := df24Policy(OptimizePolicy{Profile: "archive", MaxDepth: 4})
	i, e := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, e)
	cacheRoot := filepath.Join(root, rgPlanCacheDir)
	write := filepath.Join(out, "before")
	mustOK(t, os.MkdirAll(write, 0700))
	before, e := os.ReadDir(cacheRoot)
	mustOK(t, e)
	var beforeKeys []string
	var captured int
	for _, f := range before {
		n := f.Name()
		if !f.Type().IsRegular() || len(n) != 65 {
			continue
		}
		key, e := hex.DecodeString(n[1:])
		mustOK(t, e)
		var k [32]byte
		copy(k[:], key)
		d, e := os.ReadFile(filepath.Join(cacheRoot, n))
		mustOK(t, e)
		if _, ok := rgPlanCacheOpen(d, n[0], k); !ok {
			t.Fatal("invalid native cache frame")
		}
		captured += len(d)
		if captured > 64<<20 {
			t.Fatal("owned capture exceeds byte bound")
		}
		mustOK(t, os.WriteFile(filepath.Join(write, n), d, 0600))
		beforeKeys = append(beforeKeys, n)
	}
	loose := os.Getenv("MA696_PACK") != "packed"
	var active map[string]bool
	if len(beforeKeys) == 0 {
		t.Fatal("optimizer did not persist cache entries")
	}
	var packed int64
	var moves []int
	var superseded []string
	var trace []string
	var traceLock sync.Mutex
	phase := "pre-scope"
	if !loose {
		read, exists, _, _, close, bytes, _ := newTestPlanPack693(t, cacheRoot, "migrated")
		packed = bytes
		defer close()
		active = make(map[string]bool, len(beforeKeys))
		for _, k := range beforeKeys {
			active[k] = true
		}
		testPlanEntry682 = func(p string) ([]byte, error) {
			key := filepath.Base(p)
			var b []byte
			var er error
			packed := active[key]
			if packed {
				b, er = read(p)
			} else {
				b, er = os.ReadFile(p)
			}
			if er == nil {
				traceLock.Lock()
				trace = append(trace, fmt.Sprintf("%s\t%s\t%t", phase, key, packed))
				traceLock.Unlock()
			}
			return b, er
		}
		testPlanExist692 = func(p string) bool {
			if active[filepath.Base(p)] && exists(p) {
				return true
			}
			_, err := os.Stat(p)
			return err == nil
		}
		testPlanTouch692 = true
		testPlanPut694 = func(p string) {
			k := filepath.Base(p)
			if active[k] {
				target := filepath.Join(out, "superseded")
				mustOK(t, os.MkdirAll(target, 0700))
				b, e := os.ReadFile(p)
				mustOK(t, e)
				mustOK(t, os.WriteFile(filepath.Join(target, k), b, 0600))
				delete(active, k)
				superseded = append(superseded, k)
			}
		}

		testPlanFinish693 = func(complete bool, used map[string]bool) {
			if !complete {
				return
			}
			n := 0
			for k := range active {
				if !used[k] {
					delete(active, k)
					n++
				}
			}
			moves = append(moves, n)
		}
		defer func() {
			testPlanEntry682 = nil
			testPlanExist692 = nil
			testPlanTouch692 = false
			testPlanFinish693 = nil
			testPlanPut694 = nil
		}()
	}
	scoped := pol
	scoped.Bucket = "b"
	preScope, e := s.AuthorityOptimize(t.Context(), scoped)
	mustOK(t, e)
	if len(moves) != 0 {
		t.Fatal("scoped optimizer mutated unrelated packed membership")
	}
	if preScope.Reuse == nil || preScope.Reuse.Skipped != 0 {
		t.Fatal("scope budget control")
	}
	mustOK(t, s.Close())
	l.s = nil
	var none int
	pr, e := pruneHistoryStore(root, historyPruneOptions{Bucket: "b", KeepLast: &none}, true)
	mustOK(t, e)
	if pr.VersionsPruned != versions-len(last) {
		t.Fatalf("pruned %d expected %d", pr.VersionsPruned, versions-len(last))
	}
	s, e = OpenStore(root)
	mustOK(t, e)
	l.s = s
	nc := pol
	nc.noPlanCache = true
	control, e := s.AuthorityOptimize(t.Context(), nc)
	mustOK(t, e)
	phase = "post-prune"
	newPlan, e := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, e)
	a, e := json.Marshal(control.Planned)
	mustOK(t, e)
	b, e := json.Marshal(newPlan.Planned)
	mustOK(t, e)
	if !bytes.Equal(a, b) {
		t.Fatal("post-prune optimization differs with cache")
	}
	for k, w := range last {
		_, v, e := s.GetObject("b", k)
		mustOK(t, e)
		if !bytes.Equal(v, w) {
			t.Fatal("current payload differs")
		}
	}
	verify, e := s.Verify(true)
	mustOK(t, e)
	if !verify.OK() {
		t.Fatalf("post-prune %+v", verify.Issues)
	}
	phase = "warm"
	warm, e := s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, e)
	wr, e := json.Marshal(warm.Planned)
	mustOK(t, e)
	if !bytes.Equal(wr, a) {
		t.Fatal("warm plan differs")
	}
	if warm.Reuse == nil || warm.Reuse.Written != 0 || warm.Reuse.Skipped != 0 || warm.Reuse.OptionMisses != 0 {
		t.Fatalf("nonwarm repeat %+v", warm.Reuse)
	}
	if !loose && (len(moves) != 2 || moves[1] != 0) {
		t.Fatalf("packed liveness failed to converge %v", moves)
	}
	if !loose {
		mustOK(t, os.WriteFile(filepath.Join(out, "trace.tsv"), []byte(strings.Join(trace, "\n")+"\n"), 0600))
	}
	after, e := os.ReadDir(cacheRoot)
	mustOK(t, e)
	have := map[string]bool{}
	for _, f := range after {
		if f.Type().IsRegular() && len(f.Name()) == 65 {
			have[f.Name()] = true
		}
	}
	for k := range active {
		have[k] = true
	}
	final := make([]string, 0, len(have))
	for k := range have {
		final = append(final, k)
	}
	slices.Sort(final)
	mustOK(t, os.WriteFile(filepath.Join(out, "final.txt"), []byte(strings.Join(final, "\n")+"\n"), 0600))
	t.Logf("MA696 mode=%s plan_sha=%x final_keys=%d final_sha=%x packed_bytes=%d removals=%v superseded=%v scoped=%+v after=%+v warm=%+v", os.Getenv("MA696_PACK"), sha256.Sum256(a), len(final), sha256.Sum256([]byte(strings.Join(final, "\n"))), packed, moves, superseded, preScope.Reuse, newPlan.Reuse, warm.Reuse)
	var retained []string
	by := map[byte][2]int{}
	for _, k := range beforeKeys {
		p := by[k[0]]
		p[0]++
		if have[k] {
			p[1]++
			retained = append(retained, k)
		}
		by[k[0]] = p
	}
	mustOK(t, os.WriteFile(filepath.Join(out, "retained.txt"), []byte(strings.Join(retained, "\n")+"\n"), 0600))
	fmt.Printf("MA696 keys=%d versions=%d pruned=%d cold_written=%v final_written=%v prior_entries=%d reused_entries=%d final_entries=%d lifetime=%v exact=true\n", len(last), versions, pr.VersionsPruned, i.Reuse, newPlan.Reuse, len(beforeKeys), len(retained), len(have), by)
}

func newTestPlanPack693(t *testing.T, src string, mode string) (func(string) ([]byte, error), func(string) bool, *[256]atomic.Int64, *[256]atomic.Int64, func(), int64, int64) {
	t.Helper()
	root := t.TempDir()
	ents, e := os.ReadDir(src)
	mustOK(t, e)
	type location struct {
		part int
		off  int64
		n    int
	}
	var fds []*os.File
	var chunk bytes.Buffer
	spans := map[string]location{}
	push := func() {
		if chunk.Len() == 0 {
			return
		}
		path := filepath.Join(root, "temp-"+strconv.Itoa(len(fds)))
		mustOK(t, os.WriteFile(path, chunk.Bytes(), 0600))
		f, e := os.Open(path)
		mustOK(t, e)
		fds = append(fds, f)
		if len(fds) > 16 {
			t.Fatal("owned handle bound exceeded")
		}
		chunk.Reset()
	}
	for _, ent := range ents {
		n := ent.Name()
		if ent.IsDir() || len(n) != 65 {
			continue
		}
		v, e := os.ReadFile(filepath.Join(src, n))
		mustOK(t, e)
		if len(v) > rgPlanCacheEntry {
			t.Fatal("overlong fixture")
		}
		if chunk.Len() > 0 && chunk.Len()+len(v) > 128<<10 {
			push()
		}
		spans[n] = location{len(fds), int64(chunk.Len()), len(v)}
		chunk.Write(v)
	}
	push()
	var index bytes.Buffer
	names := make([]string, 0, len(spans))
	for n := range spans {
		names = append(names, n)
	}
	slices.Sort(names)
	var loose int64
	for _, n := range names {
		raw, e := hex.DecodeString(n[1:])
		mustOK(t, e)
		index.WriteByte(n[0])
		index.Write(raw)
		l := spans[n]
		mustOK(t, binary.Write(&index, binary.LittleEndian, uint32(l.part)))
		mustOK(t, binary.Write(&index, binary.LittleEndian, uint64(l.off)))
		mustOK(t, binary.Write(&index, binary.LittleEndian, uint32(l.n)))
		switch mode {
		case "migrated", "presence", "presence-live":
			mustOK(t, os.Remove(filepath.Join(src, n)))
		case "stub":
			mustOK(t, os.Truncate(filepath.Join(src, n), 0))
		case "base", "duplicate":
		default:
			t.Fatal("unrecognized mode")
		}
	}
	mustOK(t, os.WriteFile(filepath.Join(root, "index"), index.Bytes(), 0600))
	check, e := os.ReadFile(filepath.Join(root, "index"))
	mustOK(t, e)
	indexMap := map[string]location{}
	const stride = 49
	if len(check)%stride != 0 {
		t.Fatal("wrong packed index width")
	}
	for i := 0; i < len(check); i += stride {
		item := check[i : i+stride]
		n := string(item[:1]) + hex.EncodeToString(item[1:33])
		j := int(binary.LittleEndian.Uint32(item[33:]))
		off := int64(binary.LittleEndian.Uint64(item[37:]))
		size := int(binary.LittleEndian.Uint32(item[45:]))
		if j < 0 || j >= len(fds) || size <= 0 || off < 0 {
			t.Fatal("packed span geometry")
		}
		st, e := fds[j].Stat()
		mustOK(t, e)
		if off > st.Size() || int64(size) > st.Size()-off {
			t.Fatal("packed span out of bounds")
		}
		if l := (location{j, off, size}); l != spans[n] {
			t.Fatal("serialized index mismatch")
		}
		indexMap[n] = location{j, off, size}
	}
	collect := func(dir string) int64 {
		paths, e := os.ReadDir(dir)
		mustOK(t, e)
		var blocks int64
		for _, n := range paths {
			info, e := n.Info()
			mustOK(t, e)
			blocks += info.Sys().(*syscall.Stat_t).Blocks * 512
		}
		return blocks
	}
	loose = collect(src)
	packBytes := collect(root)
	var hits [256]atomic.Int64
	f := func(path string) ([]byte, error) {
		name := filepath.Base(path)
		l, ok := indexMap[name]
		if !ok {
			return nil, os.ErrNotExist
		}
		b := make([]byte, l.n)
		n, e := fds[l.part].ReadAt(b, l.off)
		if e != nil {
			return nil, e
		}
		if n != l.n {
			return nil, io.ErrUnexpectedEOF
		}
		hits[name[0]].Add(1)
		return b, nil
	}
	var tested [256]atomic.Int64
	found := func(path string) bool {
		name := filepath.Base(path)
		tested[name[0]].Add(1)
		_, ok := indexMap[name]
		return ok
	}
	return f, found, &hits, &tested, func() {
		for _, f := range fds {
			mustOK(t, f.Close())
		}
	}, packBytes, loose
}
