package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

type lr8Ref struct {
	h   [32]byte
	n   uint32
	end bool
	tag uint16
}

type lr8Rows struct {
	ref  []lr8Ref
	hash [32]byte
	size uint64
}

type lr8File struct {
	name string
	refs []lr8Ref
}

func lr8Read(t *testing.T, name string) lr8Rows {
	t.Helper()
	f, err := os.Open(filepath.Join("input", name+".tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	a := tar.NewReader(z)
	var files []lr8File
	for {
		entry, err := a.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if entry.Typeflag != tar.TypeReg || entry.Size <= 0 || entry.Size > 2<<20 {
			continue
		}
		_, key, found := strings.Cut(entry.Name, "/")
		if !found || key == "" {
			t.Fatal("source tar without a relative member", name, entry.Name)
		}
		id := sha256.Sum256([]byte(key))
		curr := lr8File{name: key}
		chunker := newCDCChunker(a)
		for {
			block, err := chunker.nextView()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			curr.refs = append(curr.refs, lr8Ref{h: sha256.Sum256(block), n: uint32(len(block))})
		}
		chunker.release()
		if len(curr.refs) == 0 {
			t.Fatal("expected nonempty reference list", key)
		}
		curr.refs[len(curr.refs)-1].end = true
		curr.refs[len(curr.refs)-1].tag = binary.LittleEndian.Uint16(id[:2])
		files = append(files, curr)
	}
	slices.SortFunc(files, func(a, b lr8File) int { return strings.Compare(a.name, b.name) })
	var rs []lr8Ref
	for i, file := range files {
		if i > 0 && file.name == files[i-1].name {
			t.Fatalf("ambiguous duplicate member %q", file.name)
		}
		rs = append(rs, file.refs...)
	}
	if len(rs) < 128 {
		t.Fatalf("too few refs for native multipart pages: %d", len(rs))
	}
	out := lr8Reference(rs)
	fmt.Printf("INPUT,%s,%d,%d,%d,%x\n", name, len(files), len(rs), out.size, out.hash)
	return out
}

func lr8Reference(rs []lr8Ref) (d lr8Rows) {
	d.ref = rs
	h := sha256.New()
	var b [36]byte
	for _, r := range rs {
		copy(b[:32], r.h[:])
		binary.LittleEndian.PutUint32(b[32:], r.n)
		h.Write(b[:])
		d.size += uint64(r.n)
	}
	copy(d.hash[:], h.Sum(nil))
	return
}

type lr8Mode struct {
	name, magic string
	fixed       int
}

var lr8Modes = []lr8Mode{
	{"fixed512", "R8FL", 512},
	{"fixed768", "R8FM", 768},
	{"fixed1024", journalPartPageIndex, 1024},
	{"digest", "R8A1", 0},
	{"rolling16", "R8A1", 0},
	{"file-anchor", "R8A1", 0},
}

func lr8Cut(rs []lr8Ref, mode lr8Mode) []int {
	return lr8CutAt(rs, mode, journalPartPageRows)
}

func lr8CutAt(rs []lr8Ref, mode lr8Mode, maxRows int) []int {
	if mode.fixed != 0 {
		var c []int
		for i := mode.fixed; i < len(rs); i += mode.fixed {
			c = append(c, i)
		}
		return append(c, len(rs))
	}
	var c []int
	at := 0
	var h uint64
	var window [16]uint64
	for i, r := range rs {
		var hit bool
		switch mode.name {
		case "digest":
			hit = binary.LittleEndian.Uint16(r.h[:2])&511 == 0
		case "rolling16":
			q := binary.LittleEndian.Uint64(r.h[:8])
			old := window[i&15]
			window[i&15] = q
			h = bits.RotateLeft64(h, 1) ^ q ^ bits.RotateLeft64(old, 16)
			hit = h&511 == 0
		case "file-anchor":
			hit = r.end && r.tag&511 == 0
		}
		np := i + 1 - at
		if np == maxRows || np >= 256 && hit || i+1 == len(rs) {
			at = i + 1
			c = append(c, at)
		}
	}
	return c
}

type lr8Disk struct {
	files          map[[32]byte][]byte
	wire, physical int64
}

func (d *lr8Disk) put(t *testing.T, body []byte) [32]byte {
	t.Helper()
	h := sha256.Sum256(body)
	if prior := d.files[h]; prior != nil {
		if !bytes.Equal(prior, body) {
			t.Fatal("digest collision in reference")
		}
		return h
	}
	d.files[h] = body
	n := int64(len(body))
	d.wire += n
	d.physical += (n + 4095) &^ 4095
	return h
}

type lr8Root struct {
	disk        *lr8Disk
	id          [32]byte
	cuts        []int
	rootByte    int
	newWire     int64
	newPhysical int64
	uniqueNew   int
}

func lr8Write(t *testing.T, d *lr8Disk, refs []lr8Ref, mode lr8Mode) lr8Root {
	return lr8WriteCuts(t, d, refs, mode, lr8Cut(refs, mode))
}

func lr8WriteCuts(t *testing.T, d *lr8Disk, refs []lr8Ref, mode lr8Mode, cuts []int) lr8Root {
	t.Helper()
	r := lr8Root{disk: d, cuts: cuts}
	owingWire, owingPhysical, owingN := d.wire, d.physical, len(d.files)
	rootWidth := 32
	if mode.fixed == 0 {
		rootWidth += 4
	}
	b := make([]byte, 0, 8+rootWidth*len(r.cuts))
	b = append(b, mode.magic...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(refs)))
	last := 0
	for _, end := range r.cuts {
		leaf := make([]byte, 0, 8+journalPartPageRow*(end-last))
		leaf = append(leaf, journalPartPageLeaf...)
		leaf = binary.LittleEndian.AppendUint32(leaf, uint32(end-last))
		for _, row := range refs[last:end] {
			leaf = append(leaf, row.h[:]...)
			leaf = binary.LittleEndian.AppendUint32(leaf, row.n)
		}
		sum := d.put(t, leaf)
		if mode.fixed == 0 {
			b = binary.LittleEndian.AppendUint32(b, uint32(end))
		}
		b = append(b, sum[:]...)
		last = end
	}
	r.id = d.put(t, b)
	r.rootByte = len(b)
	r.newWire, r.newPhysical, r.uniqueNew = d.wire-owingWire, d.physical-owingPhysical, len(d.files)-owingN
	return r
}

func lr8RootBody(r lr8Root, mode lr8Mode) (flat []byte, n int, ok bool) {
	b := r.disk.files[r.id]
	if len(b) < 8 || string(b[:4]) != mode.magic || sha256.Sum256(b) != r.id {
		return nil, 0, false
	}
	n = int(binary.LittleEndian.Uint32(b[4:8]))
	if mode.fixed == journalPartPageRows {
		_, nn, rows, err := decodeJournalPartPage(b)
		return rows, nn, err == nil
	}
	v := b[8:]
	if mode.fixed != 0 {
		return v, n, len(v)%32 == 0 && len(v)/32 == (n+mode.fixed-1)/mode.fixed
	}
	if len(v) == 0 || len(v)%36 != 0 {
		return nil, 0, false
	}
	last := 0
	for a := range slices.Chunk(v, 36) {
		end := int(binary.LittleEndian.Uint32(a[:4]))
		if end <= last || end > n || end-last > journalPartPageRows {
			return nil, 0, false
		}
		last = end
	}
	return v, n, last == n
}

func lr8Page(r lr8Root, mode lr8Mode, index []byte, total, i int) ([]byte, int, int, bool) {
	width, off := 32, 0
	var lo, hi int
	if mode.fixed != 0 {
		lo, hi = i*mode.fixed, min((i+1)*mode.fixed, total)
	} else {
		width, off = 36, 4
		lo = 0
		if i != 0 {
			lo = int(binary.LittleEndian.Uint32(index[(i-1)*width:]))
		}
		hi = int(binary.LittleEndian.Uint32(index[i*width:]))
	}
	sum := [32]byte(index[i*width+off : (i+1)*width])
	leaf := r.disk.files[sum]
	if sha256.Sum256(leaf) != sum {
		return nil, 0, 0, false
	}
	magic, n, rows, err := decodeJournalPartPage(leaf)
	return rows, lo, hi, err == nil && magic == journalPartPageLeaf && n == hi-lo
}

func lr8Equal(p []byte, expect lr8Ref) bool {
	return [32]byte(p[:32]) == expect.h && binary.LittleEndian.Uint32(p[32:36]) == expect.n
}

func lr8Lookup(r lr8Root, mode lr8Mode, i int) ([]byte, int, bool) {
	b, n, ok := lr8RootBody(r, mode)
	if !ok || i < 0 || i >= n {
		return nil, 0, false
	}
	var page int
	if mode.fixed != 0 {
		page = i / mode.fixed
	} else {
		page = sort.Search(len(b)/36, func(j int) bool {
			return binary.LittleEndian.Uint32(b[j*36:]) > uint32(i)
		})
	}
	rows, lo, hi, ok := lr8Page(r, mode, b, n, page)
	if !ok || i < lo || i >= hi {
		return nil, 0, false
	}
	return rows[(i-lo)*36 : (i-lo+1)*36], r.rootByte + len(rows) + journalPartPageHeader, true
}

func lr8Verify(t *testing.T, r lr8Root, mode lr8Mode, refs []lr8Ref) []int {
	t.Helper()
	index, total, ok := lr8RootBody(r, mode)
	if !ok || total != len(refs) {
		t.Fatal("invalid root or incorrect reference count", total, len(refs))
	}
	j := 0
	for p := range r.cuts {
		rows, lo, hi, ok := lr8Page(r, mode, index, total, p)
		if !ok || j != lo || r.cuts[p] != hi {
			t.Fatal("incorrect ordered coverage", p, j, lo, hi)
		}
		for raw := range slices.Chunk(rows, 36) {
			if !lr8Equal(raw, refs[j]) {
				t.Fatal("decoded reference differs", j)
			}
			j++
		}
		for _, boundary := range []int{lo, hi - 1} {
			raw, _, ok := lr8Lookup(r, mode, boundary)
			if !ok || !lr8Equal(raw, refs[boundary]) {
				t.Fatal("boundary ordinal lookup differs", boundary)
			}
		}
	}
	if j != len(refs) {
		t.Fatal("coverage mismatch")
	}
	rng := rand.New(rand.NewPCG(54201, uint64(len(refs))))
	out := make([]int, 1024)
	for s := range out {
		i := rng.IntN(len(refs))
		raw, verified, ok := lr8Lookup(r, mode, i)
		if !ok || !lr8Equal(raw, refs[i]) {
			t.Fatal("random ordinal lookup differs", i)
		}
		out[s] = verified
	}
	return out
}

func lr8Hist(t *testing.T, name string, list []lr8Rows) {
	t.Helper()
	for _, mode := range lr8Modes {
		d := &lr8Disk{files: make(map[[32]byte][]byte)}
		var all []int
		var worst int
		for i, src := range list {
			r := lr8Write(t, d, src.ref, mode)
			all = append(all, lr8Verify(t, r, mode, src.ref)...)
			last := 0
			for _, v := range r.cuts {
				worst = max(worst, r.rootByte+8+36*(v-last))
				last = v
			}
			fmt.Printf("VERSION,%s,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d,%x\n", name, mode.name, i, len(src.ref), src.size, len(r.cuts), r.rootByte, r.uniqueNew, r.newWire, r.newPhysical, d.physical, src.hash)
		}
		slices.Sort(all)
		p95 := all[(len(all)*95+99)/100-1]
		fmt.Printf("HISTORY,%s,%s,%d,%d,%d,%d,%d,%d\n", name, mode.name, len(d.files), d.wire, d.physical, p95, worst, len(all))
	}
}

func TestLR8(t *testing.T) {
	fmt.Println("INPUT,dataset,files,refs,logicalBytes,orderedVectorSHA")
	fmt.Println("VERSION,family,layout,rev,refs,logicalBytes,leaves,rootBytes,newFiles,newWire,newPhysical,retainedPhysical,orderedVectorSHA")
	fmt.Println("HISTORY,family,layout,files,wire,physical,coldP95,coldWorst,samples")
	var go0, kube0, python0 lr8Rows
	for _, family := range []string{"dev", "go", "python", "kube"} {
		var list []lr8Rows
		for i := range 3 {
			list = append(list, lr8Read(t, fmt.Sprintf("%s-%d", family, i)))
		}
		lr8Hist(t, family, list)
		switch family {
		case "go":
			go0 = list[0]
		case "kube":
			kube0 = list[0]
		case "python":
			python0 = list[0]
		}
	}
	base := kube0.ref[:min(16000, len(kube0.ref))]
	a := slices.Concat(base[:51], python0.ref[120:137], base[51:])
	b := slices.Concat(base[:91], base[122:])
	lr8Hist(t, "stress-splice", []lr8Rows{lr8Reference(base), lr8Reference(a), lr8Reference(b)})
	m := slices.Clone(base)
	copy(m[242:265], go0.ref[31:54])
	n := slices.Clone(m)
	copy(n[6677:6690], python0.ref[51:64])
	lr8Hist(t, "stress-replace", []lr8Rows{lr8Reference(base), lr8Reference(m), lr8Reference(n)})
	plain := slices.Repeat(go0.ref[120:293], 85)
	shift := slices.Concat(kube0.ref[238:262], plain)
	lr8Hist(t, "stress-repeat", []lr8Rows{lr8Reference(plain), lr8Reference(shift), lr8Reference(plain[113:])})
}
