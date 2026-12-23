package main

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
	"time"
)

type mf95Ref struct {
	id            [32]byte
	rows, logical int64
	level         byte
}
type mf95Tree struct {
	leaf    int
	pages   map[[32]byte][]byte
	written int64
	nodes   int64
}

const mf95Fanout = 32

func (tr *mf95Tree) intern(level byte, rows, logical int64, b []byte) mf95Ref {
	id := sha256.Sum256(b)
	if old, ok := tr.pages[id]; ok {
		if !bytes.Equal(old, b) {
			panic("page content mismatch")
		}
	} else {
		tr.pages[id] = b
		tr.written += int64(len(b))
		tr.nodes++
	}
	return mf95Ref{id, rows, logical, level}
}
func (tr *mf95Tree) leafNode(rows []byte) mf95Ref {
	n := int64(len(rows) / manifestBinChunk)
	var logical int64
	for i := 0; i < len(rows); i += manifestBinChunk {
		logical += int64(binary.LittleEndian.Uint32(rows[i+32:]))
	}
	b := binary.AppendUvarint([]byte{'Z', 'P', 'L', 1}, uint64(n))
	b = append(b, rows...)
	return tr.intern(0, n, logical, b)
}
func mf95Var(b *[]byte) int64 {
	n, k := binary.Uvarint(*b)
	if k <= 0 {
		panic("invalid page varint")
	}
	*b = (*b)[k:]
	return int64(n)
}
func (tr *mf95Tree) body(r mf95Ref) []byte {
	b := tr.pages[r.id]
	if len(b) < 4 || sha256.Sum256(b) != r.id {
		panic("page identity")
	}
	return b
}
func (tr *mf95Tree) leafRows(r mf95Ref) []byte {
	b := tr.body(r)
	if string(b[:3]) != "ZPL" || b[3] != 1 || r.level != 0 {
		panic("leaf kind")
	}
	b = b[4:]
	n := mf95Var(&b)
	if n != r.rows || int64(len(b)) != n*manifestBinChunk || n > int64(tr.leaf) {
		panic("leaf shape")
	}
	var total int64
	for i := 0; i < len(b); i += manifestBinChunk {
		l := int64(binary.LittleEndian.Uint32(b[i+32:]))
		if l < 1 || l > cdcMaxChunkSize {
			panic("chunk length")
		}
		total += l
	}
	if total != r.logical {
		panic("leaf logical")
	}
	return b
}
func (tr *mf95Tree) branch(level byte, children []mf95Ref) mf95Ref {
	b := binary.AppendUvarint([]byte{'Z', 'P', 'I', level}, uint64(len(children)))
	var rows, logical int64
	for _, r := range children {
		if r.level+1 != level {
			panic("branch level")
		}
		b = append(b, r.id[:]...)
		b = binary.AppendUvarint(b, uint64(r.rows))
		b = binary.AppendUvarint(b, uint64(r.logical))
		rows += r.rows
		logical += r.logical
	}
	return tr.intern(level, rows, logical, b)
}
func (tr *mf95Tree) children(r mf95Ref) []mf95Ref {
	b := tr.body(r)
	if string(b[:3]) != "ZPI" || b[3] != r.level || r.level == 0 {
		panic("branch kind")
	}
	b = b[4:]
	n := mf95Var(&b)
	if n < 1 || n > mf95Fanout {
		panic("branch count")
	}
	out := make([]mf95Ref, n)
	var rows, logical int64
	for i := range out {
		if len(b) < 32 {
			panic("branch digest")
		}
		copy(out[i].id[:], b[:32])
		b = b[32:]
		out[i].rows, out[i].logical, out[i].level = mf95Var(&b), mf95Var(&b), r.level-1
		if out[i].rows <= 0 || out[i].logical <= 0 {
			panic("branch dimensions")
		}
		rows += out[i].rows
		logical += out[i].logical
	}
	if len(b) != 0 || rows != r.rows || logical != r.logical {
		panic("branch coverage")
	}
	return out
}

// Append only the changed rightmost path. An overflow is another node at the
// same height; every preceding immutable node stays byte-identical.
func (tr *mf95Tree) appendAt(r mf95Ref, row []byte) (mf95Ref, *mf95Ref) {
	if r.level == 0 {
		if r.rows == int64(tr.leaf) {
			p := tr.leafNode(row)
			return r, &p
		}
		prev := tr.leafRows(r)
		b := append(bytes.Clone(prev), row...)
		return tr.leafNode(b), nil
	}
	child := tr.children(r)
	last := len(child) - 1
	changed, overflow := tr.appendAt(child[last], row)
	child[last] = changed
	if overflow == nil {
		return tr.branch(r.level, child), nil
	}
	if len(child) < mf95Fanout {
		child = append(child, *overflow)
		return tr.branch(r.level, child), nil
	}
	p := tr.branch(r.level, []mf95Ref{*overflow})
	// Full existing branch's rightmost child is unchanged when overflowing.
	return tr.branch(r.level, child), &p
}
func (tr *mf95Tree) append(r mf95Ref, row []byte) mf95Ref {
	if r.rows == 0 {
		return tr.leafNode(row)
	}
	changed, overflow := tr.appendAt(r, row)
	if overflow == nil {
		return changed
	}
	return tr.branch(changed.level+1, []mf95Ref{changed, *overflow})
}
func (tr *mf95Tree) collect(r mf95Ref, out []byte, reachable map[[32]byte][]byte) []byte {
	if reachable != nil {
		reachable[r.id] = tr.body(r)
	}
	if r.level == 0 {
		return append(out, tr.leafRows(r)...)
	}
	for _, c := range tr.children(r) {
		out = tr.collect(c, out, reachable)
	}
	return out
}

// Descriptor preserves every byte of the native flat manifest before and after
// its row vector. The old logical manifest digest authenticates reconstruction.
func mf95Root(flat, rows []byte, r mf95Ref) []byte {
	prefix := len(flat) - len(rows) - 32
	b := binary.AppendUvarint([]byte{'Z', 'P', 'M', 1}, uint64(prefix))
	b = append(b, flat[:prefix]...)
	b = append(b, r.id[:]...)
	b = append(b, r.level)
	b = binary.AppendUvarint(b, uint64(r.rows))
	b = binary.AppendUvarint(b, uint64(r.logical))
	b = append(b, flat[len(flat)-32:]...)
	digest := sha256.Sum256(flat)
	b = append(b, digest[:]...)
	return b
}
func (tr *mf95Tree) expand(root []byte, reach map[[32]byte][]byte) []byte {
	if len(root) < 4 || string(root[:4]) != "ZPM\x01" {
		panic("root version")
	}
	b := root[4:]
	n := mf95Var(&b)
	if n < 0 || n > int64(len(b))-97 {
		panic("root length")
	}
	out := bytes.Clone(b[:n])
	b = b[n:]
	var r mf95Ref
	copy(r.id[:], b[:32])
	r.level = b[32]
	b = b[33:]
	r.rows, r.logical = mf95Var(&b), mf95Var(&b)
	if len(b) != 64 {
		panic("root tail")
	}
	out = tr.collect(r, out, reach)
	out = append(out, b[:32]...)
	sum := sha256.Sum256(out)
	if !bytes.Equal(sum[:], b[32:]) {
		panic("exact manifest verification")
	}
	return out
}

// A page-guided byte offset lookup authenticates the root and each visited
// page. The legacy full flat digest is checked by expand, not claimed for a
// partial traversal; a future native schema must bind this root in namespace.
func (tr *mf95Tree) route(r mf95Ref, offset int64, warm map[[32]byte]bool) ([]byte, int64, int64, int64) {
	var fetched, warmBytes, base int64
	for {
		page := tr.body(r)
		fetched += int64(len(page))
		if !warm[r.id] {
			warm[r.id] = true
			warmBytes += int64(len(page))
		}
		if r.level == 0 {
			rows := tr.leafRows(r)
			for i := 0; i < len(rows); i += manifestBinChunk {
				n := int64(binary.LittleEndian.Uint32(rows[i+32:]))
				if offset < n {
					return rows[i : i+manifestBinChunk], base, fetched, warmBytes
				}
				offset -= n
				base += n
			}
			panic("leaf route outside")
		}
		found := false
		for _, c := range tr.children(r) {
			if offset < c.logical {
				r = c
				found = true
				break
			}
			offset -= c.logical
			base += c.logical
		}
		if !found {
			panic("branch route outside")
		}
	}
}
func (tr *mf95Tree) routeStudy(t *testing.T, ids [][32]byte, roots, flatSamples map[[32]byte][]byte) {
	t.Helper()
	var cold, flatBytes, warmBytes int64
	var queries int
	for j := 0; j < 5; j++ {
		id := ids[j*(len(ids)-1)/4]
		root := roots[id]
		if sha256.Sum256(root) != id {
			t.Fatal("root identity")
		}
		b := root[4:]
		n := mf95Var(&b)
		b = b[n:]
		var r mf95Ref
		copy(r.id[:], b[:32])
		r.level = b[32]
		b = b[33:]
		r.rows, r.logical = mf95Var(&b), mf95Var(&b)
		var flatID [32]byte
		copy(flatID[:], b[32:])
		flat := flatSamples[flatID]
		if flat == nil {
			t.Fatal("missing flat")
		}
		rows := flat[len(flat)-32-int(r.rows)*manifestBinChunk : len(flat)-32]
		prefix := make([]int64, r.rows+1)
		for i := range r.rows {
			prefix[i+1] = prefix[i] + int64(binary.LittleEndian.Uint32(rows[int(i)*manifestBinChunk+32:]))
		}
		if prefix[len(prefix)-1] != r.logical {
			t.Fatal("flat logical")
		}
		rng := rand.New(rand.NewPCG(0x95, uint64(j)))
		warm := map[[32]byte]bool{}
		warmBytes += int64(len(root))
		offsets := []int64{0, r.logical - 1}
		for i := 1; i < min(8, int(r.rows)); i++ {
			k := i * int(r.rows) / 8
			offsets = append(offsets, prefix[k], prefix[k]-1)
		}
		for range 256 {
			offsets = append(offsets, int64(rng.Uint64N(uint64(r.logical))))
		}
		for _, off := range offsets {
			i := sort.Search(len(prefix)-1, func(i int) bool { return prefix[i+1] > off })
			got, at, c, w := tr.route(r, off, warm)
			if at != prefix[i] || !bytes.Equal(got, rows[i*manifestBinChunk:(i+1)*manifestBinChunk]) {
				t.Fatal("exact row route", j, off)
			}
			cold += c + int64(len(root))
			warmBytes += w
			flatBytes += int64(len(flat))
			queries++
		}
	}
	t.Logf("page_routes=%d cold_metadata_bytes=%d flat_full_metadata_bytes=%d warm_distinct_metadata_bytes=%d", queries, cold, flatBytes, warmBytes)
}

func mf95Log(t *testing.T, root string, files []string, maxRows int) [][]byte {
	t.Helper()
	var data [][]byte
	for _, name := range files {
		f, e := os.Open(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		rd := bufio.NewReader(f)
		for {
			b, e := rd.ReadBytes('\n')
			if len(b) > 0 && len(b) <= cdcMaxChunkSize {
				data = append(data, b)
			}
			if len(data) >= maxRows || e == io.EOF {
				break
			}
			if e != nil {
				f.Close()
				t.Fatal(e)
			}
		}
		f.Close()
		if len(data) >= maxRows {
			break
		}
	}
	return data
}
func mf95Pack(t *testing.T, records map[[32]byte][]byte) (int64, int) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var ids [][32]byte
	for id, b := range records {
		if len(b) > maxPackedChunkBytes {
			t.Fatal("metadata fixture exceeds native record cap")
		}
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	var total int64
	var packs int
	for i := 0; i < len(ids); {
		j := i
		var size int
		for j < len(ids) && (j == i || size+len(records[ids[j]]) <= 8<<20) {
			size += len(records[ids[j]])
			j++
		}
		c := newBlockCompressor(true, 0)
		c.static = true
		b, e := s.newPackBuilder(tierWarm, c, j-i)
		if e != nil {
			t.Fatal(e)
		}
		for _, id := range ids[i:j] {
			b.Add(id, records[id])
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierWarm, path, entries)
		if e != nil {
			t.Fatal(e)
		}
		total += info.size
		packs++
		i = j
	}
	return total, packs
}
func mf95Round(t *testing.T, data [][]byte, leaf, batch int) {
	t.Helper()
	tr := mf95Tree{leaf: leaf, pages: map[[32]byte][]byte{}}
	var r mf95Ref
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256", ContentType: "application/octet-stream"}
	h, etag := sha256.New(), md5.New()
	var flatWrite, rootWrite, committedPageWrite int64
	published := map[[32]byte]bool{}
	var flatSamples, roots = map[[32]byte][]byte{}, map[[32]byte][]byte{}
	var lastRoot, lastFlat []byte
	var rootOrder [][32]byte
	var commit int
	for i := 0; i < len(data); i += batch {
		for _, d := range data[i:min(i+batch, len(data))] {
			h.Write(d)
			etag.Write(d)
			id := sha256.Sum256(d)
			m.Chunks = append(m.Chunks, chunkRef{SHA256: hex.EncodeToString(id[:]), Length: int64(len(d))})
			m.TotalLength += int64(len(d))
			row := binary.LittleEndian.AppendUint32(append([]byte(nil), id[:]...), uint32(len(d)))
			r = tr.append(r, row)
		}
		commit++
		m.ManifestUUID = fmt.Sprintf("01890000-0000-7000-8000-%012x", commit)
		m.VersionID = m.ManifestUUID
		m.CreatedAt = time.Unix(1700000000+int64(commit), 0).UTC()
		m.ObjectSHA256 = hex.EncodeToString(h.Sum(nil))
		m.ETag = hex.EncodeToString(etag.Sum(nil))
		m.VerifiedIngest = true
		flat, e := encodeBinaryManifest(m)
		if e != nil {
			t.Fatal(e)
		}
		rows := flat[len(flat)-32-len(m.Chunks)*manifestBinChunk : len(flat)-32]
		root := mf95Root(flat, rows, r)
		// Native flat bytes (including the native chunk-list digest) reconstructed
		// identically for every commit; retained samples also checked after later writes.
		current := map[[32]byte][]byte{}
		if !bytes.Equal(tr.expand(root, current), flat) {
			t.Fatal("reconstruction", commit)
		}
		for id, b := range current {
			if !published[id] {
				published[id] = true
				committedPageWrite += int64(len(b))
			}
		}
		flatWrite += int64(len(flat))
		rootWrite += int64(len(root))
		if commit%16 == 0 || i+batch >= len(data) {
			flatSamples[sha256.Sum256(flat)] = flat
			id := sha256.Sum256(root)
			roots[id] = root
			rootOrder = append(rootOrder, id)
		}
		lastRoot, lastFlat = root, flat
	}
	reach := map[[32]byte][]byte{}
	for id, root := range roots {
		flat := tr.expand(root, reach)
		if !bytes.Equal(flatSamples[sha256.Sum256(flat)], flat) {
			t.Fatal("retained snapshot changed")
		}
		reach[id] = root
	}
	final := map[[32]byte][]byte{}
	if !bytes.Equal(tr.expand(lastRoot, final), lastFlat) {
		t.Fatal("final")
	}
	final[sha256.Sum256(lastRoot)] = lastRoot
	tr.routeStudy(t, rootOrder, roots, flatSamples)
	var retained, latest int64
	for _, b := range reach {
		retained += int64(len(b))
	}
	for _, b := range final {
		latest += int64(len(b))
	}
	var oldRetained int64
	for _, b := range flatSamples {
		oldRetained += int64(len(b))
	}
	flatPacked, fp := mf95Pack(t, flatSamples)
	pagePacked, pp := mf95Pack(t, reach)
	t.Logf("leaf=%d batch=%d commits=%d rows=%d object_bytes=%d flat_write=%d cow_committed_write=%d committed_page_bytes=%d committed_pages=%d eager_intermediate_page_bytes=%d eager_nodes_created=%d retained_roots=%d retained_flat_raw=%d retained_paged_raw=%d retained_flat_packed=%d retained_paged_packed=%d flat_packs=%d paged_packs=%d final_flat=%d final_paged_closure=%d final_pages=%d", leaf, batch, commit, r.rows, m.TotalLength, flatWrite, committedPageWrite+rootWrite, committedPageWrite, len(published), tr.written, tr.nodes, len(roots), oldRetained, retained, flatPacked, pagePacked, fp, pp, len(lastFlat), latest, len(final))
}
func TestBacklogManifest95(t *testing.T) {
	root := os.Getenv("ZEROS3_MANIFEST95_ROOT")
	for _, family := range []struct {
		name  string
		files []string
		rows  int
	}{
		{"dev", []string{"data/HDFS_2k.log", "data/Apache_2k.log"}, 4000},
		{"held", []string{"hold-data/BGL_2k.log", "hold-data/Hadoop_2k.log", "hold-data/Zookeeper_2k.log"}, 4096},
	} {
		t.Run(family.name, func(t *testing.T) {
			data := mf95Log(t, root, family.files, family.rows)
			if len(data) < 3000 {
				t.Fatal("insufficient actual records")
			}
			for _, batch := range []int{1, 16} {
				for _, leaf := range []int{32, 128, 512} {
					t.Run(fmt.Sprintf("batch%d-leaf%d", batch, leaf), func(t *testing.T) { mf95Round(t, data, leaf, batch) })
				}
			}
		})
	}
}
