package main

// DF145: paged chunk lists (section 5a). The oracle is the flat list: df145Flat decodes the stored root and
// nodes from the documented layout without the engine's walker, and a store created with
// ZEROS3_MANIFEST_PAGES=off keeps the same objects as flat manifests.

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// df145Rows makes n leaf rows; same > 0 repeats each digest that often.
func df145Rows(rng *rand.Rand, n, same int) []byte {
	var out []byte
	var sum [32]byte
	for i := range n {
		if same == 0 || i%same == 0 {
			for j := range 4 {
				binary.LittleEndian.PutUint64(sum[8*j:], rng.Uint64())
			}
		}
		out = binary.LittleEndian.AppendUint32(append(out, sum[:]...), 1+rng.Uint32N(cdcMaxChunkSize))
	}
	return out
}

type df145Mem map[[32]byte][]byte

func (m df145Mem) get(r *listRef) ([]byte, error) {
	if b := m[r.sum]; b != nil {
		return b, nil
	}
	return nil, errors.New("no such node")
}

func (m df145Mem) add(t testing.TB, nodes []segRecord) {
	for _, n := range nodes {
		if sha256.Sum256(n.data) != n.sum {
			t.Fatal("a node's record does not hash to its name")
		}
		m[n.sum] = n.data
	}
}

// df145Walk decodes a tree from the documented node layout: every leaf row and every node digest in order.
func df145Walk(t testing.TB, get func([32]byte) []byte, sum [32]byte, level byte, rows, nodes *[][]byte) (n, total int64) {
	b := get(sum)
	*nodes = append(*nodes, sum[:])
	if string(b[:4]) != "ZCN1" || b[4] != level || !bytes.Equal(b[5:8], []byte{0, 0, 0}) {
		t.Fatalf("node %x: header %x", sum[:4], b[:8])
	}
	if b = b[8:]; level == 0 {
		for ; len(b) > 0; b = b[36:] {
			*rows = append(*rows, b[:36])
			n, total = n+1, total+int64(binary.LittleEndian.Uint32(b[32:]))
		}
		return n, total
	}
	for ; len(b) > 0; b = b[48:] {
		cn, ct := df145Walk(t, get, [32]byte(b), level-1, rows, nodes)
		if cn != int64(binary.LittleEndian.Uint32(b[36:])) || ct != int64(binary.LittleEndian.Uint64(b[40:])) ||
			len(get([32]byte(b))) != int(binary.LittleEndian.Uint32(b[32:])) {
			t.Fatalf("node %x: a child's counts are wrong", sum[:4])
		}
		n, total = n+cn, total+ct
	}
	return n, total
}

// df145Raw is the stored record of manifest id.
func df145Raw(t testing.TB, s *Store, id string, sha [32]byte) []byte {
	t.Helper()
	b, err := s.loadManifestBytes(id, sha)
	if err != nil || sha256.Sum256(b) != sha {
		t.Fatalf("manifest %s: %v", id, err)
	}
	return b
}

// df145Nodes lists the digests and lengths of a stored manifest's list nodes, one per place in its tree
// (none for a flat manifest), and the rows they hold.
func df145Nodes(t testing.TB, s *Store, id string, sha [32]byte) (nodes []graphRef, rows [][]byte) {
	t.Helper()
	raw := df145Raw(t, s, id, sha)
	if string(raw[:4]) != "ZMF5" {
		return nil, nil
	}
	get := func(sum [32]byte) []byte {
		b, err := s.casRead(sum)
		if err != nil {
			t.Fatalf("node %x: %v", sum[:4], err)
		}
		return b
	}
	var sums [][]byte
	df145Walk(t, get, [32]byte(raw[6:]), raw[5], &rows, &sums)
	for _, b := range sums {
		nodes = append(nodes, graphRef{sum: [32]byte(b), n: int64(len(get([32]byte(b))))})
	}
	return nodes, rows
}

func df145Root(t testing.TB, s *Store, bucket, key string) *objectEntry {
	t.Helper()
	e, err := s.lookupObject(bucket, key)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func df145Paged(t testing.TB, s *Store, bucket, key string) bool {
	e := df145Root(t, s, bucket, key)
	return isPagedManifest(df145Raw(t, s, e.manifestUUID, e.manifestSHA256))
}

func df145Append(t testing.TB, s *Store, key string, want *[]byte, body []byte) {
	t.Helper()
	e, err := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(len(*want)), size: int64(len(body))}, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("append %d bytes at %d: %v", len(body), len(*want), err)
	}
	*want = append(*want, body...)
	if e.size != int64(len(*want)) {
		t.Fatalf("size %d, want %d", e.size, len(*want))
	}
}

// df145Exact holds an object to want: whole and ranged reads, digests, and a chunk list that covers the bytes
// and is the one the stored nodes give.
func df145Exact(t testing.TB, s *Store, key string, want []byte, rng *rand.Rand) {
	t.Helper()
	e, got, err := s.GetObject("b", key)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s: %d bytes, want %d: %v", key, len(got), len(want), err)
	}
	sum, md := sha256.Sum256(want), md5.Sum(want)
	_, man, err := s.HeadObject("b", key)
	if err != nil || man.ObjectSHA256 != hex.EncodeToString(sum[:]) || !strings.Contains(e.etag, "-") && e.etag != hex.EncodeToString(md[:]) {
		t.Fatalf("%s: digests %s %s: %v", key, man.ObjectSHA256, e.etag, err)
	}
	var off int64
	for _, c := range man.Chunks {
		if d := sha256.Sum256(want[off : off+c.Length]); hex.EncodeToString(d[:]) != c.SHA256 {
			t.Fatalf("%s: the row at %d names other bytes", key, off)
		}
		off += c.Length
	}
	if off != int64(len(want)) {
		t.Fatalf("%s: the list covers %d bytes", key, off)
	}
	if _, rows := df145Nodes(t, s, e.manifestUUID, e.manifestSHA256); rows != nil {
		for i, r := range rows {
			if hex.EncodeToString(r[:32]) != man.Chunks[i].SHA256 {
				t.Fatalf("%s: row %d differs from the stored tree", key, i)
			}
		}
		if len(rows)%listFold != 0 || len(man.Chunks)-len(rows) > appendMaxPieces+listFold+1 {
			t.Fatalf("%s: %d of %d rows in the tree", key, len(rows), len(man.Chunks))
		}
	}
	sm, err := s.servedManifest(e.manifestUUID, e.manifestSHA256)
	mustOKTB(t, err)
	for range 40 {
		a := rng.Int64N(int64(len(want)))
		n := min(int64(len(want))-a, 1+rng.Int64N([]int64{1, 100, 9000, 200_000, 9 << 20}[rng.IntN(5)]))
		b, err := s.readServedRange(sm, a, a+n)
		if err != nil || !bytes.Equal(b, want[a:a+n]) {
			t.Fatalf("%s: range %d+%d: %v", key, a, n, err)
		}
	}
}

func df145Verify(t testing.TB, s *Store) {
	t.Helper()
	if res, err := s.Verify(true); err != nil || !res.OK() {
		t.Fatalf("verify: %v %+v", err, res.Issues)
	}
}

// TestDF145TreeIsAFunctionOfItsRows: a tree grown in any steps is the tree built at once, holds exactly its
// rows, answers any byte range with exactly the leaves that cover it, and an append copies one path.
func TestDF145TreeIsAFunctionOfItsRows(t *testing.T) {
	rng := rand.New(rand.NewPCG(145, 1))
	for _, c := range []struct{ rows, step, same int }{{4, 4, 0}, {300, 4, 0}, {3000, 40, 0}, {60_000, 9000, 0}, {5000, 700, 5000}, {2000, 100, 3}} {
		all := df145Rows(rng, c.rows, c.same)
		mem := df145Mem{}
		whole, nodes, err := listAppend(nil, all, mem.get)
		mustOK(t, err)
		mem.add(t, nodes)
		grown := df145Mem{}
		var ref *listRef
		for at := 0; at < len(all); {
			n := min(len(all)-at, (1+rng.IntN(c.step))*manifestBinChunk)
			r, nodes, err := listAppend(ref, all[at:at+n], grown.get)
			mustOK(t, err)
			grown.add(t, nodes)
			if limit := 2*(int(r.level)+1) + n/manifestBinChunk/8; len(nodes) > limit {
				t.Fatalf("%+v: %d rows wrote %d nodes at %d levels", c, n/manifestBinChunk, len(nodes), r.level+1)
			}
			ref, at = &r, at+n
		}
		if *ref != whole {
			t.Fatalf("%+v: grown %+v, built %+v", c, *ref, whole)
		}
		var rows, sums [][]byte
		if n, total := df145Walk(t, func(s [32]byte) []byte { return grown[s] }, whole.sum, whole.level, &rows, &sums); n != whole.rows || total != whole.bytes {
			t.Fatalf("%+v: tree of %d rows, %d bytes: %+v", c, n, total, whole)
		}
		if got, err := listRows(&whole, grown.get); err != nil || !bytes.Equal(got, all) || !bytes.Equal(bytes.Join(rows, nil), all) {
			t.Fatalf("%+v: rows differ: %v", c, err)
		}
		if c.rows == 60_000 && whole.level < 2 {
			t.Fatalf("the fixture has %d levels", whole.level+1)
		}
		ends := []int64{0}
		for i := range rows {
			ends = append(ends, ends[i]+int64(binary.LittleEndian.Uint32(rows[i][32:])))
		}
		for range 200 {
			from := rng.Int64N(whole.bytes)
			to := min(whole.bytes, from+1+rng.Int64N(whole.bytes/int64(1+rng.IntN(100))+1))
			reads, next := 0, int64(-1)
			mustOK(t, listWalk(&whole, 0, from, to, func(r *listRef) ([]byte, error) { reads++; return grown.get(r) },
				func(r *listRef, _, rows []byte, at int64, err error) {
					if r.level != 0 {
						return
					}
					if i, ok := slices.BinarySearch(ends, at); !ok || !bytes.Equal(rows, all[i*36:i*36+len(rows)]) || next >= 0 && at != next || next < 0 && at > from {
						t.Fatalf("range %d-%d: leaf at %d", from, to, at)
					}
					next = at + r.bytes
				}))
			if next < to {
				t.Fatalf("range %d-%d stops at %d", from, to, next)
			}
			if to-from == 1 && reads != int(whole.level)+1 {
				t.Fatalf("one byte took %d reads of %d levels", reads, whole.level+1)
			}
		}
	}
	// An edit in the middle leaves the nodes away from it as they were.
	all := df145Rows(rng, 20_000, 0)
	mem := df145Mem{}
	_, nodes, err := listAppend(nil, all, mem.get)
	mustOK(t, err)
	mem.add(t, nodes)
	edited := slices.Concat(all[:9000*36], df145Rows(rng, 3, 0), all[9001*36:])
	_, nodes, err = listAppend(nil, edited, mem.get)
	mustOK(t, err)
	fresh := 0
	for _, n := range nodes {
		if mem[n.sum] == nil {
			fresh++
		}
	}
	if fresh > 8 {
		t.Fatalf("one edit changed %d of %d nodes", fresh, len(nodes))
	}
}

// df145Sample is a paged manifest with its nodes.
func df145Sample(t testing.TB, rng *rand.Rand, rows, tail int, resume bool) (manifestV1, []byte, df145Mem) {
	list, nodes, err := listAppend(nil, df145Rows(rng, rows, 0), nil)
	mustOKTB(t, err)
	mem := df145Mem{}
	mem.add(t, nodes)
	m := buildManifestV1FromRefs(rowChunkRefs(df145Rows(rng, tail, 0)), list.bytes, sha256.Sum256([]byte("x")), strings.Repeat("ab", 16), "text/plain", map[string]string{"k": "v"})
	for _, c := range m.Chunks {
		m.TotalLength += c.Length
	}
	m.pages = &manifestPages{list: list}
	if resume {
		m.resume = &digestResume{open: tail / 2, sha: sha256.Sum256(nil), md5: md5.Sum(nil)}
	}
	data, err := encodePagedManifest(m)
	mustOKTB(t, err)
	return m, data, mem
}

func TestDF145RecordsAreCanonical(t *testing.T) {
	rng := rand.New(rand.NewPCG(145, 2))
	for i, c := range []struct {
		rows, tail int
		resume     bool
	}{{64, 0, false}, {64, 1, true}, {1000, 9, true}, {9000, 3, false}} {
		m, data, mem := df145Sample(t, rng, c.rows, c.tail, c.resume)
		got, tail, err := decodePagedManifest(data, true, true, nil)
		mustOK(t, err)
		if len(tail) != c.tail*36 || got.TotalLength != m.TotalLength || got.pages.list != m.pages.list || !slices.Equal(got.Chunks, m.Chunks) ||
			(got.resume == nil) == c.resume || c.resume && *got.resume != *m.resume || got.ETag != m.ETag {
			t.Fatalf("case %d: %+v", i, got)
		}
		// Without its store the record is refused, never read as a short object.
		var x manifestV1
		if _, err := decodeBinaryManifest(data); !errors.Is(err, errPagedManifest) {
			t.Fatalf("decoded without a store: %v", err)
		}
		if err := unmarshalManifest(data, &x); !errors.Is(err, errPagedManifest) || x.TotalLength != 0 {
			t.Fatalf("unmarshalled without a store: %v", err)
		}
		if _, err := parseBundleManifest(m.ManifestUUID, data, sha256.Sum256(data)); err == nil {
			t.Fatal("a bundle record without the nodes was accepted")
		}
		whole, rows, err := expandManifest(data, true, true, nil, mem.get, nil)
		mustOK(t, err)
		if len(whole.Chunks) != c.rows+c.tail || len(rows) != 36*len(whole.Chunks) || whole.pages != nil || !slices.Equal(whole.Chunks[c.rows:], m.Chunks) {
			t.Fatalf("case %d: expanded to %d rows", i, len(whole.Chunks))
		}
		img, err := packListImage(data, mem.get)
		mustOK(t, err)
		root, nodes, err := openListImage(img)
		if err != nil || !bytes.Equal(root, data) || len(nodes) != len(mem) {
			t.Fatalf("case %d: image: %d nodes, %v", i, len(nodes), err)
		}
		if _, err := parseBundleManifest(m.ManifestUUID, img, sha256.Sum256(data)); err != nil {
			t.Fatal(err)
		}
		// Every changed byte and every other length is refused, or is a different canonical record.
		for range 300 {
			bad := bytes.Clone(img)
			switch rng.IntN(3) {
			case 0:
				bad[rng.IntN(len(bad))] ^= byte(1 << rng.IntN(8))
			case 1:
				bad = bad[:rng.IntN(len(bad))]
			case 2:
				bad = append(bad, byte(rng.Uint32()))
			}
			if _, err := parseBundleManifest(m.ManifestUUID, bad, sha256.Sum256(data)); err == nil {
				t.Fatal("a damaged image was accepted")
			}
		}
	}
	// A reference that lies about its node, and nodes that lie about themselves.
	m, _, mem := df145Sample(t, rng, 2000, 2, false)
	for name, edit := range map[string]func(r *listRef){
		"rows": func(r *listRef) { r.rows += 4 }, "bytes": func(r *listRef) { r.bytes++ }, "length": func(r *listRef) { r.n += listChildRow },
		"level": func(r *listRef) { r.level++ }, "leaf": func(r *listRef) { r.level = 0 },
	} {
		r := m.pages.list
		edit(&r)
		if _, err := listRows(&r, mem.get); err == nil {
			t.Fatalf("a wrong %s was accepted", name)
		}
	}
}

func FuzzDF145Decode(f *testing.F) {
	rng := rand.New(rand.NewPCG(145, 3))
	for _, tail := range []int{0, 3} {
		_, data, mem := df145Sample(f, rng, 70, tail, tail > 0)
		img, err := packListImage(data, mem.get)
		mustOKTB(f, err)
		f.Add(data)
		f.Add(img)
		for _, n := range mem {
			f.Add(n)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if m, _, err := decodePagedManifest(data, true, true, nil); err == nil {
			again, err := encodePagedManifest(m)
			if err != nil || !bytes.Equal(again, data) {
				t.Fatalf("an accepted record encodes differently: %v", err)
			}
		}
		if root, nodes, err := openListImage(data); err == nil && nodes != nil {
			if img, err := packListImage(root, listNodesFrom(nodes)); err != nil || !bytes.Equal(img, data) {
				t.Fatalf("an accepted image packs differently: %v", err)
			}
		}
		for level := range uint8(2) {
			size := (&listRef{level: level}).rowSize()
			if len(data) > listNodeHeader && (len(data)-listNodeHeader)%size == 0 {
				r := listRef{sum: sha256.Sum256(data), n: uint32(len(data)), level: level, rows: int64(len(data)-listNodeHeader) / int64(size)}
				parseListNode(&r, data)
			}
		}
	})
}

// df145Bodies are appended pieces of many sizes: below and above the open chunk, the buffered limit and whole
// digest blocks.
func df145Bodies(rng *rand.Rand, n int) [][]byte {
	sizes := []int{1, 63, 64, 1000, 4096, 40_000, 70_000, 300_000, 1_200_000}
	var out [][]byte
	for i := range n {
		out = append(out, b4Body(1450+i, sizes[rng.IntN(len(sizes))]))
	}
	return out
}

// TestDF145AppendMatchesFlat runs one history of appends, reopens, copies and overwrites in a store that pages
// and in one that does not: every read, digest and chunk list is the same, and the paged one rereads no base.
func TestDF145AppendMatchesFlat(t *testing.T) {
	type run struct {
		dir string
		s   *Store
	}
	var runs [2]run
	for i := range runs {
		t.Setenv("ZEROS3_MANIFEST_PAGES", map[int]string{0: "", 1: "off"}[i])
		runs[i].dir = t.TempDir()
		runs[i].s = OpenStoreT(t, runs[i].dir)
		mustOK(t, runs[i].s.CreateBucket("b"))
	}
	base := b4Body(145, 44<<20)
	want := map[string][]byte{"put": base, "small": bytes.Clone(base[:3<<20]), "mid": bytes.Clone(base[:7<<20])}
	for i := range runs {
		for k, v := range want {
			_, err := runs[i].s.PutObject("b", k, v, "text/x-log", map[string]string{"who": "me"})
			mustOK(t, err)
		}
	}
	if !df145Paged(t, runs[0].s, "b", "put") || df145Paged(t, runs[0].s, "b", "mid") || df145Paged(t, runs[1].s, "b", "put") {
		t.Fatal("a long list is paged when it is written, a short one is not")
	}
	rng := rand.New(rand.NewPCG(145, 4))
	for i, body := range df145Bodies(rng, 90) {
		for k := range want {
			w := want[k]
			for j := range runs {
				w = want[k]
				df145Append(t, runs[j].s, k, &w, body)
			}
			want[k] = w
		}
		if i%30 != 29 {
			continue
		}
		for j := range runs { // the digest and list caches start cold
			if i == 59 {
				runs[j].s.sealSegments()
			}
			mustOK(t, runs[j].s.Close())
			t.Setenv("ZEROS3_MANIFEST_PAGES", map[int]string{0: "", 1: "off"}[j])
			runs[j].s = OpenStoreT(t, runs[j].dir)
		}
		for k := range want {
			a, err := runs[0].s.readVerifiedManifest(df145Root(t, runs[0].s, "b", k).manifestUUID, df145Root(t, runs[0].s, "b", k).manifestSHA256)
			mustOK(t, err)
			b, err := runs[1].s.readVerifiedManifest(df145Root(t, runs[1].s, "b", k).manifestUUID, df145Root(t, runs[1].s, "b", k).manifestSHA256)
			mustOK(t, err)
			if !slices.Equal(a.Chunks, b.Chunks) || a.ETag != b.ETag || a.ObjectSHA256 != b.ObjectSHA256 || a.TotalLength != b.TotalLength || a.ContentType != b.ContentType || !slices.Equal(a.Metadata, b.Metadata) {
				t.Fatalf("%s after %d appends: the paged and the flat manifest differ", k, i+1)
			}
			df145Exact(t, runs[0].s, k, want[k], rng)
		}
	}
	for k := range want {
		if !df145Paged(t, runs[0].s, "b", k) {
			t.Fatalf("%s is not paged after its appends", k)
		}
	}
	// The last reopen was cold: "put", "mid" and "small" continue from their recorded states.
	before := runs[0].s.appendRereads.Load()
	for k := range want {
		w := want[k]
		df145Append(t, runs[0].s, k, &w, []byte("tail\n"))
		want[k] = w
		df145Exact(t, runs[0].s, k, w, rng)
	}
	if n := runs[0].s.appendRereads.Load() - before; n != 0 {
		t.Fatalf("%d first appends reread their object", n)
	}
	df145Verify(t, runs[0].s)
	if b := df145Raw(t, runs[0].s, df145Root(t, runs[0].s, "b", "put").manifestUUID, df145Root(t, runs[0].s, "b", "put").manifestSHA256); len(b) > 3000 {
		t.Fatalf("a root record of %d bytes", len(b))
	}
}

// TestDF145ResumeIsChecked: a recorded digest state that does not finish to the recorded digests is not used,
// whatever its chunk list looks like; the object is read again and stays exact.
func TestDF145ResumeIsChecked(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	base := b4Body(1451, 7<<20)
	rng := rand.New(rand.NewPCG(145, 5))
	for name, edit := range map[string]func(r *digestResume){
		"good": func(*digestResume) {}, "sha": func(r *digestResume) { r.sha[3] ^= 1 }, "md5": func(r *digestResume) { r.md5[3] ^= 1 },
		"open": func(r *digestResume) { r.open = 0 }, "more": func(r *digestResume) { r.open++ }, "none": nil,
	} {
		want := []byte{}
		df145Append(t, s, name, &want, base)
		df145Append(t, s, name, &want, []byte("x"))
		e := df145Root(t, s, "b", name)
		m, rows, err := decodePagedManifest(df145Raw(t, s, e.manifestUUID, e.manifestSHA256), true, true, nil)
		mustOK(t, err)
		if edit == nil {
			m.resume = nil
		} else {
			r := *m.resume
			edit(&r)
			m.resume = &r
		}
		if len(rows) == 0 {
			t.Fatal("the fixture has no row after its tree")
		}
		m.ManifestUUID, m.VersionID = newUUIDv7(), ""
		m.VersionID = m.ManifestUUID
		id, sum, err := s.publishManifest(m)
		mustOK(t, err)
		_, err = s.commitObjectRoot("b", name, id, sum, m)
		mustOK(t, err)
		before := s.appendRereads.Load()
		df145Append(t, s, name, &want, []byte("tail\n"))
		reread := s.appendRereads.Load() - before
		if name == "good" && reread != 0 || (name == "sha" || name == "md5" || name == "none") && reread != 1 {
			t.Fatalf("%s: %d rereads", name, reread)
		}
		df145Append(t, s, name, &want, b4Body(7, 200_000))
		df145Exact(t, s, name, want, rng)
	}
	df145Verify(t, s)
}

// TestDF145ObjectOperations: the operations that read or carry a manifest see the ordinary object.
func TestDF145ObjectOperations(t *testing.T) {
	store := newTestStore(t)
	l := newDF143Lab(t, store)
	rng := rand.New(rand.NewPCG(145, 6))
	base := b4Body(1452, 44<<20)
	want := map[string][]byte{}
	put := func(key string, b []byte) {
		if code, msg, _ := l.do(http.MethodPut, key, b, map[string]string{"x-amz-meta-who": "me"}); code != 200 {
			t.Fatal(code, msg)
		}
		want[key] = b
	}
	put("a", base)
	grown := want["a"]
	for _, b := range df145Bodies(rng, 12) {
		df145Append(t, store, "a", &grown, b)
	}
	want["a"] = grown
	// A copy shares every node and carries the digest states.
	packed := func() (n int64) {
		mustOK(t, filepath.Walk(store.root, func(p string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() {
				n += fi.Size()
			}
			return nil
		}))
		return n
	}
	before := packed()
	if code, msg, _ := l.do(http.MethodPut, "copy", nil, map[string]string{"x-amz-copy-source": "/b/a"}); code != 200 {
		t.Fatal(code, msg)
	}
	want["copy"] = bytes.Clone(grown)
	an, _ := df145Nodes(t, store, df145Root(t, store, "b", "a").manifestUUID, df145Root(t, store, "b", "a").manifestSHA256)
	cn, _ := df145Nodes(t, store, df145Root(t, store, "b", "copy").manifestUUID, df145Root(t, store, "b", "copy").manifestSHA256)
	if !slices.Equal(an, cn) || len(an) < 4 {
		t.Fatalf("the copy has other nodes (%d, %d)", len(an), len(cn))
	}
	if n := packed() - before; authCommitHook == nil && n > 4096 {
		t.Fatalf("the copy wrote %d bytes", n)
	}
	rereads := store.appendRereads.Load()
	c := want["copy"]
	df145Append(t, store, "copy", &c, []byte("more"))
	if want["copy"] = c; store.appendRereads.Load() != rereads {
		t.Fatal("an append to a copy reread it")
	}
	// Multipart: a copied range of a paged source, whose completed list is itself paged.
	up := doCreateMultipartUpload(t, l.ts.Client(), l.ts.URL, l.signer, "b", "mp")
	var parts strings.Builder
	for i, r := range [][2]int{{0, 20<<20 - 1}, {20 << 20, 43<<20 + 5}} {
		resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPut, fmt.Sprintf("/b/mp?partNumber=%d&uploadId=%s", i+1, up), nil,
			map[string]string{"x-amz-copy-source": "/b/a", "x-amz-copy-source-range": fmt.Sprintf("bytes=%d-%d", r[0], r[1])})
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		_, rest, _ := strings.Cut(string(b), "<ETag>")
		etag, _, _ := strings.Cut(rest, "</ETag>")
		if resp.StatusCode != 200 || etag == "" {
			t.Fatal(resp.StatusCode, string(b))
		}
		fmt.Fprintf(&parts, "<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", i+1, etag)
	}
	resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, "/b/mp?uploadId="+up,
		[]byte("<CompleteMultipartUpload>"+parts.String()+"</CompleteMultipartUpload>"), nil)
	resp.Body.Close()
	if resp.StatusCode != 200 || !df145Paged(t, store, "b", "mp") {
		t.Fatalf("complete: %d", resp.StatusCode)
	}
	want["mp"] = bytes.Clone(want["copy"][:43<<20+6])
	m := want["mp"]
	df145Append(t, store, "mp", &m, []byte("after"))
	want["mp"] = m
	// An overwritten version restores, and appends go on from it.
	old := want["a"]
	put("a", []byte("short"))
	vs, err := store.snapshotHistory()
	mustOK(t, err)
	for _, v := range vs {
		if v.key == "a" && v.entry.size == int64(len(old)) {
			_, man, err := store.RestoreObjectVersion("b", "a", v.entry.versionID)
			if err != nil || len(man.Chunks) < pagedMinRows {
				t.Fatalf("restore: %d rows, %v", len(man.Chunks), err)
			}
		}
	}
	old = bytes.Clone(old)
	df145Append(t, store, "a", &old, []byte("restored"))
	want["a"] = old
	for k, w := range want {
		df145Exact(t, store, k, w, rng)
	}
	for _, r := range [][2]int{{0, 0}, {1 << 20, 9 << 20}, {len(old) - 3, len(old) - 1}} {
		if code, got, _ := l.do(http.MethodGet, "a", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", r[0], r[1])}); code != 206 || got != string(old[r[0]:r[1]+1]) {
			t.Fatalf("HTTP range %v: %d", r, code)
		}
	}
	df145Verify(t, store)
}

// TestDF145LongReadsUseWindows reads across list windows.
func TestDF145LongReadsUseWindows(t *testing.T) {
	s := newTestStore(t)
	mustOK(t, s.CreateBucket("b"))
	piece := b4Body(1453, 45<<20)
	want := bytes.Repeat(piece, 13)
	_, err := s.PutObject("b", "k", want, "", nil)
	mustOK(t, err)
	e := df145Root(t, s, "b", "k")
	sm, err := s.servedManifest(e.manifestUUID, e.manifestSHA256)
	mustOK(t, err)
	if sm.list == nil || sm.chunkCount() > listFold {
		t.Fatalf("the served root holds %d rows", sm.chunkCount())
	}
	for _, r := range [][2]int64{{0, int64(len(want))}, {5, listWindow + 5}, {5, listWindow + 6}, {77 << 20, 400 << 20}, {100 << 20, 100<<20 + 9}} {
		h, w := sha256.New(), sha256.Sum256(want[r[0]:r[1]])
		mustOK(t, s.eachServed(sm, r[0], r[1], func(b []byte) { h.Write(b) }))
		if !bytes.Equal(h.Sum(nil), w[:]) {
			t.Fatalf("range %v differs", r)
		}
	}
	if s.pipeStreams.Load() != 0 {
		t.Fatalf("%d streams left counted", s.pipeStreams.Load())
	}
}

// TestDF145GraphFollowsNodes: the live graph counts list nodes with their manifests exactly, whichever way roots
// come and go, and explicit passes agree.
func TestDF145GraphFollowsNodes(t *testing.T) {
	g1CDCSpecific(t, "graph")
	df49Verify(t)
	s := b4OpenMaint(t, t.TempDir())
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(145, 7))
	var a, z []byte
	df145Append(t, s, "a", &a, b4Body(1454, 9<<20))
	df145Append(t, s, "z", &z, make([]byte, 20<<20)) // equal rows, so equal nodes in one tree
	want := map[string][]byte{"a": a, "z": z}
	rr, rep := df49Mark(t, s, true)
	if !rr.OK() || !strings.HasPrefix(rep.GraphMark, "rebuild") {
		t.Fatalf("first mark %q: %+v", rep.GraphMark, rr.Issues)
	}
	df49Check(t, s, "first", rr)
	var snaps []string
	keys := []string{"a", "z"}
	for i := range 40 {
		k := keys[rng.IntN(len(keys))]
		w := bytes.Clone(want[k])
		switch op := rng.IntN(8); {
		case op < 4:
			df145Append(t, s, k, &w, b4Body(i, 1+rng.IntN(500_000)))
			want[k] = w
		case op == 4:
			c := fmt.Sprintf("c%d", i)
			_, _, err := s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: k, DstBucket: "b", DstKey: c, Directive: metadataDirectiveCopy})
			mustOK(t, err)
			want[c], keys = w, append(keys, c)
		case op == 5:
			snaps = append(snaps, df140Snap(t, s, "b"))
		case op == 6 && len(snaps) > 0:
			mustOK(t, s.deleteSnapshot(snaps[0]))
			snaps = snaps[1:]
		default:
			if len(keys) > 2 {
				mustOK(t, s.DeleteObject("b", k))
				keys = slices.DeleteFunc(keys, func(x string) bool { return x == k })
				delete(want, k)
			}
		}
		reuse := i%6 != 5
		during := func() {}
		if i%5 == 2 { // roots of frames after the mark began
			k := keys[0]
			during = func() {
				w := bytes.Clone(want[k])
				df145Append(t, s, k, &w, []byte("during the mark"))
				want[k] = w
			}
		}
		rr, rep := df49MarkDuring(t, s, reuse, during)
		if mode := map[bool]string{true: "delta", false: "audit"}[reuse]; rep.GraphMark != mode || !rr.OK() {
			t.Fatalf("mark %d: %q, want %q: %+v", i, rep.GraphMark, mode, rr.Issues)
		}
		if i%5 != 2 {
			df49Check(t, s, fmt.Sprintf("mark %d", i), rr)
		}
	}
	for k, w := range want {
		df145Exact(t, s, k, w, rng)
	}
}

// TestDF145Maintenance: collection, compaction and repack keep every node a root needs and nothing else.
func TestDF145Maintenance(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(145, 8))
	a := []byte{}
	df145Append(t, s, "a", &a, b4Body(1455, 8<<20))
	for _, b := range df145Bodies(rng, 40) {
		df145Append(t, s, "a", &a, b)
	}
	snap := df140Snap(t, s, "b")
	pinned := bytes.Clone(a)
	gone := []byte{}
	df145Append(t, s, "gone", &gone, b4Body(1456, 44<<20))
	df145Append(t, s, "gone", &gone, []byte("x"))
	nodes, _ := df145Nodes(t, s, df145Root(t, s, "b", "gone").manifestUUID, df145Root(t, s, "b", "gone").manifestSHA256)
	mustOK(t, s.DeleteObject("b", "gone"))
	for _, b := range df145Bodies(rng, 30) {
		df145Append(t, s, "a", &a, b)
	}
	s.sealSegments()
	mustOK(t, s.Close())
	_, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", Key: "gone", KeepLast: pruneKeep(0)}, true)
	mustOK(t, err)
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	_, err = compactStore(dir, defaultCompactOptions())
	mustOK(t, err)
	_, err = repackStore(dir, repackOptions{Tier: "all", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
	mustOK(t, err)
	s = OpenStoreT(t, dir)
	if authCommitHook == nil {
		for _, n := range nodes {
			if s.chunkStored(n.sum) {
				t.Fatalf("node %x of a deleted object is still stored", n.sum[:4])
			}
		}
		if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
			t.Fatalf("verify: %v %+v", err, res)
		}
	}
	df145Exact(t, s, "a", a, rng)
	if got := df143ReadSnapshot(t, s, snap, "a"); !bytes.Equal(got, pinned) {
		t.Fatal("the snapshot changed")
	}
	df145Append(t, s, "a", &a, []byte("after maintenance"))
	df145Exact(t, s, "a", a, rng)
	df145Verify(t, s)
}

// df145Fixture is a closed store with a paged object of several nodes under a pack.
func df145Fixture(t *testing.T) (dir string, want []byte, nodes []graphRef) {
	dir = t.TempDir()
	s := OpenStoreT(t, dir)
	mustOK(t, s.CreateBucket("b"))
	df145Append(t, s, "k", &want, b4Body(1457, 44<<20))
	df145Append(t, s, "k", &want, []byte("tail"))
	df145Append(t, s, "plain", new([]byte), []byte("plain"))
	e := df145Root(t, s, "b", "k")
	nodes, _ = df145Nodes(t, s, e.manifestUUID, e.manifestSHA256)
	if len(nodes) < 5 {
		t.Fatalf("the fixture has %d nodes", len(nodes))
	}
	s.sealSegments()
	mustOK(t, s.Close())
	return dir, want, nodes
}

// TestDF145DamageFailsClosed: a lost node fails the reads that need it and no other, verify reports it, nothing
// is collected, and a peer restores it level by level.
func TestDF145DamageFailsClosed(t *testing.T) {
	g1CDCSpecific(t, "damage")
	dir, want, nodes := df145Fixture(t)
	peer := df120Peer(t, dir, nil)
	for _, which := range []string{"root node", "leaf", "every node", "packs"} {
		t.Run(which, func(t *testing.T) {
			d := filepath.Join(t.TempDir(), "store")
			mustOK(t, exec.Command("cp", "-a", dir, d).Run())
			s, err := OpenStore(d)
			mustOK(t, err)
			switch which {
			case "root node":
				df140Damage(t, s, nodes[0].sum)
			case "leaf":
				df140Damage(t, s, nodes[1].sum)
			case "every node":
				for _, n := range nodes {
					df140Damage(t, s, n.sum)
				}
			}
			mustOK(t, s.Close())
			if which == "packs" {
				for _, p := range df120Packs(t, d) {
					mustOK(t, os.Remove(filepath.Join(d, p)))
				}
			}
			s, err = OpenStore(d)
			mustOK(t, err)
			if res, err := s.Verify(false); err != nil || res.OK() {
				t.Fatalf("verify passed: %v", err)
			}
			if _, _, err := s.GetObject("b", "k"); err == nil {
				t.Fatal("the whole object was read")
			}
			if which != "packs" {
				e := df145Root(t, s, "b", "k")
				sm, err := s.servedManifest(e.manifestUUID, e.manifestSHA256)
				mustOK(t, err)
				n := int64(len(want))
				if b, err := s.readServedRange(sm, n-4, n); err != nil || string(b) != "tail" {
					t.Fatalf("the tail needs no node: %v", err)
				}
				if which == "leaf" {
					if b, err := s.readServedRange(sm, n-9<<20, n); err != nil || !bytes.Equal(b, want[n-9<<20:]) {
						t.Fatalf("a range under the other leaves: %v", err)
					}
				}
			}
			mustOK(t, s.Close())
			before := df140Files(t, d)
			if _, err := gcCollect(d, true); err == nil {
				t.Fatal("gc ran over an unreadable list")
			}
			if !maps.Equal(before, df140Files(t, d)) {
				t.Fatal("a refused gc changed the store")
			}
			s, err = OpenStore(d)
			mustOK(t, err)
			st, err := s.repairFromPeer(repairConfig{Peer: peer})
			if err != nil || !st.PostRepairOK || st.Repaired == 0 {
				t.Fatalf("repair: %v %+v", err, st)
			}
			df145Exact(t, s, "k", want, rand.New(rand.NewPCG(145, 9)))
			mustOK(t, s.Close())
		})
	}
}

// TestDF145Bundles: a bundle restores a paged object on its own, full and as a delta, into stores that hold
// segments and ones that keep loose files; an interrupted import leaves nothing named.
func TestDF145Bundles(t *testing.T) {
	src := t.TempDir()
	s := OpenStoreT(t, src)
	mustOK(t, s.CreateBucket("b"))
	rng := rand.New(rand.NewPCG(145, 10))
	k := []byte{}
	df145Append(t, s, "k", &k, b4Body(1458, 44<<20))
	df145Append(t, s, "k", &k, []byte("one"))
	id1 := df140Snap(t, s, "b")
	k1 := bytes.Clone(k)
	for _, b := range df145Bodies(rng, 10) {
		df145Append(t, s, "k", &k, b)
	}
	id2 := df140Snap(t, s, "b")
	var full, full2, delta bytes.Buffer
	for _, x := range []struct {
		id string
		w  *bytes.Buffer
	}{{id1, &full}, {id2, &full2}} {
		_, err := s.exportBundle(x.id, x.w, true)
		mustOK(t, err)
	}
	_, err := s.exportDelta(id1, id2, &delta, true)
	mustOK(t, err)
	for _, loose := range []bool{false, true} {
		func() {
			if loose {
				old := smallObjectSegments
				smallObjectSegments = false
				defer func() { smallObjectSegments = old }()
			}
			dir := t.TempDir()
			d := OpenStoreT(t, dir)
			// A cut before the snapshot is published: the nodes and chunks are garbage, nothing is named.
			func() {
				defer func() { testHook = nil; recover() }()
				testHook = func(p string) {
					if p == hookBundleBeforeSnapshot {
						panic("cut")
					}
				}
				d.importBundle(bytes.NewReader(full.Bytes()))
			}()
			if ids, err := d.listSnapshots(); err != nil || len(ids) != 0 {
				t.Fatalf("after the cut: %v %v", ids, err)
			}
			res, err := d.importBundle(bytes.NewReader(full.Bytes()))
			mustOK(t, err)
			if res.ManifestsImported+res.ManifestsReused != 1 {
				t.Fatalf("import: %+v", res)
			}
			if got := df143ReadSnapshot(t, d, id1, "k"); !bytes.Equal(got, k1) {
				t.Fatalf("loose=%v: restored bytes differ", loose)
			}
			_, err = d.importDeltaBundle(bytes.NewReader(delta.Bytes()))
			mustOK(t, err)
			if got := df143ReadSnapshot(t, d, id2, "k"); !bytes.Equal(got, k) {
				t.Fatalf("loose=%v: bytes after the delta differ", loose)
			}
			if !slices.Contains(d.formatSnapshot().Features, manifestPagesFeature) {
				t.Fatal("the import did not fence its paged manifests")
			}
			df145Verify(t, d)
			var again bytes.Buffer
			_, err = d.exportBundle(id2, &again, true)
			mustOK(t, err)
			if !bytes.Equal(again.Bytes(), full2.Bytes()) {
				t.Fatal("the imported snapshot exports other bytes")
			}
			mustOK(t, d.Close())
			_, err = gcCollect(dir, true)
			mustOK(t, err)
			d = OpenStoreT(t, dir)
			if got := df143ReadSnapshot(t, d, id1, "k"); !bytes.Equal(got, k1) {
				t.Fatal("gc after the import lost a node")
			}
			df145Verify(t, d)
		}()
	}
}

// TestDF145CrashCuts: cut anywhere around the publication of new nodes and their root, the object is the old or
// the new one, whole.
func TestDF145CrashCuts(t *testing.T) {
	for _, point := range []string{hookBeforeChunkWrite, hookPublicationPrepared, hookAfterManifestPublished, hookAfterJournalSync} {
		for _, size := range []int{1000, 700_000, 3 << 20} {
			t.Run(fmt.Sprintf("%s-%d", point, size), func(t *testing.T) {
				dir := t.TempDir()
				s, err := OpenStore(dir)
				mustOK(t, err)
				mustOK(t, s.CreateBucket("b"))
				old := []byte{}
				df145Append(t, s, "k", &old, b4Body(1459, 9<<20))
				df145Append(t, s, "k", &old, []byte("x"))
				body, hit := b4Body(1460, size), false
				func() {
					defer func() { testHook = nil; recover() }()
					testHook = func(p string) {
						if p == point {
							hit = true
							panic("cut")
						}
					}
					s.appendObject(appendRequest{bucket: "b", key: "k", off: int64(len(old)), size: int64(size)}, bytes.NewReader(body))
				}()
				if !hit {
					t.Skip("not on this path")
				}
				s.Close()
				if _, err := gcCollect(dir, true); err != nil {
					t.Fatal(err)
				}
				s = OpenStoreT(t, dir)
				want := old
				if df145Root(t, s, "b", "k").size != int64(len(old)) {
					want = append(bytes.Clone(old), body...)
				}
				if (len(want) != len(old)) != (point == hookAfterJournalSync) {
					t.Fatalf("size %d after a cut at %s", len(want), point)
				}
				rng := rand.New(rand.NewPCG(145, 11))
				df145Exact(t, s, "k", want, rng)
				df145Append(t, s, "k", &want, b4Body(3, 400_000))
				df145Exact(t, s, "k", want, rng)
				df145Verify(t, s)
			})
		}
	}
}

// TestDF145Fence: nothing changes before the first paged manifest; from then on older engines refuse the store,
// and a store created or run without the feature keeps flat lists.
func TestDF145Fence(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	old := os.Getenv("DF145_OLD_ENGINE") // a binary of the pinned predecessor
	run := func(dir string) (string, error) {
		out, err := exec.Command(old, "verify", "-deep", "-store", dir).CombinedOutput()
		return string(out), err
	}
	has := func(s *Store) bool { return slices.Contains(s.formatSnapshot().Features, manifestPagesFeature) }
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	mustOK(t, s.CreateBucket("b"))
	_, err := s.PutObject("b", "small", b4Body(1, 5<<20), "", nil)
	mustOK(t, err)
	if has(s) || s.formatSnapshot().ManifestPages != "auto" {
		t.Fatalf("a store with short lists: %+v", s.formatSnapshot())
	}
	mustOK(t, s.Close())
	if old != "" {
		if out, err := run(dir); err != nil {
			t.Fatalf("the older engine refused an unfenced store: %s", out)
		}
	}
	s = OpenStoreT(t, dir)
	big := b4Body(2, 44<<20)
	_, err = s.PutObject("b", "big", big, "", nil)
	mustOK(t, err)
	if !has(s) {
		t.Fatal("a paged manifest without its fence")
	}
	mustOK(t, s.Close())
	if old != "" {
		before := treeDigest(t, dir)
		if out, err := run(dir); err == nil || !strings.Contains(out, manifestPagesFeature) {
			t.Fatalf("the older engine did not refuse: %v %s", err, out)
		}
		if before != treeDigest(t, dir) {
			t.Fatal("the older engine changed the store")
		}
	}
	legacy := filepath.Join(t.TempDir(), "legacy")
	mustOK(t, copyLegacyStore(dir, legacy))
	d := OpenStoreT(t, filepath.Join(legacy, "store"))
	if df145Paged(t, d, "b", "big") || has(d) {
		t.Fatal("a legacy copy keeps a paged manifest")
	}
	df145Exact(t, d, "big", big, rand.New(rand.NewPCG(145, 12)))

	// A store without the marker stays flat, unless asked; and turning it off keeps appends to paged objects right.
	t.Setenv("ZEROS3_MANIFEST_PAGES", "off")
	flat := t.TempDir()
	s = OpenStoreT(t, flat)
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "big", big, "", nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	t.Setenv("ZEROS3_MANIFEST_PAGES", "")
	s = OpenStoreT(t, flat)
	w := bytes.Clone(big)
	df145Append(t, s, "big", &w, []byte("x"))
	if df145Paged(t, s, "b", "big") || has(s) {
		t.Fatal("an existing store was fenced without being asked")
	}
	mustOK(t, s.Close())
	if old != "" {
		if out, err := run(flat); err != nil {
			t.Fatalf("the older engine refused a flat store: %s", out)
		}
	}
	t.Setenv("ZEROS3_MANIFEST_PAGES", "on")
	s = OpenStoreT(t, flat)
	df145Append(t, s, "big", &w, []byte("y"))
	if !df145Paged(t, s, "b", "big") || !has(s) {
		t.Fatal("asked, the store does not page")
	}
	mustOK(t, s.Close())
	t.Setenv("ZEROS3_MANIFEST_PAGES", "off")
	s = OpenStoreT(t, flat)
	df145Append(t, s, "big", &w, b4Body(4, 900_000))
	df145Exact(t, s, "big", w, rand.New(rand.NewPCG(145, 13)))
	df145Verify(t, s)
}

// TestDF145AuthorityServed: an object whose chunks a body replaced keeps its list nodes through collection, and
// appends go through that body.
func TestDF145AuthorityServed(t *testing.T) {
	l := newAuthLab(t)
	a := b4Body(1461, 7<<20)
	b := slices.Concat(a[:3<<20], b4Body(1462, 5000), a[3<<20:])
	for k, v := range map[string][]byte{"k0": a, "k1": b} {
		w := []byte{}
		df145Append(t, l.s, k, &w, v)
		df145Append(t, l.s, k, &w, []byte("tail"))
		l.want[k] = w
	}
	paged := func(name string) {
		for k := range l.want {
			if !df145Paged(t, l.s, "b", k) {
				t.Fatalf("%s: %s is not paged", name, k)
			}
		}
	}
	paged("written")
	l.migrate(AuthPolicy{MinSaving: 0.05})
	l.reclaim()
	if retired, _ := g1Retired(t, l); len(retired) == 0 {
		t.Fatal("the fixture retired nothing")
	}
	l.exact("reclaimed")
	l.verifyOK("reclaimed")
	paged("reclaimed")
	for k := range l.want {
		w := l.want[k]
		for i := range 5 {
			df145Append(t, l.s, k, &w, b4Body(i, 30_000*i+1))
		}
		l.want[k] = w
	}
	l.exact("appended")
	paged("appended")
	l.reclaim()
	l.exact("appended and reclaimed")
	l.verifyOK("appended and reclaimed")
}

// TestDF145Concurrent appends, reads and maintains at once.
func TestDF145Concurrent(t *testing.T) {
	store := newTestStore(t)
	mustOK(t, store.CreateBucket("b"))
	const streams = 3
	want := make([][]byte, streams)
	for i := range want {
		df145Append(t, store, fmt.Sprintf("s%d", i), &want[i], b4Body(1470+i, 7<<20))
	}
	ctx, stop := context.WithCancel(t.Context())
	var bg, wg sync.WaitGroup
	passes := 0
	bg.Go(func() {
		for ctx.Err() == nil {
			if _, err := store.maintainPass(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 50, TargetBytes: 1 << 20}); err != nil {
				t.Errorf("maintenance: %v", err)
				return
			}
			passes++
		}
	})
	for i := range streams {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(145, uint64(20+i)))
			key := fmt.Sprintf("s%d", i)
			for n := range 40 {
				body := b4Body(n, 1+rng.IntN(90_000))
				if _, err := store.appendObject(appendRequest{bucket: "b", key: key, off: int64(len(want[i])), size: int64(len(body))}, bytes.NewReader(body)); err != nil {
					t.Errorf("%s append %d: %v", key, n, err)
					return
				}
				want[i] = append(want[i], body...)
				e, err := store.lookupObject("b", key)
				if err != nil {
					t.Error(err)
					return
				}
				sm, err := store.servedManifest(e.manifestUUID, e.manifestSHA256)
				if err != nil {
					t.Error(err)
					return
				}
				from := rng.Int64N(int64(len(want[i])))
				to := min(int64(len(want[i])), from+1+rng.Int64N(400_000))
				if b, err := store.readServedRange(sm, from, to); err != nil || !bytes.Equal(b, want[i][from:to]) {
					t.Errorf("%s: range %d-%d after append %d: %v", key, from, to, n, err)
					return
				}
			}
		})
	}
	wg.Wait()
	stop()
	bg.Wait()
	if t.Failed() {
		return
	}
	if passes == 0 {
		t.Fatal("no maintenance pass ran")
	}
	for i := range streams {
		df145Exact(t, store, fmt.Sprintf("s%d", i), want[i], rand.New(rand.NewPCG(145, 30)))
	}
	df145Verify(t, store)
}

// TestDF145RemoteAndReplication: packs with list nodes stay local when chunks go to a remote repository, a backup restores both, and a
// replica gets the object's bytes and pages its own list.
func TestDF145RemoteAndReplication(t *testing.T) {
	r := newDF22Remote(t)
	dir, want, nodes := df145Fixture(t)
	// A later root in a pack of its own, so no live manifest keeps the pack that holds the nodes.
	s := OpenStoreT(t, dir)
	df145Append(t, s, "k", &want, []byte("a later root"))
	mustOK(t, s.DeleteObject("b", "plain"))
	s.sealSegments()
	mustOK(t, s.Close())
	if _, err := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	df22Init(t, dir, r, "df145")
	s, err := OpenStore(dir)
	mustOK(t, err)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.Packs == 0 {
		t.Fatalf("offload: %+v", rep)
	}
	for _, n := range nodes { // planning a GET waits for no remote read
		if loc, ok := s.packLookup(n.sum); !ok || remoteBodyAt(s.packSnap().packs[loc.pack].path) != nil {
			t.Fatal("a list node was offloaded")
		}
	}
	w := bytes.Clone(want)
	df145Append(t, s, "k", &w, []byte("beside the remote"))
	mustOK(t, s.Close())
	art, dst := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "r")
	df38Backup(t, dir, art)
	if _, err := RemoteBackupVerify(art, true); err != nil {
		t.Fatal(err)
	}
	df38Restore(t, art, dst, remoteRoleReader)
	df38Read(t, dst, map[string][]byte{"k": w})
	df38Read(t, dir, map[string][]byte{"k": w})
	s = OpenStoreT(t, dst)
	for _, n := range nodes[1:3] {
		if size, err := s.casStat(n.sum); err != nil || size != n.n {
			t.Fatalf("a node is missing from the restored store: %v", err)
		}
	}
	mustOK(t, s.Close())

	src, to := OpenStoreT(t, dir), newTestStore(t)
	mustOK(t, to.CreateBucket("b"))
	cfg := replicateConfig{Source: df145Serve(t, src), Dest: df145Serve(t, to)}
	for range 2 { // the second pass finds only the appended tail to send
		stats, err := replicateObject(cfg)
		mustOK(t, err)
		df145Exact(t, to, "k", w, rand.New(rand.NewPCG(145, 40)))
		if !df145Paged(t, to, "b", "k") {
			t.Fatalf("the replica's list is flat: %+v", stats)
		}
		df145Append(t, src, "k", &w, []byte("more"))
	}
	df145Verify(t, to)
}

func df145Serve(t *testing.T, s *Store) syncClientConfig {
	srv, signer := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return syncClientConfig{Endpoint: ts.URL, Bucket: "b", Key: "k", Creds: Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}, Region: signer.region}
}
