package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"os"
	"path/filepath"
	"testing"
	"time"
)

var coeff1699_4 = []byte{97, 200, 77, 217, 213, 39, 167, 183, 130, 87, 166, 164, 19, 231, 172, 246, 126, 243, 52, 91, 233, 145, 85, 9, 204, 237, 209, 60, 24, 194, 127, 112, 89, 16, 14, 210, 33, 11, 249, 226, 115, 64, 155, 255, 198, 221, 96, 205, 219, 95, 42, 84, 174, 132, 66, 232, 63, 82, 117, 1, 25, 102, 193, 161, 46, 187, 12, 235, 74, 185, 153, 218, 180, 154, 50, 197, 114, 196, 141, 245}
var coeff1699_16 = []byte{221, 220, 34, 201, 22, 94, 29, 241, 242, 137, 24, 134, 68, 50, 122, 92, 20, 204, 97, 67, 107, 247, 111, 70, 184, 118, 224, 86, 186, 138, 237, 40, 160, 19, 132, 48, 209, 203, 250, 18, 91, 117, 5, 147, 206, 181, 243, 212, 76, 195, 239, 115, 77, 38, 25, 33, 90, 11, 163, 153, 142, 189, 58, 228, 73, 233, 79, 128, 32, 31, 2, 194, 60, 139, 215, 35, 170, 227, 78, 175}

func inverse1699(a [][]byte) [][]byte {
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
func vectorH1699(a int) [][]byte {
	lam := coeff1699_4
	template := 4
	if a == 16 {
		lam = coeff1699_16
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
func apply1699(h [][]byte, data [][]byte, size int) [][]byte {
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

type span1699 struct{ first, a int }

func blocks1699(g protGeom, mode string) []span1699 {
	n := g.slices(0)
	var out []span1699
	for p := 0; p < n; {
		remain := g.colLen() - int64(p)*g.slice
		a := 1
		if mode == "adaptive" && remain >= 16*g.slice {
			a = 16
		} else if mode != "scalar" && remain >= 4*g.slice {
			a = 4
		}
		out = append(out, span1699{p, a})
		p += a
	}
	return out
}

type cols1699 struct {
	g             protGeom
	files, proof  []*os.File
	sums          [][][32]byte
	helper, calls int64
}

func (c *cols1699) get(t *testing.T, col, j int) []byte {
	lo, hi := c.g.span(col, j)
	b := make([]byte, c.g.slice)
	if lo == hi {
		return b
	}
	n, e := c.files[col].ReadAt(b[:hi-lo], lo)
	if int64(n) != hi-lo || e != nil {
		t.Fatal("read", e)
	}
	var p [32]byte
	n, e = c.proof[col].ReadAt(p[:], int64(j*32))
	if n != 32 || e != nil || p != c.sums[col][j] || p != sha256.Sum256(b[:hi-lo]) {
		t.Fatal("proof", e)
	}
	c.helper += hi - lo + 32
	c.calls += 2
	return b
}
func makeCols1699(t *testing.T, pack []byte, g protGeom, groups []span1699) (*cols1699, func()) {
	c := &cols1699{g: g, sums: make([][][32]byte, 20)}
	dir := t.TempDir()
	for j := range 20 {
		f, e := os.Create(filepath.Join(dir, fmt.Sprintf("d%d", j)))
		if e != nil {
			t.Fatal(e)
		}
		p, e := os.Create(filepath.Join(dir, fmt.Sprintf("p%d", j)))
		if e != nil {
			t.Fatal(e)
		}
		c.files = append(c.files, f)
		c.proof = append(c.proof, p)
	}
	for _, group := range groups {
		a := group.a
		data := make([][]byte, 16*a)
		for j := range 16 {
			for q := range a {
				lo, hi := g.span(j, group.first+q)
				b := make([]byte, g.slice)
				if hi > lo {
					from := int64(j)*g.colLen() + lo
					copy(b, pack[from:from+hi-lo])
				}
				data[j*a+q] = b
			}
		}
		var parity [][]byte
		if a == 1 {
			parity = make([][]byte, 4)
			for r := range 4 {
				p := make([]byte, g.slice)
				for j := range 16 {
					protMulAdd(p, data[j], protCoef(16, r+16, j))
				}
				parity[r] = p
			}
		} else {
			h := vectorH1699(a)
			hp, hd := make([][]byte, 4*a), make([][]byte, 4*a)
			for i := range h {
				hp[i] = h[i][16*a:]
				hd[i] = h[i][:16*a]
			}
			inv := inverse1699(hp)
			if inv == nil {
				t.Fatal("inverse")
			}
			parity = apply1699(inv, apply1699(hd, data, int(g.slice)), int(g.slice))
		}
		for i, b := range append(data, parity...) {
			j, q := i/a, i%a
			lo, hi := g.span(j, group.first+q)
			if lo == hi {
				continue
			}
			p := b[:hi-lo]
			digest := sha256.Sum256(p)
			if n, e := c.files[j].Write(p); int64(n) != hi-lo || e != nil {
				t.Fatal("write", e)
			}
			if n, e := c.proof[j].Write(digest[:]); n != 32 || e != nil {
				t.Fatal("proof write", e)
			}
			c.sums[j] = append(c.sums[j], digest)
		}
	}
	var physical int64
	for j := range 20 {
		st, e := c.files[j].Stat()
		if e != nil || st.Size() != g.colBytes(j) {
			t.Fatal("physical column size", j, e)
		}
		physical += st.Size()
		ps, e := c.proof[j].Stat()
		if e != nil || ps.Size() != int64(g.slices(j)*32) {
			t.Fatal("proof geometry", j, e)
		}
	}
	if physical != g.size+4*g.colLen() {
		t.Fatal("equal exact native payload")
	}
	close := func() {
		for j := range 20 {
			c.files[j].Close()
			c.proof[j].Close()
		}
		if e := os.RemoveAll(dir); e != nil {
			t.Fatal(e)
		}
	}
	return c, close
}
func (c *cols1699) repair(t *testing.T, group span1699, lost int, target []int) map[int][]byte {
	a := group.a
	out := map[int][]byte{}
	if a == 1 {
		use := []int{}
		for j := range 20 {
			if j != lost && len(use) < 16 {
				use = append(use, j)
			}
		}
		inv, e := protDecoder(16, use)
		if e != nil {
			t.Fatal(e)
		}
		b := make([]byte, c.g.slice)
		for i, j := range use {
			protMulAdd(b, c.get(t, j, group.first), inv[lost][i])
		}
		out[0] = b
		return out
	}
	h := vectorH1699(a)
	stride := 1
	if a == 16 && (lost%8)/4 == 1 {
		stride = 4
	}
	x := lost % 4
	helpers := map[int][]byte{}
	for _, j := range target {
		if _, ok := out[j]; ok {
			continue
		}
		anchor := j + (x-j/stride%4)*stride
		targets := []int{}
		for d := range 4 {
			targets = append(targets, anchor+(d-x)*stride)
		}
		mat, rhs := make([][]byte, 4), make([][]byte, 4)
		for r := range 4 {
			row := h[4*anchor+r]
			mat[r] = make([]byte, 4)
			rhs[r] = make([]byte, c.g.slice)
			for q, j := range targets {
				mat[r][q] = row[lost*a+j]
			}
			for i, coef := range row {
				if coef == 0 || i/a == lost {
					continue
				}
				b := helpers[i]
				if b == nil {
					b = c.get(t, i/a, group.first+i%a)
					helpers[i] = b
				}
				protMulAdd(rhs[r], b, coef)
			}
		}
		inv := inverse1699(mat)
		if inv == nil {
			t.Fatal("partial inverse")
		}
		data := apply1699(inv, rhs, int(c.g.slice))
		for q, j := range targets {
			out[j] = data[q]
		}
	}
	return out
}
func TestBacklogNativeVectorScalarTail1699(t *testing.T) {
	for _, family := range []string{"source", "elf"} {
		for _, size := range []int{1 << 20, 4 << 20, 8 << 20} {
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
			if len(body) < size {
				t.Fatal("real source too small")
			}
			_, e = s.PutObject("fixture", "body", body[:size], "", nil)
			if e != nil {
				t.Fatal(e)
			}
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			if e != nil {
				t.Fatal(e)
			}
			opt := defaultCompactOptions()
			opt.TargetBytes = 16 << 20
			opt.MinBytes = 4 << 10
			opt.PackSmall = true
			_, e = s.compactLive(rr.liveSet(), opt)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			var pack []byte
			if e = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if d.IsDir() || filepath.Ext(p) != ".pack" {
					return nil
				}
				st, e := d.Info()
				if e != nil {
					return e
				}
				if st.Size() > int64(len(pack)) {
					_, _, e = verifyPackFile(p)
					if e != nil {
						return e
					}
					pack, e = os.ReadFile(p)
				}
				return e
			}); e != nil {
				t.Fatal(e)
			}
			if len(pack) < packFixedBytes {
				t.Fatal("native pack absent")
			}
			g := protGeom{k: 16, m: 4, slice: 16 << 10, size: int64(len(pack))}
			if !g.valid() {
				t.Fatal("native geometry")
			}
			for _, mode := range []string{"scalar", "alpha4", "adaptive"} {
				groups := blocks1699(g, mode)
				t0 := time.Now()
				c, close := makeCols1699(t, pack, g, groups)
				enc := time.Since(t0)
				var widths [17]int
				for _, b := range groups {
					widths[b.a]++
				}
				for _, full := range []bool{false, true} {
					c.helper, c.calls = 0, 0
					start := time.Now()
					cases := 0
					for _, lost := range []int{0, 4, 8, 15} {
						for _, group := range groups {
							var need []int
							for j := range group.a {
								lo, hi := g.span(lost, group.first+j)
								if hi > lo {
									need = append(need, j)
								}
							}
							if len(need) == 0 {
								continue
							}
							if !full {
								need = need[(lost+group.first)%len(need):][:1]
							}
							data := c.repair(t, group, lost, need)
							for _, j := range need {
								lo, hi := g.span(lost, group.first+j)
								from := int64(lost)*g.colLen() + lo
								if !bytes.Equal(data[j][:hi-lo], pack[from:from+hi-lo]) || sha256.Sum256(data[j][:hi-lo]) != c.sums[lost][group.first+j] {
									t.Fatal("exact reconstruction", mode, lost, j)
								}
								cases++
							}
						}
					}
					t.Logf("tail1699 family=%s source=%d pack=%d col=%d parity=%d mode=%s scalar_groups=%d alpha4_groups=%d alpha16_groups=%d full=%v cases=%d helper=%d calls=%d encode_ns=%d repair_ns=%d", family, size, len(pack), g.colLen(), 4*g.colLen(), mode, widths[1], widths[4], widths[16], full, cases, c.helper, c.calls, enc.Nanoseconds(), time.Since(start).Nanoseconds())
				}
				close()
			}
		}
	}
}
