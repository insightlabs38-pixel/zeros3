package main

// Exact owner test helper declarations extracted from zeros3_rep_test.go.
import (
	"encoding/binary"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"math/rand"
	"crypto/sha256"
	"sort"
	"strings"
	"sync"
	"testing"
)

type repMerkleBuilder struct {
	hash  func([]byte) []byte
	nodes [][]byte
	ids   map[string][]byte
}

func (mb *repMerkleBuilder) leaf(keys []uint64, val func(uint64) []byte) string {
	p := []byte{0x01, 0x00}
	p = binary.AppendUvarint(p, uint64(len(keys)))
	for _, k := range keys {
		v := val(k)
		p = binary.BigEndian.AppendUint64(p, k)
		p = binary.AppendUvarint(p, uint64(len(v)))
		p = append(p, v...)
	}
	return mb.add(p)
}

func (mb *repMerkleBuilder) add(p []byte) string {
	id := string(mb.hash(p))
	if _, ok := mb.ids[id]; !ok {
		mb.ids[id] = p
	}
	return id
}

func (mb *repMerkleBuilder) build(keys []uint64, shift uint, val func(uint64) []byte) string {
	if len(keys) <= 8 || shift == 0 {
		return mb.leaf(keys, val)
	}
	shift -= 4
	var kids [16][]uint64
	for _, k := range keys {
		kids[(k>>shift)&0xf] = append(kids[(k>>shift)&0xf], k)
	}
	p := []byte{0x02, 0x00}
	var bm uint16
	var body []byte
	for i := range kids {
		if len(kids[i]) == 0 {
			continue
		}
		bm |= 1 << uint(i)
		id := mb.build(kids[i], shift, val)
		body = binary.AppendUvarint(body, uint64(len(id)))
		body = append(body, id...)
	}
	p = binary.BigEndian.AppendUint16(p, bm)
	return mb.add(append(p, body...))
}

func repTestMerkleSnapshot(hashTag byte, keys []uint64, version map[uint64]int) []byte {
	mb := &repMerkleBuilder{ids: map[string][]byte{}, hash: merkleHashes[hashTag].sum}
	val := func(k uint64) []byte {
		return []byte(fmt.Sprintf("value-%d-v%d-%s", k, version[k], strings.Repeat("x", int(k%37))))
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	root := mb.build(keys, 64, val)
	var out bytes.Buffer
	st := repTestMStore{mb}
	if err := merkleSnapshot(st, root, &out); err != nil {
		panic(err)
	}
	return out.Bytes()
}

type repTestMStore struct{ mb *repMerkleBuilder }

func (s repTestMStore) get(id string) ([]byte, []string, error) {
	p, ok := s.mb.ids[id]
	if !ok {
		return nil, nil, errRepMissing
	}
	kids, err := merkleKids(p)
	return p, kids, err
}

func repTestKeys(n int, seed int64) []uint64 {
	r := rand.New(rand.NewSource(seed))
	seen := map[uint64]bool{}
	var ks []uint64
	for len(ks) < n {
		k := r.Uint64()
		if !seen[k] {
			seen[k] = true
			ks = append(ks, k)
		}
	}
	return ks
}

func repReadAll(t testing.TB, s *Store, man manifestV1, rng byteRange) []byte {
	t.Helper()
	return repCollectReader(t, s.openObjectReader(man, rng))
}

func repCollectReader(t testing.TB, rd objectReader) []byte {
	t.Helper()
	defer rd.close()
	var out []byte
	for {
		b, err := rd.next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		out = append(out, b...)
	}
}

func repManifestOf(t testing.TB, s *Store, bucket, key string) (*objectEntry, manifestV1) {
	t.Helper()
	e, man, err := s.HeadObject(bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	return e, man
}

func repMustRoot(t testing.TB, s *Store, uuid string) *repRoot {
	t.Helper()
	r, err := s.loadRepRoot(uuid)
	if err != nil {
		t.Fatalf("root %s: %v", uuid, err)
	}
	return r
}

func repHasRoot(s *Store, uuid string) bool {
	_, err := os.Stat(s.repRootPath(uuid))
	return err == nil
}

type repMem struct {
	mu    sync.Mutex
	objs  map[[32]byte][]byte
	reads int
	seen  map[[32]byte]bool
}

func newRepMem() *repMem { return &repMem{objs: map[[32]byte][]byte{}, seen: map[[32]byte]bool{}} }

func (m *repMem) put(b []byte) [32]byte {
	id := sha256.Sum256(b)
	m.mu.Lock()
	m.objs[id] = append([]byte(nil), b...)
	m.mu.Unlock()
	return id
}

func (m *repMem) Size(id [32]byte) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objs[id]
	if !ok {
		return 0, fmt.Errorf("%w: %x", errRepMissing, id[:6])
	}
	return int64(len(b)), nil
}

func (m *repMem) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objs[id]
	if !ok {
		return 0, fmt.Errorf("%w: %x", errRepMissing, id[:6])
	}
	if off < 0 || off > int64(len(b)) {
		return 0, fmt.Errorf("offset %d", off)
	}
	m.reads++
	m.seen[id] = true
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (m *repMem) putRep(r *repObject) [32]byte {
	raw, err := r.marshal()
	if err != nil {
		panic(err)
	}
	return m.put(raw)
}

func (m *repMem) concatOf(parts ...[]byte) (id [32]byte, data []byte) {
	r := &repObject{Kind: repKindConcat}
	for _, p := range parts {
		sum := m.put(p)
		r.Members = append(r.Members, repMember{Role: repStored, SHA: sum, Size: int64(len(p))})
		data = append(data, p...)
	}
	r.Size = int64(len(data))
	return m.putRep(r), data
}

func (m *repMem) wrap(child [32]byte, data []byte, prefix []byte, zeros int) (id [32]byte, out []byte) {
	out = append(append(append([]byte(nil), prefix...), data...), make([]byte, zeros)...)
	r := &repObject{Kind: repKindConcat, Size: int64(len(out)), Members: []repMember{{
		Role: repDerived, SHA: sha256.Sum256(out), Size: int64(len(out)), Child: child, Frame: repFrame{Prefix: prefix, Zeros: zeros}}}}
	return m.putRep(r), out
}

func (m *repMem) chain(d int, seed string) (id [32]byte, data []byte) {
	id, data = m.concatOf([]byte("leaf-"+seed), bytes.Repeat([]byte{7}, 100))
	for i := 1; i < d; i++ {
		id, data = m.wrap(id, data, []byte{byte(i)}, i%3)
	}
	return id, data
}

func (m *repMem) env(lim repLimits) *repEnv { return &repEnv{Src: m, Limits: lim} }

func (m *repMem) merkleRepWithSection(width int, pairs map[string][32]byte, rootSeed string) [32]byte {
	recs, n, err := repBuildIndex(width, pairs)
	if err != nil {
		panic(err)
	}
	ref := m.put(recs)
	rootNode := m.put([]byte("root-node-" + rootSeed))
	key := make([]byte, width)
	rep := &repObject{Kind: repKindMerkle, Size: 1,
		Members: []repMember{{Role: repStored, SHA: rootNode, Size: int64(len("root-node-" + rootSeed))}},
		Recipe:  append(append([]byte{1}, byte(width)), key...),
		Indexes: []repIndex{{KeyWidth: width, Count: n, Ref: ref, Owns: true}}}
	return m.putRep(rep)
}

func TestRepCatalogAmbiguityAndOrderIndependence(t *testing.T) {
	m := newRepMem()
	key := string(bytes.Repeat([]byte{5}, 8))
	k2 := string(bytes.Repeat([]byte{6}, 8))
	a, b := sha256.Sum256([]byte("A")), sha256.Sum256([]byte("B"))
	m.put([]byte("A"))
	m.put([]byte("B"))
	r1 := m.merkleRepWithSection(8, map[string][32]byte{key: a, k2: a}, "1")
	r2 := m.merkleRepWithSection(8, map[string][32]byte{key: b}, "2")
	dom := repMerkleDomain(1, 8)
	c12, err := rebuildRepCatalog(m, [][32]byte{r1, r2})
	if err != nil {
		t.Fatal(err)
	}
	c21, err := rebuildRepCatalog(m, [][32]byte{r2, r1})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []*repCatalog{c12, c21} {
		if _, _, err := c.resolve(dom, []byte(key)); !errors.Is(err, errRepAmbiguous) {
			t.Fatalf("same native key, different component must be ambiguous: %v", err)
		}
		if got, ok, err := c.resolve(dom, []byte(k2)); err != nil || !ok || got != a {
			t.Fatalf("unambiguous key: %v %v %v", got, ok, err)
		}
	}
	if fmt.Sprint(c12.mappings()) != fmt.Sprint(c21.mappings()) {
		t.Fatal("rebuild depends on root order")
	}
	// incremental == rebuilt; removing the conflicting root clears the ambiguity
	inc := newRepCatalog(m)
	inc.ingest(r1)
	inc.ingest(r2)
	if fmt.Sprint(inc.mappings()) != fmt.Sprint(c12.mappings()) {
		t.Fatal("incremental catalog differs from rebuilt")
	}
	inc.remove(r1)
	if got, ok, err := inc.resolve(dom, []byte(key)); err != nil || !ok || got != b {
		t.Fatalf("after removing r1: %v %v %v", got, ok, err)
	}
	if _, ok, _ := inc.resolve(dom, []byte(k2)); ok {
		t.Fatal("mapping outlived its last owner")
	}
	// a stale or discarded catalog never decides liveness: reachability reads the sections
	reach, err := m.env(repLimits{}).reachableAll([][32]byte{r1, r2})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reach.Role[a]; !ok || reach.Role[a] != repDepOwned {
		t.Fatalf("owned target not live: %v", reach.Role[a])
	}
	// a corrupt section fails the ingest and leaves the catalog unchanged
	for id, v := range m.objs {
		if len(v) == 80 { // r1's two-record section
			m.objs[id] = append([]byte(nil), v...)
			m.objs[id][3] ^= 1
		}
	}
	bad := newRepCatalog(m)
	if err := bad.ingest(r1); err == nil {
		t.Fatal("corrupt section accepted")
	}
	if bad.entries() != 0 || bad.nSections() != 0 {
		t.Fatal("failed ingest changed the catalog")
	}
}

type repLab struct {
	t    testing.TB
	dir  string
	s    *Store
	mode repMode
	want map[string][]byte // key -> expected current bytes
}

func newRepLab(t testing.TB, mode repMode) *repLab {
	t.Helper()
	l := &repLab{t: t, dir: t.TempDir(), mode: mode, want: map[string][]byte{}}
	l.open()
	if err := l.s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.close() })
	return l
}

func (l *repLab) open() {
	l.t.Helper()
	s, err := OpenStore(l.dir)
	if err != nil {
		l.t.Fatal(err)
	}
	s.setRepMode(l.mode)
	l.s = s
}

func (l *repLab) close() {
	if l.s != nil {
		l.s.Close()
		l.s = nil
	}
}

func (l *repLab) put(key string, data []byte) {
	l.t.Helper()
	if _, err := l.s.PutObject("b", key, data, "application/octet-stream", nil); err != nil {
		l.t.Fatal(err)
	}
	l.want[key] = data
}

func (l *repLab) offline(fn func()) {
	l.t.Helper()
	l.close()
	fn()
	l.open()
}

func (l *repLab) manifest(key string) (*objectEntry, manifestV1) {
	return repManifestOf(l.t, l.s, "b", key)
}

func (l *repLab) exact(stage string) VerifyResult {
	l.t.Helper()
	for key, want := range l.want {
		_, man := l.manifest(key)
		var cdc []byte
		rd := l.s.newManifestReader(man, byteRange{0, int64(len(want)) - 1})
		for {
			b, err := rd.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				l.t.Fatalf("%s: %s CDC: %v", stage, key, err)
			}
			cdc = append(cdc, b...)
		}
		if !bytes.Equal(cdc, want) {
			l.t.Fatalf("%s: %s CDC differs", stage, key)
		}
		if int64(len(want)) != man.TotalLength {
			l.t.Fatalf("%s: %s stored %d bytes, expected %d", stage, key, man.TotalLength, len(want))
		}
		if got := repReadAll(l.t, l.s, man, byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
			l.t.Fatalf("%s: %s representation read differs", stage, key)
		}
		if l.s.repMode() == repModePrefer && repHasRoot(l.s, man.ManifestUUID) {
			rd, err := l.s.repOpenReader(man, byteRange{0, man.TotalLength - 1})
			if err != nil || rd == nil {
				l.t.Fatalf("%s: %s direct decoder: %v", stage, key, err)
			}
			if got := repCollectReader(l.t, rd); !bytes.Equal(got, want) {
				l.t.Fatalf("%s: %s direct representation differs", stage, key)
			}
		}
		if len(want) > 12400 {
			end := min(12345+9999, int64(len(want))-1)
			if got := repReadAll(l.t, l.s, man, byteRange{12345, end}); !bytes.Equal(got, want[12345:end+1]) {
				l.t.Fatalf("%s: %s range differs", stage, key)
			}
		}
	}
	res, err := l.s.Verify(true)
	if err != nil {
		l.t.Fatal(err)
	}
	if !res.OK() {
		l.t.Fatalf("%s: verify: %+v", stage, res.Issues)
	}
	return res
}

func (l *repLab) reach() reachabilityResult {
	l.t.Helper()
	rr, err := l.s.computeReachability(false)
	if err != nil {
		l.t.Fatal(err)
	}
	if !rr.OK() {
		l.t.Fatalf("reachability: %+v", rr.Issues)
	}
	return rr
}

func (l *repLab) packIDs() []packInfo { return l.s.packSnap().packs }

func TestRepMerkleRevisionChainSections(t *testing.T) {
	g1CDCSpecific(t, "cdcref")
	for _, tag := range []byte{1, 3} { // sha3-256 (owning sections) and sha256 (graph walk)
		t.Run(fmt.Sprintf("hash-%d", tag), func(t *testing.T) {
			l := newRepLab(t, repModePrefer)
			keys := repTestKeys(4000, 181)
			ver := map[uint64]int{}
			var revs [][]byte
			var sizes []int
			for r := 0; r < 6; r++ {
				for i := 0; i < 20; i++ { // a few updates per revision
					ver[keys[(r*997+i*131)%len(keys)]]++
				}
				snap := repTestMerkleSnapshot(tag, append([]uint64(nil), keys...), ver)
				revs = append(revs, snap)
				before, _ := l.s.computeStats(statsScope{})
				l.put(fmt.Sprintf("rev%d", r), snap)
				after, _ := l.s.computeStats(statsScope{})
				sizes = append(sizes, int(after.RepresentationReachableChunkBytes-before.RepresentationReachableChunkBytes))
			}
			l.exact("chain")
			// the first revision pays for the graph; later ones add only what changed
			if sizes[0] < len(revs[0])/2 {
				t.Fatalf("first revision stored %d of %d bytes", sizes[0], len(revs[0]))
			}
			for r := 1; r < len(sizes); r++ {
				if sizes[r] > sizes[0]/3 {
					t.Fatalf("revision %d added %d bytes against %d for the first", r, sizes[r], sizes[0])
				}
			}
			e0, _ := l.manifest("rev0")
			rep0, _ := (&repEnv{Src: l.s.newRepSource(nil, l.s.repDescLookup), Limits: repProdLimits}).loadRep(repMustRoot(t, l.s, e0.manifestUUID).Rep)
			e5, _ := l.manifest("rev5")
			rep5, _ := (&repEnv{Src: l.s.newRepSource(nil, l.s.repDescLookup), Limits: repProdLimits}).loadRep(repMustRoot(t, l.s, e5.manifestUUID).Rep)
			if tag == 3 && (len(rep0.Indexes) != 0 || len(rep5.Indexes) != 0) {
				t.Fatal("a SHA-256 native hash needs no record sections")
			}
			if tag == 1 && (len(rep5.Indexes) < 2 || len(rep5.Indexes) > merkleMaxSections) {
				t.Fatalf("revision 5 lists %d sections", len(rep5.Indexes))
			}
			for _, x := range rep5.Indexes {
				if !x.Owns {
					t.Fatal("Merkle sections own their targets")
				}
			}
			// delete the oldest revisions: later revisions stay exact (their chain is closed under reuse)
			for _, k := range []string{"rev0", "rev1", "rev2"} {
				if err := l.s.DeleteObject("b", k); err != nil {
					t.Fatal(err)
				}
				delete(l.want, k)
			}
			l.offline(func() {
				zero := 0
				for _, k := range []string{"rev0", "rev1", "rev2"} {
					if _, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero}, true); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := gcCollect(l.dir, true); err != nil {
					t.Fatal(err)
				}
			})
			l.exact("older revisions pruned")
			// dropping the catalog and the descriptor union changes no liveness
			rrA := l.reach()
			l.s.repInvalidate()
			l.s.rep.cat = nil
			l.s.rep.desc = nil
			rrB := l.reach()
			if len(rrA.ReferencedChunks) != len(rrB.ReferencedChunks) {
				t.Fatal("the catalog changed reachability")
			}
			l.s.repEnsure()
			if l.s.rep.cat.records() == 0 && tag == 1 {
				t.Fatal("catalog did not rebuild from the live roots")
			}
		})
	}
}

func TestRepMerkleVirtualSectionReuse(t *testing.T) {
	g1CDCSpecific(t, "cdcref")
	l := newRepLab(t, repModePrefer)
	keys := repTestKeys(20000, 701)
	ver := map[uint64]int{}
	for r := 0; r < 3; r++ {
		for i := 0; i < 40; i++ {
			ver[keys[(r*977+i*53)%len(keys)]]++
		}
		l.put(fmt.Sprintf("rev%d", r), repTestMerkleSnapshot(1, append([]uint64(nil), keys...), ver))
	}
	e0, _ := l.manifest("rev0")
	e2, _ := l.manifest("rev2")
	r0, r2 := repMustRoot(t, l.s, e0.manifestUUID), repMustRoot(t, l.s, e2.manifestUUID)
	big := 0
	for id, d := range r0.Descs {
		big++
		if r2.Descs[id] == nil {
			t.Fatalf("revision 2 reuses section %x but carries no descriptor for it", id[:6])
		}
		_ = d
	}
	if big == 0 {
		t.Fatal("expected a virtual section in the first revision")
	}
	l.exact("three revisions")
	for _, k := range []string{"rev0", "rev1"} {
		if err := l.s.DeleteObject("b", k); err != nil {
			t.Fatal(err)
		}
		delete(l.want, k)
	}
	l.offline(func() {
		zero := 0
		for _, k := range []string{"rev0", "rev1"} {
			if _, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero}, true); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := gcCollect(l.dir, true); err != nil {
			t.Fatal(err)
		}
	})
	l.exact("after removing the revision that created the section")
}
