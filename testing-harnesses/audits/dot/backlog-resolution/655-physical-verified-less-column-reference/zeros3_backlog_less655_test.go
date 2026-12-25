// Test-only small-vector erasure coding reference on owned healthy pack bytes.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func pow643(p byte, v int) byte {
	x := byte(1)
	for i := 0; i < v; i++ {
		x = protMul(x, p)
	}
	return x
}
func inverse643(a [][]byte) ([][]byte, bool) {
	n := len(a)
	m := make([][]byte, n)
	for i := range a {
		if len(a[i]) != n {
			return nil, false
		}
		m[i] = make([]byte, 2*n)
		copy(m[i], a[i])
		m[i][n+i] = 1
	}
	for i := 0; i < n; i++ {
		p := i
		for p < n && m[p][i] == 0 {
			p++
		}
		if p == n {
			return nil, false
		}
		m[i], m[p] = m[p], m[i]
		f := protInv(m[i][i])
		for j := i; j < 2*n; j++ {
			m[i][j] = protMul(m[i][j], f)
		}
		for k := 0; k < n; k++ {
			if k == i {
				continue
			}
			c := m[k][i]
			if c == 0 {
				continue
			}
			for j := i; j < 2*n; j++ {
				m[k][j] ^= protMul(c, m[i][j])
			}
		}
	}
	out := make([][]byte, n)
	for i := range m {
		out[i] = m[i][n:]
	}
	return out, true
}
func matrix643(n int) ([][]byte, []int) {
	const alpha = 2
	const m = 2
	groups := make([]int, n)
	pos := make([]int, n)
	at := 0
	for g := 0; g < alpha+1; g++ {
		size := n / (alpha + 1)
		if g < n%(alpha+1) {
			size++
		}
		for j := 0; j < size; j++ {
			groups[at] = g
			pos[at] = j + 1
			at++
		}
	}
	H := make([][]byte, m*alpha)
	for i := range H {
		H[i] = make([]byte, n*alpha)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < alpha; j++ {
			v := pow643(2, (pos[i]*(alpha+1)+(groups[i]+1))*alpha+j+1)
			for z := 0; z < alpha; z++ {
				if groups[i] == z || j == z {
					H[z*m][i*alpha+j] = 1
					H[z*m+1][i*alpha+j] = v
				}
			}
		}
	}
	return H, groups
}
func submatrix643(H [][]byte, columns []int) [][]byte {
	a := make([][]byte, len(H))
	for i, r := range H {
		a[i] = make([]byte, len(columns))
		for j, k := range columns {
			a[i][j] = r[k]
		}
	}
	return a
}
func solve643(H [][]byte, known [][]byte, unknown []int, sub int) ([][]byte, bool) {
	inv, ok := inverse643(submatrix643(H, unknown))
	if !ok {
		return nil, false
	}
	rhs := make([][]byte, len(H))
	for i, row := range H {
		rhs[i] = make([]byte, sub)
		for j, c := range row {
			if c == 0 || known[j] == nil {
				continue
			}
			protMulAdd(rhs[i], known[j], c)
		}
	}
	out := make([][]byte, len(unknown))
	for i := range out {
		out[i] = make([]byte, sub)
		for j, c := range inv[i] {
			if c != 0 {
				protMulAdd(out[i], rhs[j], c)
			}
		}
	}
	return out, true
}
func TestBacklogLessPhysical655(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_655_TS"), "4.0.8.tgz"))
	if e != nil {
		t.Fatal(e)
	}
	old, oldMin := segTargetBytes, segMinSealBytes
	defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
	segTargetBytes, segMinSealBytes = 64<<20, 1
	off := 0
	for i, n := range []int{24 << 10, 96 << 10, 400 << 10, 1300 << 10, 3700 << 10} {
		if off+n > len(raw) {
			t.Fatal("insufficient actual corpus")
		}
		body := raw[off : off+n]
		off += n
		key := fmt.Sprintf("r/%06d", i)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(n), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		s.sealSegments()
		ent, m, e := s.headServed("b", key)
		if e != nil || ent.size != int64(n) {
			t.Fatal("actual native source identity", e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, body) {
			t.Fatal("actual original body", e)
		}
	}
	s.sealSegments()

	deep, e := s.Verify(true)
	if e != nil || !deep.OK() {
		t.Fatal("native source deep", e, deep.Issues)
	}
	files, e := listPackInventory(s.root, s.formatSnapshot().StoreFormatVersion)
	if e != nil || len(files) < 5 {
		t.Fatal("native real pack source", e, len(files))
	}
	type pack643 struct {
		path string
		n    int64
	}
	var packs []pack643
	for _, f := range files {
		fi, e := os.Stat(f.path)
		if e != nil {
			t.Fatal(e)
		}
		packs = append(packs, pack643{f.path, fi.Size()})
	}
	slices.SortFunc(packs, func(a, b pack643) int {
		if a.n < b.n {
			return -1
		}
		if a.n > b.n {
			return 1
		}
		return 0
	})
	for _, k := range []int{4, 6, 8} {
		t.Run(fmt.Sprint(k), func(t *testing.T) {
			n := k + 2
			H, groups := matrix643(n)
			rankCases := 0
			for i := 0; i < n; i++ {
				for j := i + 1; j < n; j++ {
					if _, ok := inverse643(submatrix643(H, []int{2 * i, 2*i + 1, 2 * j, 2*j + 1})); !ok {
						t.Fatal("GF whole column rank", n, i, j)
					}
					rankCases++
				}
			}
			for _, p := range packs {
				if _, _, e := verifyPackFile(p.path); e != nil {
					t.Fatal(e)
				}
				body, e := os.ReadFile(p.path)
				if e != nil || int64(len(body)) != p.n {
					t.Fatal(e)
				}
				sha := sha256.Sum256(body)
				g := protGeom{k: k, m: 2, slice: protDefaultSlice, size: p.n}
				L := int((g.colLen() + 8191) / 8192 * 8192)
				sub := L / 2
				columns := make([][]byte, 2*n)
				for i := 0; i < 2*k; i++ {
					columns[i] = make([]byte, sub)
					off := i * sub
					if off < len(body) {
						copy(columns[i], body[off:min(len(body), off+sub)])
					}
				}
				parity := []int{2 * k, 2*k + 1, 2*k + 2, 2*k + 3}
				start := time.Now()
				encoded, ok := solve643(H, columns, parity, sub)
				if !ok {
					t.Fatal("systematic encode matrix")
				}
				for i, p := range parity {
					columns[p] = encoded[i]
				}
				encodeWall := time.Since(start)
				if len(body) < 90000 {
					continue
				}
				t.Logf("source pack=%d k=%d sha=%x encode=%s", len(body), k, sha, encodeWall)
				physical655(t, body, g, H, groups, columns, sub)
			}
		})
	}
}

// The receipt hashes a fixed on-disk header; it is independent of the selected payload.
// Both layouts use the same 16-KiB verified slice granularity and receipt structure.
type diskColumn655 struct {
	path              string
	digest            [32]byte
	sizes             []int
	header            int
	logical, physical int64
}
type readCost655 struct{ bytes, calls int64 }

func writeColumn655(t *testing.T, path string, parts [][]byte) diskColumn655 {
	t.Helper()
	var c diskColumn655
	c.path = path
	var h bytes.Buffer
	binary.Write(&h, binary.LittleEndian, uint32(len(parts)))
	for _, p := range parts {
		c.sizes = append(c.sizes, len(p))
		binary.Write(&h, binary.LittleEndian, uint32(len(p)))
		for off := 0; off < len(p); off += 16384 {
			d := sha256.Sum256(p[off:min(len(p), off+16384)])
			h.Write(d[:])
		}
	}
	c.header = h.Len()
	c.digest = sha256.Sum256(h.Bytes())
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(h.Bytes()); e != nil {
		t.Fatal(e)
	}
	for _, p := range parts {
		if _, e = f.Write(p); e != nil {
			t.Fatal(e)
		}
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	fi, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	c.logical = fi.Size()
	c.physical = fi.Sys().(*syscall.Stat_t).Blocks * 512
	return c
}
func get655(t *testing.T, c diskColumn655, selected []bool, cost *readCost655) [][]byte {
	t.Helper()
	f, e := os.Open(c.path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	h := make([]byte, c.header)
	if _, e = io.ReadFull(f, h); e != nil || sha256.Sum256(h) != c.digest {
		t.Fatal("header identity", e)
	}
	cost.bytes += int64(len(h))
	cost.calls++
	if int(binary.LittleEndian.Uint32(h)) != len(selected) {
		t.Fatal("header parts")
	}
	pos, off := 4, int64(c.header)
	out := make([][]byte, len(selected))
	for i, want := range selected {
		n := int(binary.LittleEndian.Uint32(h[pos:]))
		pos += 4
		if n != c.sizes[i] {
			t.Fatal("declared part")
		}
		for j := 0; j < n; j += 16384 {
			size := min(n-j, 16384)
			if want {
				if out[i] == nil {
					out[i] = make([]byte, n)
				}
				dst := out[i][j : j+size]
				m, e := f.ReadAt(dst, off+int64(j))
				if e != nil || m != size || sha256.Sum256(dst) != [32]byte(h[pos:pos+32]) {
					t.Fatal("verified selected slice", m, e)
				}
				cost.bytes += int64(m)
				cost.calls++
			}
			pos += 32
		}
		if want && n == 0 {
			out[i] = []byte{}
		}
		off += int64(n)
	}
	if pos != len(h) || off != c.logical {
		t.Fatal("exact column grammar")
	}
	return out
}
func physical655(t *testing.T, body []byte, g protGeom, H [][]byte, groups []int, less [][]byte, sub int) {
	t.Helper()
	k, n, L := g.k, g.k+2, int(g.colLen())
	dir, e := os.MkdirTemp("", "less655-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	rs := make([][]byte, n)
	for i := 0; i < n; i++ {
		rs[i] = make([]byte, int(g.colBytes(i)))
	}
	for i := 0; i < k; i++ {
		off := i * L
		if off < len(body) {
			copy(rs[i], body[off:min(len(body), off+L)])
		}
	}
	for i := k; i < n; i++ {
		for j := 0; j < k; j++ {
			protMulAdd(rs[i], rs[j], protCoef(k, i, j))
		}
	}
	fileRS, fileLESS := make([]diskColumn655, n), make([]diskColumn655, n)
	var logicalRS, physicalRS, logicalLESS, physicalLESS int64
	for i := 0; i < n; i++ {
		fileRS[i] = writeColumn655(t, filepath.Join(dir, fmt.Sprintf("rs-%d", i)), [][]byte{rs[i]})
		fileLESS[i] = writeColumn655(t, filepath.Join(dir, fmt.Sprintf("less-%d", i)), less[2*i:2*i+2])
		logicalRS += fileRS[i].logical
		physicalRS += fileRS[i].physical
		logicalLESS += fileLESS[i].logical
		physicalLESS += fileLESS[i].physical
	}
	var costs [2]readCost655
	var times [2]time.Duration
	for lost := 0; lost < n; lost++ {
		if len(rs[lost]) == 0 {
			continue
		}
		// RS: all data rows for parity, otherwise one parity and every remaining data row.
		for q := 0; q < 2; q++ {
			arm := (lost + q) % 2
			start := time.Now()
			if arm == 0 {
				out := make([]byte, L)
				row := lost
				if lost < k {
					row = k
				}
				for i := 0; i < k; i++ {
					if i == lost {
						continue
					}
					v := get655(t, fileRS[i], []bool{true}, &costs[0])[0]
					protMulAdd(out, v, protCoef(k, row, i))
				}
				if lost < k {
					v := get655(t, fileRS[k], []bool{true}, &costs[0])[0]
					protMulAdd(out, v, 1)
				}
				if !bytes.Equal(out[:len(rs[lost])], rs[lost]) {
					t.Fatal("exact RS virtual omitted column", lost)
				}
			} else {
				z := groups[lost]
				E := make([][]byte, 2)
				for m := 0; m < 2; m++ {
					E[m] = make([]byte, 2*n)
					for j := range E[m] {
						if z < 2 {
							E[m][j] = H[z*2+m][j]
						} else {
							E[m][j] = H[m][j] ^ H[2+m][j]
						}
					}
				}
				known := make([][]byte, 2*n)
				for i := 0; i < n; i++ {
					if i == lost {
						continue
					}
					sel := []bool{E[0][2*i] != 0, E[0][2*i+1] != 0}
					if !sel[0] && !sel[1] {
						continue
					}
					v := get655(t, fileLESS[i], sel, &costs[1])
					copy(known[2*i:], v)
				}
				out, ok := solve643(E, known, []int{2 * lost, 2*lost + 1}, sub)
				if !ok || !bytes.Equal(out[0], less[2*lost]) || !bytes.Equal(out[1], less[2*lost+1]) {
					t.Fatal("exact LESS virtual omitted column", lost)
				}
			}
			times[arm] += time.Since(start)
		}
	}
	// Independently read the systematic bytes from both reference layouts.
	for arm := 0; arm < 2; arm++ {
		var full bytes.Buffer
		var cost readCost655
		for i := 0; i < k; i++ {
			if arm == 0 {
				full.Write(get655(t, fileRS[i], []bool{true}, &cost)[0])
			} else {
				for _, p := range get655(t, fileLESS[i], []bool{true, true}, &cost) {
					full.Write(p)
				}
			}
		}
		if !bytes.Equal(full.Bytes()[:len(body)], body) {
			t.Fatal("exact source pack bytes", arm)
		}
	}
	t.Logf("physical_less pack=%d k=%d rs_logical=%d less_logical=%d rs_physical=%d less_physical=%d rs_read=%d less_read=%d rs_calls=%d less_calls=%d rs_wall=%v less_wall=%v", len(body), k, logicalRS, logicalLESS, physicalRS, physicalLESS, costs[0].bytes, costs[1].bytes, costs[0].calls, costs[1].calls, times[0], times[1])
}
