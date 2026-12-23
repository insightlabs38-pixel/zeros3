package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type ext94Piece struct {
	at, n, src int64
	sum        [32]byte
	zero       bool
}
type ext94Mapped struct {
	path             string
	fileOff, phys, n int64
}
type ext94Model struct {
	pieces          []ext94Piece
	records         map[[32]byte][]byte
	shared, logical int64
}

func ext94Read(t *testing.T, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ext94Chunk(t *testing.T, b []byte, records map[[32]byte][]byte) []ext94Piece {
	t.Helper()
	var out []ext94Piece
	var at int64
	c := newCDCChunker(bytes.NewReader(b))
	defer c.release()
	for {
		d, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		piece := ext94Piece{at: at, n: int64(len(d)), zero: allZero(d)}
		if !piece.zero {
			piece.sum = sha256.Sum256(d)
			if old, ok := records[piece.sum]; ok {
				if !bytes.Equal(old, d) {
					t.Fatal("hash identity")
				}
			} else {
				records[piece.sum] = bytes.Clone(d)
			}
		}
		out = append(out, piece)
		at += piece.n
	}
	if at != int64(len(b)) {
		t.Fatal("CDC length")
	}
	return out
}
func ext94Files(t *testing.T, root string) (map[string][]ext94Piece, map[[32]byte][]byte) {
	t.Helper()
	all := map[[32]byte][]byte{}
	files := map[string][]ext94Piece{}
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		r, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		files[r] = ext94Chunk(t, b, all)
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return files, all
}
func ext94Extents(t *testing.T, path string) []ext94Mapped {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var refs []ext94Mapped
	s := bufio.NewScanner(f)
	for s.Scan() {
		p := strings.Split(s.Text(), "\t")
		if len(p) != 4 {
			t.Fatal("catalog row")
		}
		a, e := strconv.ParseInt(p[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		b, e := strconv.ParseInt(p[2], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		n, e := strconv.ParseInt(p[3], 10, 64)
		if e != nil || n <= 0 {
			t.Fatal("catalog extent", e)
		}
		refs = append(refs, ext94Mapped{path: p[0], fileOff: a, phys: b, n: n})
	}
	if e = s.Err(); e != nil {
		t.Fatal(e)
	}
	slices.SortFunc(refs, func(a, b ext94Mapped) int {
		if a.phys < b.phys {
			return -1
		}
		if a.phys > b.phys {
			return 1
		}
		return 0
	})
	return refs
}

// Slice the existing content-addressed file stream across an authenticated
// physical extent. A single native CDC chunk may span disjoint physical runs.
func ext94Map(pieces []ext94Piece, lo, n, dst int64) []ext94Piece {
	end := lo + n
	var out []ext94Piece
	start, _ := slices.BinarySearchFunc(pieces, lo, func(p ext94Piece, at int64) int {
		if p.at+p.n <= at {
			return -1
		}
		if p.at > at {
			return 1
		}
		return 0
	})
	for _, p := range pieces[start:] {
		if p.at >= end {
			break
		}
		a, b := max(p.at, lo), min(p.at+p.n, end)
		if b <= a {
			continue
		}
		out = append(out, ext94Piece{at: dst + a - lo, n: b - a, src: p.src + a - p.at, sum: p.sum, zero: p.zero})
	}
	return out
}
func ext94ModelFile(t *testing.T, image []byte, files map[string][]ext94Piece, extents []ext94Mapped, joined bool) ext94Model {
	t.Helper()
	m := ext94Model{records: map[[32]byte][]byte{}, logical: int64(len(image))}
	var pos int64
	type gap struct{ phys, n, joined int64 }
	var gaps []gap
	var gapData []byte
	addGap := func(a, b int64) {
		if b <= a {
			return
		}
		d := image[a:b]
		if allZero(d) {
			m.pieces = append(m.pieces, ext94Piece{at: a, n: b - a, zero: true})
			return
		}
		if joined {
			gaps = append(gaps, gap{a, b - a, int64(len(gapData))})
			gapData = append(gapData, d...)
			return
		}
		for _, p := range ext94Chunk(t, d, m.records) {
			p.at += a
			m.pieces = append(m.pieces, p)
		}
	}
	for _, x := range extents {
		if x.phys < pos || x.phys+x.n > int64(len(image)) {
			t.Fatal("overlapping/outside fixture mapping")
		}
		addGap(pos, x.phys)
		p := ext94Map(files[x.path], x.fileOff, x.n, x.phys)
		var length int64
		for _, r := range p {
			length += r.n
			if !r.zero {
				m.shared += r.n
			}
		}
		if length != x.n {
			t.Fatal("incomplete exact file extent", x.path, length, x.n)
		}
		m.pieces = append(m.pieces, p...)
		pos = x.phys + x.n
	}
	addGap(pos, int64(len(image)))
	if joined {
		chunks := ext94Chunk(t, gapData, m.records)
		for _, g := range gaps {
			m.pieces = append(m.pieces, ext94Map(chunks, g.joined, g.n, g.phys)...)
		}
	}
	slices.SortFunc(m.pieces, func(a, b ext94Piece) int {
		if a.at < b.at {
			return -1
		}
		if a.at > b.at {
			return 1
		}
		return 0
	})
	return m
}
func ext94ModelFlat(t *testing.T, image []byte, fixed bool) ext94Model {
	t.Helper()
	m := ext94Model{records: map[[32]byte][]byte{}, logical: int64(len(image))}
	if !fixed {
		m.pieces = ext94Chunk(t, image, m.records)
		return m
	}
	for at := 0; at < len(image); at += 4096 {
		b := image[at:min(at+4096, len(image))]
		p := ext94Piece{at: int64(at), n: int64(len(b)), zero: allZero(b)}
		if !p.zero {
			p.sum = sha256.Sum256(b)
			if _, ok := m.records[p.sum]; !ok {
				m.records[p.sum] = b
			}
		}
		m.pieces = append(m.pieces, p)
	}
	return m
}
func ext94Recipe(t *testing.T, m ext94Model, image []byte, files map[[32]byte][]byte) ([]byte, int64, int) {
	t.Helper()
	// Serialize all physical bytes in order. Zero runs carry lengths, each other
	// reference carries length, digest, and an explicit source offset if needed.
	// Concatenate adjacent zero runs, independent of which policy generated them.
	var merged []ext94Piece
	var pos int64
	var shared int64
	for _, p := range m.pieces {
		if p.at != pos || p.n <= 0 {
			t.Fatal("non-contiguous layout", pos, p)
		}
		if p.zero {
			if !allZero(image[p.at : p.at+p.n]) {
				t.Fatal("false zero")
			}
		} else {
			b, ok := files[p.sum]
			if ok {
				shared += p.n
			} else {
				b, ok = m.records[p.sum]
			}
			if !ok || p.src < 0 || p.src+p.n > int64(len(b)) || !bytes.Equal(b[p.src:p.src+p.n], image[p.at:p.at+p.n]) {
				t.Fatal("native chunk slice mismatch", p)
			}
		}
		if len(merged) > 0 && p.zero && merged[len(merged)-1].zero {
			merged[len(merged)-1].n += p.n
		} else {
			merged = append(merged, p)
		}
		pos += p.n
	}
	if pos != int64(len(image)) {
		t.Fatal("image size")
	}
	recipe := binary.AppendUvarint([]byte{1}, uint64(len(merged)))
	for _, p := range merged {
		tag := byte(1)
		if p.zero {
			tag = 0
		} else if p.src > 0 {
			tag = 2
		}
		recipe = append(recipe, tag)
		recipe = binary.AppendUvarint(recipe, uint64(p.n))
		if !p.zero {
			recipe = append(recipe, p.sum[:]...)
			if tag == 2 {
				recipe = binary.AppendUvarint(recipe, uint64(p.src))
			}
		}
	}
	return recipe, shared, len(merged)
}
func ext94Pack(t *testing.T, records map[[32]byte][]byte, known map[[32]byte][]byte) (*Store, int64, int, int64) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	var ids [][32]byte
	var logical int64
	for id, b := range records {
		if _, ok := known[id]; !ok {
			ids = append(ids, id)
			logical += int64(len(b))
		}
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	var stored int64
	for i := 0; i < len(ids); {
		j := i
		var size int
		for j < len(ids) && (j == i || size+len(records[ids[j]]) <= 8<<20) {
			size += len(records[ids[j]])
			j++
		}
		comp := newBlockCompressor(true, 0)
		comp.static = true
		b, e := s.newPackBuilder(tierWarm, comp, j-i)
		if e != nil {
			t.Fatal(e)
		}
		for _, id := range ids[i:j] {
			b.Add(id, records[id])
		}
		p, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierWarm, p, entries)
		if e != nil {
			t.Fatal(e)
		}
		stored += info.size
		i = j
	}
	return s, stored, len(ids), logical
}
func ext94VerifyRecipe(t *testing.T, recipe []byte, want []byte, files map[[32]byte][]byte, fileStore, imgStore *Store) {
	t.Helper()
	if recipe[0] != 1 {
		t.Fatal("version")
	}
	recipe = recipe[1:]
	get := func() int64 {
		n, k := binary.Uvarint(recipe)
		if k <= 0 {
			t.Fatal("varint")
		}
		recipe = recipe[k:]
		return int64(n)
	}
	n := get()
	h := sha256.New()
	var fileH, imgH packHandles
	defer fileH.close()
	defer imgH.close()
	var pos int64
	zero := make([]byte, 64<<10)
	for range n {
		if len(recipe) == 0 {
			t.Fatal("missing row")
		}
		tag := recipe[0]
		recipe = recipe[1:]
		ln := get()
		if ln <= 0 || ln > int64(len(want))-pos {
			t.Fatal("invalid run")
		}
		if tag == 0 {
			if !allZero(want[pos : pos+ln]) {
				t.Fatal("zero restore differs")
			}
			for z := ln; z > 0; {
				k := min(z, int64(len(zero)))
				h.Write(zero[:k])
				z -= k
			}
		} else {
			if len(recipe) < 32 {
				t.Fatal("digest")
			}
			var id [32]byte
			copy(id[:], recipe[:32])
			recipe = recipe[32:]
			var off int64
			if tag == 2 {
				off = get()
			} else if tag != 1 {
				t.Fatal("tag")
			}
			var b []byte
			var e error
			if _, ok := files[id]; ok {
				b, e = fileStore.casReadH(id, nil, &fileH)
			} else {
				b, e = imgStore.casReadH(id, nil, &imgH)
			}
			if e != nil || off < 0 || off+ln > int64(len(b)) || sha256.Sum256(b) != id || !bytes.Equal(b[off:off+ln], want[pos:pos+ln]) {
				t.Fatal("verified physical restore", e)
			}
			h.Write(b[off : off+ln])
		}
		pos += ln
	}
	expected := sha256.Sum256(want)
	if len(recipe) != 0 || pos != int64(len(want)) || !bytes.Equal(h.Sum(nil), expected[:]) {
		t.Fatal("image hash or recipe tail")
	}
}

// Verified I/O path for small image reads. Logical fetched bytes count the
// whole decoded native chunk, not an assumed physical sector read.
func ext94Ranges(t *testing.T, m ext94Model, image []byte, files map[[32]byte][]byte, fileStore, imgStore *Store) {
	t.Helper()
	var fileH, imgH packHandles
	defer fileH.close()
	defer imgH.close()
	rng := rand.New(rand.NewPCG(0x94, uint64(len(image))))
	var fetched []int64
	var total int64
	at := time.Now()
	for range 192 {
		lo := int64(rng.Uint64N(uint64(len(image) - 4096)))
		hi := lo + 4096
		start, _ := slices.BinarySearchFunc(m.pieces, lo, func(p ext94Piece, x int64) int {
			if p.at+p.n <= x {
				return -1
			}
			if p.at > x {
				return 1
			}
			return 0
		})
		out := make([]byte, 0, 4096)
		charge := int64(0)
		// One per-request decoded component memo avoids repeatedly charging split
		// slices of the same verified chunk within the request.
		visited := map[[32]byte][]byte{}
		for _, p := range m.pieces[start:] {
			if p.at >= hi {
				break
			}
			a, b := max(p.at, lo), min(p.at+p.n, hi)
			if b <= a {
				continue
			}
			if p.zero {
				out = append(out, make([]byte, b-a)...)
				continue
			}
			data, ok := visited[p.sum]
			if !ok {
				var e error
				if _, ok := files[p.sum]; ok {
					data, e = fileStore.casReadH(p.sum, nil, &fileH)
				} else {
					data, e = imgStore.casReadH(p.sum, nil, &imgH)
				}
				if e != nil || sha256.Sum256(data) != p.sum {
					t.Fatal("verified range source", e)
				}
				visited[p.sum] = data
				charge += int64(len(data))
			}
			from := p.src + a - p.at
			to := from + b - a
			if from < 0 || to > int64(len(data)) {
				t.Fatal("range source bounds")
			}
			out = append(out, data[from:to]...)
		}
		if !bytes.Equal(out, image[lo:hi]) {
			t.Fatal("exact 4KiB range", lo)
		}
		fetched = append(fetched, charge)
		total += charge
	}
	slices.Sort(fetched)
	t.Logf("ranges=192 requested=%d logical_fetched=%d mean_amp=%.2f p95_amp=%.2f elapsed=%s", 192*4096, total, float64(total)/float64(192*4096), float64(fetched[(len(fetched)-1)*95/100])/4096, time.Since(at))
}

func TestBacklogExt94(t *testing.T) {
	root := os.Getenv("ZEROS3_EXT94_ROOT")
	for _, label := range []string{"A", "B"} {
		t.Run(label, func(t *testing.T) {
			image := ext94Read(t, filepath.Join(root, "image"+label+".ext4"))
			filePieces, fileRecords := ext94Files(t, filepath.Join(root, "tree"+label))
			extents := ext94Extents(t, filepath.Join(root, "extents"+label+".tsv"))
			fileStore, filePhysical, fileCount, fileLogical := ext94Pack(t, fileRecords, nil)
			defer fileStore.Close()
			t.Logf("image=%s file_objects=%d file_chunks=%d file_unique_logical=%d physical_file_pack=%d extents=%d image_bytes=%d image_sha=%x", label, len(filePieces), fileCount, fileLogical, filePhysical, len(extents), len(image), sha256.Sum256(image))
			for _, name := range []string{"image-cdc", "fixed-4k", "file-aware-gaps", "file-aware-joined-gaps"} {
				t.Run(name, func(t *testing.T) {
					at := time.Now()
					var m ext94Model
					switch name {
					case "image-cdc":
						m = ext94ModelFlat(t, image, false)
					case "fixed-4k":
						m = ext94ModelFlat(t, image, true)
					default:
						m = ext94ModelFile(t, image, filePieces, extents, name == "file-aware-joined-gaps")
					}
					recipe, shared, refs := ext94Recipe(t, m, image, fileRecords)
					imgStore, physical, count, logical := ext94Pack(t, m.records, fileRecords)
					defer imgStore.Close()
					ext94VerifyRecipe(t, recipe, image, fileRecords, fileStore, imgStore)
					ext94Ranges(t, m, image, fileRecords, fileStore, imgStore)
					t.Logf("image=%s policy=%s exact_refs=%d recipe=%d shared_file_bytes=%d new_chunks=%d new_unique_logical=%d new_physical_pack=%d increment_total=%d with_files=%d elapsed=%s", label, name, refs, len(recipe), shared, count, logical, physical, physical+int64(len(recipe)), filePhysical+physical+int64(len(recipe)), time.Since(at))
				})
			}
		})
	}
}
