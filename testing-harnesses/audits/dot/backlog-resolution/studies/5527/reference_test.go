package main

import (
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"
)

func byteL25527(q, e []byte, most int64) (sum int64) {
	for len(q) >= vecLook && len(e) >= vecLook {
		var s0, s1, s2, s3 int32
		for n := 0; n < vecLook; n += 8 {
			p, r := (*[8]byte)(q[n:]), (*[8]byte)(e[n:])
			d0, d1, d2, d3 := int32(p[0])-int32(r[0]), int32(p[1])-int32(r[1]), int32(p[2])-int32(r[2]), int32(p[3])-int32(r[3])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
			d0, d1, d2, d3 = int32(p[4])-int32(r[4]), int32(p[5])-int32(r[5]), int32(p[6])-int32(r[6]), int32(p[7])-int32(r[7])
			s0, s1, s2, s3 = s0+d0*d0, s1+d1*d1, s2+d2*d2, s3+d3*d3
		}
		sum += int64(s0 + s1 + s2 + s3)
		if sum > most {
			return sum
		}
		q, e = q[vecLook:], e[vecLook:]
	}
	for i, x := range q {
		d := int32(x) - int32(e[i])
		sum += int64(d * d)
	}
	return
}
func byteDot5527(q, e []byte) (sum int64) {
	for len(q) >= vecLook && len(e) >= vecLook {
		var s0, s1, s2, s3 int32
		for n := 0; n < vecLook; n += 8 {
			p, r := (*[8]byte)(q[n:]), (*[8]byte)(e[n:])
			s0, s1, s2, s3 = s0+int32(p[0])*int32(r[0]), s1+int32(p[1])*int32(r[1]), s2+int32(p[2])*int32(r[2]), s3+int32(p[3])*int32(r[3])
			s0, s1, s2, s3 = s0+int32(p[4])*int32(r[4]), s1+int32(p[5])*int32(r[5]), s2+int32(p[6])*int32(r[6]), s3+int32(p[7])*int32(r[7])
		}
		sum += int64(s0 + s1 + s2 + s3)
		q, e = q[vecLook:], e[vecLook:]
	}
	for i, x := range q {
		sum += int64(x) * int64(e[i])
	}
	return
}
func probe5527(t *testing.T, q []byte) *VectorProbe {
	t.Helper()
	typ := TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: uint32(len(q))}
	v := make([]byte, 0, 4*len(q))
	for _, x := range q {
		v = binary.LittleEndian.AppendUint32(v, math.Float32bits(float32(x)))
	}
	p, e := NewVectorProbe(typ, VectorL2, v)
	if e != nil || len(p.n) != len(q) {
		t.Fatal("whole native probe", e)
	}
	for i, x := range q {
		if p.n[i] != int32(x) {
			t.Fatal("probe integer")
		}
	}
	binary.LittleEndian.PutUint32(v, math.Float32bits(.5))
	p2, e := NewVectorProbe(typ, VectorL2, v)
	if e != nil || p2.n != nil {
		t.Fatal("noninteger admitted", e)
	}
	return p
}
func independent5527(q, b []byte) (l, ip int64) {
	for i, x := range q {
		d := int64(x) - int64(b[i])
		l += d * d
		ip += int64(x) * int64(b[i])
	}
	return
}
func TestNativeByteQuery5527(t *testing.T) {
	read := func(p string) []byte {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	sb, sq := read("/tmp/zs-simd5501/base.bin"), read("/tmp/zs-simd5501/query.bin")
	if len(sb) != 4096*128 || len(sq) != 100*128 {
		t.Fatal("SIFT fixture")
	}
	f, e := os.Open("/tmp/zs-mnist5343/t10k-images-idx3-ubyte.gz")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	m, e := io.ReadAll(z)
	if e != nil || len(m) != 16+10000*784 || binary.BigEndian.Uint32(m) != 2051 {
		t.Fatal("MNIST", e)
	}
	r := rand.New(rand.NewPCG(5527, 1))
	for _, dim := range []int{1, 7, 15, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 784, 4096} {
		q, b := make([]byte, dim), make([]byte, dim)
		for i := range q {
			q[i] = byte(r.Uint64())
			b[i] = byte(r.Uint64())
		}
		for _, ext := range []bool{false, true} {
			if ext {
				for i := range q {
					q[i] = 255
					b[i] = 0
				}
			}
			p := probe5527(t, q)
			l, ip := independent5527(q, b)
			if vecL2Int(p.n, b, math.MaxInt64) != l || byteL25527(q, b, math.MaxInt64) != l || vecDotInt(p.n, b) != ip || byteDot5527(q, b) != ip {
				t.Fatal("extreme exact", dim)
			}
			for _, top := range []int64{0, l / 10, l / 2, l - 1, l} {
				if vecL2Int(p.n, b, top) != byteL25527(q, b, top) {
					t.Fatal("prefix exact", dim, top)
				}
			}
		}
	}
	for _, fam := range []struct {
		name    string
		base, q []byte
		dim     int
	}{{"SIFT", sb, sq, 128}, {"MNIST", m[16 : 16+1024*784], m[16+1024*784 : 16+1040*784], 784}} {
		var probes []*VectorProbe
		var thresholds [][3]int64
		var oldBytes, newBytes, wholeBytes int
		for at := 0; at < len(fam.q); at += fam.dim {
			q := fam.q[at : at+fam.dim]
			p := probe5527(t, q)
			probes = append(probes, p)
			oldBytes += 4 * cap(p.n)
			newBytes += len(q)
			wholeBytes += 8 * cap(p.q)
			var distances []int64
			for j := 0; j < len(fam.base); j += fam.dim {
				b := fam.base[j : j+fam.dim]
				l, ip := independent5527(q, b)
				if vecL2Int(p.n, b, math.MaxInt64) != l || byteL25527(q, b, math.MaxInt64) != l || vecDotInt(p.n, b) != ip || byteDot5527(q, b) != ip {
					t.Fatal(fam.name, at, j)
				}
				distances = append(distances, l)
			}
			slices.Sort(distances)
			thresholds = append(thresholds, [3]int64{distances[len(distances)/100], distances[len(distances)/10], distances[len(distances)/2]})
			for j := 0; j < len(fam.base); j += fam.dim {
				b := fam.base[j : j+fam.dim]
				for _, top := range thresholds[len(thresholds)-1] {
					if vecL2Int(p.n, b, top) != byteL25527(q, b, top) {
						t.Fatal("actual early exact", fam.name, at, j, top)
					}
				}
			}
		}
		t.Logf("family%s queries%d actual native probe retained integerBytes%d prospective bytes%d floatBytes%d", fam.name, len(probes), oldBytes, newBytes, wholeBytes)
		for _, metric := range []string{"full", "dot", "early1", "early10", "early50"} {
			var expected int64
			for rep := 0; rep < 4; rep++ {
				for pass := 0; pass < 2; pass++ {
					variant := (rep + pass) % 2
					st := time.Now()
					var sum int64
					for i, p := range probes {
						q := fam.q[i*fam.dim : (i+1)*fam.dim]
						top := int64(math.MaxInt64)
						switch metric {
						case "early1":
							top = thresholds[i][0]
						case "early10":
							top = thresholds[i][1]
						case "early50":
							top = thresholds[i][2]
						}
						for j := 0; j < len(fam.base); j += fam.dim {
							b := fam.base[j : j+fam.dim]
							if metric == "dot" {
								if variant == 0 {
									sum += vecDotInt(p.n, b)
								} else {
									sum += byteDot5527(q, b)
								}
							} else if variant == 0 {
								sum += vecL2Int(p.n, b, top)
							} else {
								sum += byteL25527(q, b, top)
							}
						}
					}
					if expected == 0 {
						expected = sum
					} else if expected != sum {
						t.Fatal("checksum")
					}
					fmt.Printf("family%s metric%s rep%d variant%d pairs%d checksum%d ns%d\n", fam.name, metric, rep, variant, len(probes)*len(fam.base)/fam.dim, sum, time.Since(st).Nanoseconds())
				}
			}
		}
	}
}
