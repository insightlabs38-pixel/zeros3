package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var coeff1691_4 = []byte{97, 200, 77, 217, 213, 39, 167, 183, 130, 87, 166, 164, 19, 231, 172, 246, 126, 243, 52, 91, 233, 145, 85, 9, 204, 237, 209, 60, 24, 194, 127, 112, 89, 16, 14, 210, 33, 11, 249, 226, 115, 64, 155, 255, 198, 221, 96, 205, 219, 95, 42, 84, 174, 132, 66, 232, 63, 82, 117, 1, 25, 102, 193, 161, 46, 187, 12, 235, 74, 185, 153, 218, 180, 154, 50, 197, 114, 196, 141, 245}
var coeff1691_16 = []byte{221, 220, 34, 201, 22, 94, 29, 241, 242, 137, 24, 134, 68, 50, 122, 92, 20, 204, 97, 67, 107, 247, 111, 70, 184, 118, 224, 86, 186, 138, 237, 40, 160, 19, 132, 48, 209, 203, 250, 18, 91, 117, 5, 147, 206, 181, 243, 212, 76, 195, 239, 115, 77, 38, 25, 33, 90, 11, 163, 153, 142, 189, 58, 228, 73, 233, 79, 128, 32, 31, 2, 194, 60, 139, 215, 35, 170, 227, 78, 175}

func inverse1691(a [][]byte) [][]byte {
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
func vectorH1691(a int) [][]byte {
	lam := coeff1691_4
	template := 4
	if a == 16 {
		lam = coeff1691_16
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
func apply1691(h [][]byte, data [][]byte, size int) [][]byte {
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

type files1691 struct {
	f             []*os.File
	proof         []*os.File
	hash          [][][32]byte
	a, size       int
	helper, calls int64
}

func (f *files1691) read(t *testing.T, col, group, j int) []byte {
	t.Helper()
	ret := make([]byte, f.size)
	idx := group*f.a + j
	n, e := f.f[col].ReadAt(ret, int64(idx*f.size))
	var digest [32]byte
	pn, pe := f.proof[col].ReadAt(digest[:], int64(idx*32))
	if n != len(ret) || e != nil || pn != 32 || pe != nil || digest != f.hash[col][idx] || sha256.Sum256(ret) != digest {
		t.Fatal("verified read", col, idx, e)
	}
	f.helper += int64(len(ret) + 32)
	f.calls += 2
	return ret
}
func TestBacklogNativeVectorRepair1691(t *testing.T) {
	const size = 16 << 10
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, family := range []string{"source", "elf"} {
		root := t.TempDir()
		s, e := OpenStore(root)
		ok(e)
		ok(s.CreateBucket("fixture"))
		path := "/tmp/zs-base203/zeros3.go"
		if family == "elf" {
			path = filepath.Join(os.Getenv("GOROOT"), "bin", "go")
			if os.Getenv("ZEROS3_1691_ELF") != "" {
				path = os.Getenv("ZEROS3_1691_ELF")
			}
		}
		body, e := os.ReadFile(path)
		ok(e)
		if len(body) > 12<<20 {
			body = body[:12<<20]
		}
		_, e = s.PutObject("fixture", "body", body, "", nil)
		ok(e)
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		ok(e)
		opt := defaultCompactOptions()
		opt.TargetBytes = 4 << 20
		opt.MinBytes = 32 << 10
		opt.PackSmall = true
		_, e = s.compactLive(rr.liveSet(), opt)
		ok(e)
		ok(s.Close())
		var pack []byte
		var packPath string
		ok(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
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
				packPath = p
				return e
			}
			return nil
		}))
		if len(pack) < 256<<10 {
			t.Fatalf("native pack too small: %d", len(pack))
		}
		for _, a := range []int{4, 16} {
			groups := (len(pack) + 16*a*size - 1) / (16 * a * size)
			padded := make([]byte, groups*16*a*size)
			copy(padded, pack)
			h := vectorH1691(a)
			hp := make([][]byte, 4*a)
			hd := make([][]byte, 4*a)
			for i := range h {
				hp[i] = h[i][16*a:]
				hd[i] = h[i][:16*a]
			}
			inv := inverse1691(hp)
			if inv == nil {
				t.Fatal("parity inverse")
			}
			for _, vector := range []bool{false, true, true, false} {
				files := files1691{a: a, size: size, hash: make([][][32]byte, 20)}
				dir := t.TempDir()
				for i := range 20 {
					f, e := os.Create(filepath.Join(dir, fmt.Sprint(i)))
					ok(e)
					files.f = append(files.f, f)
					pf, e := os.Create(filepath.Join(dir, fmt.Sprintf("proof-%d", i)))
					ok(e)
					files.proof = append(files.proof, pf)
				}
				t0 := time.Now()
				for g := range groups {
					data := make([][]byte, 16*a)
					for i := range 16 {
						for j := range a {
							off := (i*groups*a + g*a + j) * size
							data[i*a+j] = padded[off : off+size]
						}
					}
					var parity [][]byte
					if vector {
						parity = apply1691(inv, apply1691(hd, data, size), size)
					} else {
						parity = make([][]byte, 4*a)
						for r := range 4 {
							for j := range a {
								p := make([]byte, size)
								for i := range 16 {
									protMulAdd(p, data[i*a+j], protCoef(16, r+16, i))
								}
								parity[r*a+j] = p
							}
						}
					}
					for i, b := range append(data, parity...) {
						col := i / a
						n, e := files.f[col].Write(b)
						ok(e)
						if n != size {
							t.Fatal(io.ErrShortWrite)
						}
						d := sha256.Sum256(b)
						files.hash[col] = append(files.hash[col], d)
						pn, e := files.proof[col].Write(d[:])
						ok(e)
						if pn != 32 {
							t.Fatal(io.ErrShortWrite)
						}
					}
				}
				encode := time.Since(t0)
				// Exact native pack reconstruction from systematic columns before repair.
				sum := sha256.New()
				left := len(pack)
				for i := range 16 {
					for g := range groups {
						for j := range a {
							b := files.read(t, i, g, j)
							n := min(left, len(b))
							sum.Write(b[:n])
							left -= n
						}
					}
				}
				wantPack := sha256.Sum256(pack)
				if left != 0 || !bytes.Equal(sum.Sum(nil), wantPack[:]) {
					t.Fatal("pack hash")
				}
				for _, full := range []bool{false, true} {
					files.helper = 0
					files.calls = 0
					start := time.Now()
					var cases int
					for lost := range 16 {
						for g := range groups {
							if !full && g != 0 {
								continue
							}
							js := []int{(lost*7 + 1) % a}
							if full {
								js = make([]int, a)
								for i := range a {
									js[i] = i
								}
							}
							recovered := map[int][]byte{}
							for _, j := range js {
								if _, found := recovered[j]; found {
									continue
								}
								if vector {
									stage, x := 0, lost%4
									if a == 16 {
										stage = (lost % 8) / 4
									}
									stride := 1
									if stage == 1 {
										stride = 4
									}
									anchor := j + (x-j/stride%4)*stride
									targets := []int{}
									for digit := range 4 {
										targets = append(targets, anchor+(digit-x)*stride)
									}
									mat := make([][]byte, 4)
									rhs := make([][]byte, 4)
									helpers := map[int][]byte{}
									for r := range 4 {
										row := h[4*anchor+r]
										mat[r] = make([]byte, 4)
										rhs[r] = make([]byte, size)
										for k, z := range targets {
											mat[r][k] = row[lost*a+z]
										}
										for k, c := range row {
											if c == 0 || k/a == lost {
												continue
											}
											b := helpers[k]
											if b == nil {
												b = files.read(t, k/a, g, k%a)
												helpers[k] = b
											}
											protMulAdd(rhs[r], b, c)
										}
									}
									z := inverse1691(mat)
									if z == nil {
										t.Fatal("single-subset inverse")
									}
									vals := apply1691(z, rhs, size)
									for i, sub := range targets {
										recovered[sub] = vals[i]
									}
								} else {
									use := []int{}
									for i := range 20 {
										if i != lost && len(use) < 16 {
											use = append(use, i)
										}
									}
									z, e := protDecoder(16, use)
									ok(e)
									b := make([]byte, size)
									for q, i := range use {
										protMulAdd(b, files.read(t, i, g, j), z[lost][q])
									}
									recovered[j] = b
								}
							}
							for _, j := range js {
								off := (lost*groups*a + g*a + j) * size
								if !bytes.Equal(recovered[j], padded[off:off+size]) {
									t.Fatal("exact repair", lost, g, j)
								}
							}
							cases++
						}
					}
					t.Logf("vector1691 family=%s pack=%s bytes=%d alpha=%d padded=%d groups=%d vector=%v full=%v cases=%d helper=%d calls=%d encode_ns=%d repair_ns=%d", family, filepath.Base(packPath), len(pack), a, len(padded), groups, vector, full, cases, files.helper, files.calls, encode.Nanoseconds(), time.Since(start).Nanoseconds())
				}
				for _, f := range files.f {
					ok(f.Close())
				}
				for _, f := range files.proof {
					ok(f.Close())
				}
				ok(os.RemoveAll(dir))
			}
		}
	}
}
