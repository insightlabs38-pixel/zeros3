package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

var coeff1693_4 = []byte{97, 200, 77, 217, 213, 39, 167, 183, 130, 87, 166, 164, 19, 231, 172, 246, 126, 243, 52, 91, 233, 145, 85, 9, 204, 237, 209, 60, 24, 194, 127, 112, 89, 16, 14, 210, 33, 11, 249, 226, 115, 64, 155, 255, 198, 221, 96, 205, 219, 95, 42, 84, 174, 132, 66, 232, 63, 82, 117, 1, 25, 102, 193, 161, 46, 187, 12, 235, 74, 185, 153, 218, 180, 154, 50, 197, 114, 196, 141, 245}
var coeff1693_16 = []byte{221, 220, 34, 201, 22, 94, 29, 241, 242, 137, 24, 134, 68, 50, 122, 92, 20, 204, 97, 67, 107, 247, 111, 70, 184, 118, 224, 86, 186, 138, 237, 40, 160, 19, 132, 48, 209, 203, 250, 18, 91, 117, 5, 147, 206, 181, 243, 212, 76, 195, 239, 115, 77, 38, 25, 33, 90, 11, 163, 153, 142, 189, 58, 228, 73, 233, 79, 128, 32, 31, 2, 194, 60, 139, 215, 35, 170, 227, 78, 175}

func inverse1693(a [][]byte) [][]byte {
	n := len(a)
	z := make([][]byte, n)
	b := make([][]byte, n)
	for i := range n {
		b[i] = bytes.Clone(a[i])
		z[i] = make([]byte, n)
		z[i][i] = 1
	}
	for i := range n {
		p := i
		for p < n && b[p][i] == 0 {
			p++
		}
		if p == n {
			return nil
		}
		b[p], b[i] = b[i], b[p]
		z[p], z[i] = z[i], z[p]
		f := protInv(b[i][i])
		for j := range n {
			b[i][j] = protMul(b[i][j], f)
			z[i][j] = protMul(z[i][j], f)
		}
		for j := range n {
			if j != i {
				c := b[j][i]
				protMulAdd(b[j], b[i], c)
				protMulAdd(z[j], z[i], c)
			}
		}
	}
	return z
}
func vectorH1693(a int) [][]byte {
	lam := coeff1693_4
	template := 4
	if a == 16 {
		lam = coeff1693_16
		template = 8
	}
	h := make([][]byte, 4*a)
	for r := range h {
		h[r] = make([]byte, 20*a)
	}
	for i := range 20 {
		stage, x := (i%template)/4, i%4
		stride := 1
		if stage == 1 {
			stride = 4
		}
		for j := range a {
			digit := j / stride % 4
			v := lam[4*i+digit]
			alt := j + (x-digit)*stride
			c := byte(1)
			for r := range 4 {
				h[4*j+r][i*a+j] = c
				h[4*alt+r][i*a+j] = c
				c = protMul(c, v)
			}
		}
	}
	return h
}
func apply1693(h [][]byte, data [][]byte, size int) [][]byte {
	out := make([][]byte, len(h))
	for i, row := range h {
		out[i] = make([]byte, size)
		for j, c := range row {
			if c != 0 {
				protMulAdd(out[i], data[j], c)
			}
		}
	}
	return out
}

const a1693 = 16
const sz1693 = 16 << 10

type addr1693 struct{ col, sub int }
type layout1693 struct {
	logical  []addr1693
	physical [20][]int // sub-stripe to file ordinal
}

func layoutMake1693(mode string) layout1693 {
	var l layout1693
	add := func(c, j int) { l.logical = append(l.logical, addr1693{c, j}) }
	switch mode {
	case "column":
		for c := range 16 {
			for j := range a1693 {
				add(c, j)
			}
		}
	case "stripe":
		for j := range a1693 {
			for c := range 16 {
				add(c, j)
			}
		}
	case "major":
		// Consecutive anchors use distinct digits in both template positions.
		for shift := range 4 {
			for d := range 4 {
				anchor := d + 4*((shift+d)%4)
				for c := range 16 {
					st := (c % 8) / 4
					stride := 1
					if st == 1 {
						stride = 4
					}
					x := c % 4
					if anchor/stride%4 != x {
						continue
					}
					for j := range a1693 {
						if j+(x-j/stride%4)*stride == anchor {
							add(c, j)
						}
					}
				}
			}
		}
	}
	if len(l.logical) != 16*a1693 {
		panic("geometry")
	}
	var seen [16][a1693]bool
	var count [20]int
	for c := range 20 {
		l.physical[c] = make([]int, a1693)
	}
	for _, x := range l.logical {
		if seen[x.col][x.sub] {
			panic("duplicate")
		}
		seen[x.col][x.sub] = true
		l.physical[x.col][x.sub] = count[x.col]
		count[x.col]++
	}
	for c := 16; c < 20; c++ {
		for j := range a1693 {
			l.physical[c][j] = j
		}
	}
	return l
}

type disk1693 struct {
	h            [][]byte
	data, proof  [20]*os.File
	sums         [20][][32]byte
	l            layout1693
	groups       int
	bytes, calls int64
}

func (d *disk1693) fetch(t *testing.T, group int, need map[addr1693]bool) map[addr1693][]byte {
	out := make(map[addr1693][]byte, len(need))
	for col := range 20 {
		var xs []addr1693
		for x := range need {
			if x.col == col {
				xs = append(xs, x)
			}
		}
		sort.Slice(xs, func(i, j int) bool { return d.l.physical[col][xs[i].sub] < d.l.physical[col][xs[j].sub] })
		for i := 0; i < len(xs); {
			p := group*a1693 + d.l.physical[col][xs[i].sub]
			end := i + 1
			for end < len(xs) && d.l.physical[col][xs[end].sub] == p-group*a1693+end-i {
				end++
			}
			raw := make([]byte, (end-i)*sz1693)
			proof := make([]byte, (end-i)*32)
			n, e := d.data[col].ReadAt(raw, int64(p*sz1693))
			if e != nil || n != len(raw) {
				t.Fatal("data read", e)
			}
			n, e = d.proof[col].ReadAt(proof, int64(p*32))
			if e != nil || n != len(proof) {
				t.Fatal("proof read", e)
			}
			d.bytes += int64(len(raw) + len(proof))
			d.calls += 2
			for k := i; k < end; k++ {
				x := xs[k]
				b := raw[(k-i)*sz1693 : (k-i+1)*sz1693]
				sum := sha256.Sum256(b)
				if sum != d.sums[col][p+k-i] || !bytes.Equal(sum[:], proof[(k-i)*32:(k-i+1)*32]) {
					t.Fatal("proof mismatch")
				}
				out[x] = b
			}
			i = end
		}
	}
	return out
}
func build1693(t *testing.T, pack []byte, mode string, vector bool) (*disk1693, func()) {
	l := layoutMake1693(mode)
	groups := (len(pack) + 16*a1693*sz1693 - 1) / (16 * a1693 * sz1693)
	h := vectorH1693(a1693)
	d := &disk1693{l: l, groups: groups, h: h}
	hp := make([][]byte, 4*a1693)
	hd := make([][]byte, 4*a1693)
	for i := range h {
		hp[i] = h[i][16*a1693:]
		hd[i] = h[i][:16*a1693]
	}
	inv := inverse1693(hp)
	if inv == nil {
		t.Fatal("inverse")
	}
	dir := t.TempDir()
	for c := range 20 {
		var e error
		d.data[c], e = os.Create(filepath.Join(dir, fmt.Sprintf("d%d", c)))
		if e != nil {
			t.Fatal(e)
		}
		d.proof[c], e = os.Create(filepath.Join(dir, fmt.Sprintf("p%d", c)))
		if e != nil {
			t.Fatal(e)
		}
		d.sums[c] = make([][32]byte, groups*a1693)
	}
	padded := make([]byte, groups*16*a1693*sz1693)
	copy(padded, pack)
	for g := range groups {
		data := make([][]byte, 16*a1693)
		for i, x := range l.logical {
			off := (g*16*a1693 + i) * sz1693
			data[x.col*a1693+x.sub] = padded[off : off+sz1693]
		}
		var parity [][]byte
		if vector {
			parity = apply1693(inv, apply1693(hd, data, sz1693), sz1693)
		} else {
			parity = make([][]byte, 4*a1693)
			for r := range 4 {
				for j := range a1693 {
					b := make([]byte, sz1693)
					for c := range 16 {
						protMulAdd(b, data[c*a1693+j], protCoef(16, 16+r, c))
					}
					parity[r*a1693+j] = b
				}
			}
		}
		for i, b := range append(data, parity...) {
			c, j := i/a1693, i%a1693
			ord := g*a1693 + l.physical[c][j]
			sum := sha256.Sum256(b)
			d.sums[c][ord] = sum
			if n, e := d.data[c].WriteAt(b, int64(ord*sz1693)); e != nil || n != len(b) {
				t.Fatal("write", e)
			}
			if n, e := d.proof[c].WriteAt(sum[:], int64(ord*32)); e != nil || n != 32 {
				t.Fatal("proof write", e)
			}
		}
	}
	close := func() {
		for i := range 20 {
			d.data[i].Close()
			d.proof[i].Close()
		}
		if e := os.RemoveAll(dir); e != nil {
			t.Fatal(e)
		}
	}
	return d, close
}
func (d *disk1693) read(t *testing.T, off, n, lost int, vector bool) ([]byte, int64, int64, int64) {
	d.bytes, d.calls = 0, 0
	result := make([]byte, n)
	h := d.h
	var extra int64
	first, last := off/sz1693, (off+n-1)/sz1693
	for g := first / (16 * a1693); g <= last/(16*a1693); g++ {
		want := map[addr1693]int{}
		need := map[addr1693]bool{}
		groups := map[int][]int{}
		use := []int{}
		for i := range 20 {
			if i != lost && len(use) < 16 {
				use = append(use, i)
			}
		}
		for p := max(first, g*16*a1693); p <= min(last, (g+1)*16*a1693-1); p++ {
			x := d.l.logical[p%(16*a1693)]
			want[x] = p
			if x.col != lost {
				need[x] = true
				continue
			}
			if vector {
				stride := 1
				if (lost%8)/4 == 1 {
					stride = 4
				}
				anchor := x.sub + (lost%4-x.sub/stride%4)*stride
				groups[anchor] = append(groups[anchor], x.sub)
				for r := range 4 {
					for i, c := range h[4*anchor+r] {
						if c != 0 && i/a1693 != lost {
							need[addr1693{i / a1693, i % a1693}] = true
						}
					}
				}
			} else {
				for _, c := range use {
					need[addr1693{c, x.sub}] = true
				}
			}
		}
		extra += int64(len(need)) * int64(sz1693+32)
		// Report recovery helpers separately from healthy request slices.
		for x := range want {
			if x.col != lost {
				extra -= sz1693 + 32
			}
		}
		data := d.fetch(t, g, need)
		if lost >= 0 && vector {
			stride := 1
			if (lost%8)/4 == 1 {
				stride = 4
			}
			x := lost % 4
			for anchor := range groups {
				mat := make([][]byte, 4)
				rhs := make([][]byte, 4)
				targets := []int{}
				for digit := range 4 {
					targets = append(targets, anchor+(digit-x)*stride)
				}
				for r := range 4 {
					row := h[4*anchor+r]
					mat[r] = make([]byte, 4)
					rhs[r] = make([]byte, sz1693)
					for i, j := range targets {
						mat[r][i] = row[lost*a1693+j]
					}
					for i, c := range row {
						if c != 0 && i/a1693 != lost {
							protMulAdd(rhs[r], data[addr1693{i / a1693, i % a1693}], c)
						}
					}
				}
				inv := inverse1693(mat)
				if inv == nil {
					t.Fatal("inverse")
				}
				recover := apply1693(inv, rhs, sz1693)
				for i, j := range targets {
					data[addr1693{lost, j}] = recover[i]
				}
			}
		} else if lost >= 0 {
			inv, e := protDecoder(16, use)
			if e != nil {
				t.Fatal(e)
			}
			for x := range want {
				if x.col == lost {
					b := make([]byte, sz1693)
					for i, c := range use {
						protMulAdd(b, data[addr1693{c, x.sub}], inv[lost][i])
					}
					data[x] = b
				}
			}
		}
		for x, p := range want {
			b := data[x]
			if len(b) != sz1693 {
				t.Fatal("missing")
			}
			a, z := max(off, p*sz1693), min(off+n, (p+1)*sz1693)
			copy(result[a-off:z-off], b[a-p*sz1693:z-p*sz1693])
		}
	}
	return result, d.bytes, d.calls, extra
}
func TestBacklogNativeVectorLayout1693(t *testing.T) {
	for _, family := range []string{"source", "elf"} {
		root := t.TempDir()
		s, e := OpenStore(root)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("fixture"); e != nil {
			t.Fatal(e)
		}
		path := "/tmp/zs-base203/zeros3.go"
		if family == "elf" {
			path = os.Getenv("ZEROS3_1691_ELF")
		}
		body, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if len(body) > 12<<20 {
			body = body[:12<<20]
		}
		_, e = s.PutObject("fixture", "body", body, "", nil)
		if e != nil {
			t.Fatal(e)
		}
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			t.Fatal(e)
		}
		opt := defaultCompactOptions()
		opt.TargetBytes = 4 << 20
		opt.MinBytes = 32 << 10
		opt.PackSmall = true
		_, e = s.compactLive(rr.liveSet(), opt)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		var pack []byte
		var entries []packEntry
		if e = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || filepath.Ext(path) != ".pack" {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return e
			}
			if st.Size() > int64(len(pack)) {
				_, entries, e = verifyPackFile(path)
				if e != nil {
					return e
				}
				pack, e = os.ReadFile(path)
			}
			return e
		}); e != nil {
			t.Fatal(e)
		}
		if len(pack) <= 256<<10 || len(entries) < 4 {
			t.Fatal("pack fixture", len(pack), len(entries))
		}
		type request struct {
			off, n int
			kind   string
		}
		var requests []request
		for i := range 12 {
			j := i * (len(entries) - 1) / 11
			r := entries[j]
			off, n := int(r.off), int(r.stored)
			if n > 0 && off+n <= len(pack) {
				requests = append(requests, request{off, n, "record"})
			}
			requests = append(requests, request{(i * 7919) % (len(pack) - 4096), 4096, "4KiB"})
			requests = append(requests, request{(i * 65537) % (len(pack) - (256 << 10)), 256 << 10, "256KiB"})
		}
		for _, mode := range []string{"column", "stripe", "major"} {
			for _, vector := range []bool{false, true} {
				if !vector && mode != "column" {
					continue
				}
				d, close := build1693(t, pack, mode, vector)
				for _, kind := range []string{"4KiB", "record", "256KiB"} {
					for _, degraded := range []bool{false, true} {
						var helper, calls, extra, logical int64
						count := 0
						start := time.Now()
						for _, rq := range requests {
							if rq.kind != kind {
								continue
							}
							losses := []int{-1}
							if degraded {
								losses = []int{0, 1, 4, 5, 8, 11, 12, 15}
							}
							for _, lost := range losses {
								b, h, c, x := d.read(t, rq.off, rq.n, lost, vector)
								if !bytes.Equal(b, pack[rq.off:rq.off+rq.n]) {
									t.Fatal("request exact", mode, vector, lost, rq)
								}
								helper += h
								calls += c
								extra += x
								logical += int64(rq.n)
								count++
							}
						}
						t.Logf("layout1693 family=%s pack=%d padded=%d mode=%s vector=%v kind=%s degraded=%v requests=%d logical=%d helper=%d calls=%d extra=%d wall_ns=%d", family, len(pack), d.groups*16*a1693*sz1693, mode, vector, kind, degraded, count, logical, helper, calls, extra, time.Since(start).Nanoseconds())
					}
				}
				// Complete native pack bytes in the healthy layout, no format claim.
				b, _, _, _ := d.read(t, 0, len(pack), -1, vector)
				if sha256.Sum256(b) != sha256.Sum256(pack) {
					t.Fatal("whole native pack")
				}
				close()
			}
		}
	}
}
