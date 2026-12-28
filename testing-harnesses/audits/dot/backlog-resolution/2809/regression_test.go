package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type virtualRange2809 struct {
	name   string
	off, n int64
}
type read2809 struct {
	b  []byte
	at int
}

func (r *read2809) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.b)-r.at {
		return nil, fmt.Errorf("descriptor extent")
	}
	b := r.b[r.at : r.at+n]
	r.at += n
	return b, nil
}
func (r *read2809) u() (uint64, error) {
	v, n := binary.Uvarint(r.b[r.at:])
	if n <= 0 {
		return 0, fmt.Errorf("descriptor integer")
	}
	r.at += n
	return v, nil
}
func unzig2809(x uint64) int64 { return int64(x>>1) ^ -int64(x&1) }
func key2809(i int) string     { return fmt.Sprintf("%d.%d.%d", i/55, i%55/11, i%11) }
func ord2809(k string) (int, error) {
	p := strings.Split(k, ".")
	if len(p) != 3 {
		return 0, fmt.Errorf("chunk key")
	}
	var x [3]int
	for i := range x {
		n, e := strconv.Atoi(p[i])
		if e != nil {
			return 0, e
		}
		x[i] = n
	}
	if x[0] < 0 || x[0] >= 365 || x[1] < 0 || x[1] >= 5 || x[2] < 0 || x[2] >= 11 {
		return 0, fmt.Errorf("grid bound")
	}
	return x[0]*55 + x[1]*11 + x[2], nil
}
func decodeView2809(b []byte, actual map[string][]byte) ([]virtualRange2809, error) {
	r := read2809{b: b}
	m, e := r.take(4)
	if e != nil || string(m) != "ZVR1" {
		return nil, fmt.Errorf("descriptor magic")
	}
	n, e := r.u()
	if e != nil || n > uint64(len(b)) {
		return nil, fmt.Errorf("metadata length")
	}
	if _, e = r.take(int(n)); e != nil {
		return nil, e
	}
	ns, e := r.u()
	if e != nil || ns != 4 {
		return nil, fmt.Errorf("source count")
	}
	names := make([]string, ns)
	for i := range names {
		n, e := r.u()
		if e != nil || n > 256 {
			return nil, fmt.Errorf("source label")
		}
		s, e := r.take(int(n))
		if e != nil {
			return nil, e
		}
		names[i] = string(s)
		data, ok := actual[names[i]]
		if !ok {
			return nil, fmt.Errorf("unbound source")
		}
		h, e := r.take(32)
		if e != nil || [32]byte(h) != sha256.Sum256(data) {
			return nil, fmt.Errorf("source identity")
		}
		n, e = r.u()
		if e != nil || n != uint64(len(data)) {
			return nil, fmt.Errorf("source size")
		}
	}
	n, e = r.u()
	if e != nil || n != 20075 {
		return nil, fmt.Errorf("grid count")
	}
	stride, e := r.u()
	if e != nil || stride != 256 {
		return nil, fmt.Errorf("stride")
	}
	pages, e := r.u()
	if e != nil || pages != 79 {
		return nil, fmt.Errorf("page count")
	}
	type page struct {
		off, n, rows int
		h            [32]byte
	}
	ps := make([]page, pages)
	end := 0
	for i := range ps {
		p, e := r.take(48)
		if e != nil {
			return nil, e
		}
		off := binary.LittleEndian.Uint64(p)
		n := binary.LittleEndian.Uint32(p[8:])
		k := binary.LittleEndian.Uint32(p[12:])
		if off != uint64(end) || uint64(n) > uint64(len(b)-end) || int(k) != min(256, 20075-i*256) {
			return nil, fmt.Errorf("page geometry")
		}
		ps[i] = page{int(off), int(n), int(k), [32]byte(p[16:])}
		end += int(n)
	}
	if len(b)-r.at != end {
		return nil, fmt.Errorf("descriptor length")
	}
	out := make([]virtualRange2809, 0, 20075)
	for _, p := range ps {
		raw := b[r.at+p.off : r.at+p.off+p.n]
		if sha256.Sum256(raw) != p.h {
			return nil, fmt.Errorf("page digest")
		}
		q := read2809{b: raw}
		prev := make([]int64, len(names))
		count := 0
		for q.at < len(raw) {
			sid, e := q.u()
			if e != nil || sid >= uint64(len(names)) {
				return nil, fmt.Errorf("source ordinal")
			}
			run, e := q.u()
			if e != nil || run == 0 || run > uint64(p.rows-count) {
				return nil, fmt.Errorf("run length")
			}
			for j := uint64(0); j < run; j++ {
				d, e := q.u()
				if e != nil {
					return nil, e
				}
				off := prev[sid] + unzig2809(d)
				n, e := q.u()
				size := int64(len(actual[names[sid]]))
				if e != nil || off < 0 || off > size || n == 0 || n > uint64(size-off) {
					return nil, fmt.Errorf("source range")
				}
				prev[sid] = off
				out = append(out, virtualRange2809{names[sid], off, int64(n)})
				count++
			}
		}
		if count != p.rows {
			return nil, fmt.Errorf("page count")
		}
	}
	return out, nil
}

func TestBacklogAlignedVDSReadThrough2809(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	catalog, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(catalog)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("exact catalog pin")
	}
	refs, e := datasetCatalog(catalog)
	must(e)
	if len(refs) != 20077 {
		t.Fatal("catalog count", len(refs))
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	hashes := []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3dd8c4c19c560d9565dd930d4507593e4d91289b31c9732e663", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"}
	// Source labels resolve only to these explicitly created and pinned local versions.
	hashes[1] = "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb"
	data := map[string][]byte{}
	manifests := map[string]manifestV1{}
	bindings := map[string]ComposeSource{}
	for i, h := range hashes {
		name := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source pin", name)
		}
		ent, e := s.PutObject("fixture", name, b, "application/x-hdf5", nil)
		must(e)
		_, man, e := s.HeadObject("fixture", name)
		must(e)
		manifests[name] = man
		bindings[name] = ComposeSource{Bucket: "fixture", Key: name, Version: ent.manifestUUID, ETag: ent.etag}
		data[name] = b
	}
	// Mutate only our own local current object after retaining exact source identity.
	// The catalog binds the old explicit version, not a mutable filename/current head.
	_, e = s.PutObject("fixture", "aligned-1.h5", []byte("new unrelated current source"), "", nil)
	must(e)
	before, e := s.computeStats(statsScope{})
	must(e)
	allocated := func() int64 {
		var n int64
		e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				n += allocatedBytes(p)
			}
			return nil
		})
		must(e)
		return n
	}
	descriptor, e := os.ReadFile("/tmp/zs-resume/studies/2808/fixtures/catalog-256.zvr")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(descriptor)) != "8c9fc4685a87f4ce49edf864fd6cc98563c67bfa80da173131410c6796937499" {
		t.Fatal("exact compact descriptor pin")
	}
	baseDisk := allocated()
	_, e = s.PutObject("fixture", "virtual-catalog", descriptor, "application/octet-stream", nil)
	must(e)
	_, returned, e := s.GetObject("fixture", "virtual-catalog")
	must(e)
	if !bytes.Equal(returned, descriptor) {
		t.Fatal("native descriptor bytes")
	}
	bound, e := decodeView2809(returned, data)
	must(e)
	beforeCatalog := before
	before, e = s.computeStats(statsScope{})
	must(e)
	t.Logf("actual native compact catalog ordinary object bytes=%d unique reachable delta=%d allocated file delta=%d (source objects already stored, test-only binding)", len(descriptor), before.UniqueReachableChunkBytes-beforeCatalog.UniqueReachableChunkBytes, allocated()-baseDisk)
	diskBefore := allocated()
	var ops []FileTreeOp
	var expected [][]byte
	for _, r := range refs {
		op := FileTreeOp{Op: "put", Path: "/" + r.key}
		want := r.data
		if r.url != "" {
			src, ok := bindings[r.url]
			if !ok {
				t.Fatal("unbound catalog label", r.url)
			}
			b := data[r.url]
			if r.off < 0 || r.n < 0 || r.off > int64(len(b)) || r.n > int64(len(b))-r.off {
				t.Fatal("source range")
			}
			want = b[r.off : r.off+r.n]
			n := r.n
			op.Op = "compose"
			op.Ranges = []RootRange{{From: &src, Offset: r.off, Length: &n}}
			op.SHA256 = fmt.Sprintf("%x", sha256.Sum256(want))
		} else {
			op.Data = want
		}
		ops = append(ops, op)
		expected = append(expected, want)
	}
	id := newUUIDv7()
	at := time.Now()
	result, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		for i := range ops {
			if e := fn(i+1, &ops[i]); e != nil {
				return e
			}
		}
		return nil
	})
	must(e)
	elapsed := time.Since(at)
	if result.Root == nil || result.Root.Gen != 1 || result.Operations != len(refs) || result.Status != "committed" {
		t.Fatal("atomic native single generation", result.Status, result.Operations)
	}
	diskAfter := allocated()
	after, e := s.computeStats(statsScope{})
	must(e)
	r, e := s.FileTreeOpenReader(id, 1)
	must(e)
	var total int64
	seq := sha256.New()
	for i, op := range ops {
		f, e := r.Open(op.Path)
		must(e)
		b := make([]byte, len(expected[i]))
		n, e := f.ReadAt(b, 0)
		must(e)
		if n != len(b) || !bytes.Equal(b, expected[i]) {
			t.Fatal("native exact virtual catalog byte", op.Path)
		}
		total += int64(n)
		seq.Write(b)
	}
	must(r.Close())
	// Full descriptor row mapping must match each actual source range reference exactly.
	if len(bound) != 20075 {
		t.Fatal("bound grid count")
	}
	for _, ref := range refs {
		if ref.url == "" {
			continue
		}
		i, e := ord2809(ref.key)
		must(e)
		x := bound[i]
		if x.name != ref.url || x.off != ref.off || x.n != ref.n {
			t.Fatal("native descriptor mapping", ref.key, x)
		}
	}
	random := rand.New(rand.NewPCG(2809, 7))
	q := make([]int, 1024)
	for i := range q {
		q[i] = random.IntN(len(bound))
	}
	all := make([]int, len(bound))
	for i := range all {
		all[i] = i
	}
	for _, panel := range []struct {
		name string
		ids  []int
	}{{"random1024", q}, {"full", all}} {
		want := sha256.New()
		for _, i := range panel.ids {
			x := bound[i]
			want.Write(data[x.name][x.off : x.off+x.n])
		}
		for _, arm := range []string{"tree", "naive", "adjacent", "gap4096"} {
			s.purgeReadCaches()
			var beforeMem, afterMem runtime.MemStats
			runtime.ReadMemStats(&beforeMem)
			at := time.Now()
			got := sha256.New()
			calls := 0
			var logical int64
			if arm == "tree" {
				rr, e := s.FileTreeOpenReader(id, 1)
				must(e)
				for _, i := range panel.ids {
					x := bound[i]
					f, e := rr.Open("/" + key2809(i))
					must(e)
					b := make([]byte, x.n)
					n, e := f.ReadAt(b, 0)
					must(e)
					if n != len(b) {
						t.Fatal("native tree size")
					}
					got.Write(b)
					calls++
					logical += x.n
				}
				must(rr.Close())
			} else if arm == "naive" {
				for _, i := range panel.ids {
					x := bound[i]
					b, e := s.readManifestRange(manifests[x.name], byteRange{start: x.off, end: x.off + x.n - 1})
					must(e)
					if int64(len(b)) != x.n {
						t.Fatal("native range length")
					}
					got.Write(b)
					calls++
					logical += x.n
				}
			} else {
				gap := int64(0)
				if arm == "gap4096" {
					gap = 4096
				}
				for start := 0; start < len(panel.ids); start += 256 {
					ids := panel.ids[start:min(start+256, len(panel.ids))]
					order := make([]int, len(ids))
					for k := range order {
						order[k] = k
					}
					sort.Slice(order, func(i, j int) bool {
						a, b := bound[ids[order[i]]], bound[ids[order[j]]]
						if a.name != b.name {
							return a.name < b.name
						}
						return a.off < b.off
					})
					result := make([][]byte, len(ids))
					for lo := 0; lo < len(order); {
						x := bound[ids[order[lo]]]
						end := x.off + x.n
						hi := lo + 1
						for hi < len(order) {
							y := bound[ids[order[hi]]]
							if y.name != x.name || y.off > end+gap || max(end, y.off+y.n)-x.off > 64<<10 {
								break
							}
							end = max(end, y.off+y.n)
							hi++
						}
						b, e := s.readManifestRange(manifests[x.name], byteRange{start: x.off, end: end - 1})
						must(e)
						if int64(len(b)) != end-x.off {
							t.Fatal("coalesced span length")
						}
						for _, k := range order[lo:hi] {
							y := bound[ids[k]]
							result[k] = b[y.off-x.off : y.off-x.off+y.n]
						}
						calls++
						logical += end - x.off
						lo = hi
					}
					for _, b := range result {
						got.Write(b)
					}
				}
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&afterMem)
			if !bytes.Equal(got.Sum(nil), want.Sum(nil)) {
				t.Fatal("exact read-through output", panel.name, arm)
			}
			t.Logf("actual native read-through panel=%s arm=%s queries=%d native-range-or-file-calls=%d logical-input=%d wall=%s alloc=%d", panel.name, arm, len(panel.ids), calls, logical, elapsed, afterMem.TotalAlloc-beforeMem.TotalAlloc)
		}
	}
	gens, e := s.FileTreeGenerations(id)
	must(e)
	if len(gens) != 1 {
		t.Fatal("native generation count")
	}
	_, current, e := s.GetObject("fixture", "aligned-1.h5")
	must(e)
	if string(current) != "new unrelated current source" {
		t.Fatal("source mutation not preserved")
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("actual native aligned VDS catalog materialized %d exact files in generation%d, %d content bytes, ordered-byte SHA=%x; store-global unique reachable delta=%d, actual file allocated delta=%d, batch elapsed=%s; pinned old source version and untouched new current/deep", len(refs), result.Root.Gen, total, seq.Sum(nil), after.UniqueReachableChunkBytes-before.UniqueReachableChunkBytes, diskAfter-diskBefore, elapsed)
}
