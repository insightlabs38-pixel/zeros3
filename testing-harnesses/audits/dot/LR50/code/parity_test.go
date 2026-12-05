package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

const pblock = packParityBlock

func parityFixtureDir() string { return os.Getenv("LR50_FIXTURES") }
func readFixture(t testing.TB, name string) []byte {
	t.Helper()
	x, e := os.ReadFile(filepath.Join(parityFixtureDir(), name))
	if e != nil {
		t.Fatal(e)
	}
	return x
}
func digestBytes(x []byte) string { s := sha256.Sum256(x); return hex.EncodeToString(s[:]) }
func bodyID(x []byte) string      { return digestBytes(x[:max(0, len(x)-packFooterSize)]) }
func TestLR50MakeFixtures(t *testing.T) {
	if os.Getenv("LR50_BUILD_FIXTURES") != "yes" {
		t.Skip("fixture build only")
	}
	names := []string{"go1.25.0.tar.gz", "libarchive-3.8.1.tar.gz", "sqlite-3.50.4.tar.gz"}
	archiveDir := os.Getenv("LR50_ARCHIVES")
	for j, name := range names {
		t.Run(name, func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(archiveDir, name))
			if e != nil {
				t.Fatal(e)
			}
			s := &Store{root: t.TempDir()}
			if e := os.MkdirAll(tierTmpDir(s.root, tierHot), 0755); e != nil {
				t.Fatal(e)
			}
			b, e := s.newPackBuilder(tierHot, nil, len(a)/(64<<10)+1)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Abort()
			for off := 0; off < len(a); off += 64 << 10 {
				p := a[off:min(off+64<<10, len(a))]
				b.Add(sha256.Sum256(p), p)
			}
			path, entries, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			p := filepath.Join(parityFixtureDir(), fmt.Sprintf("auth%d.pack", j))
			if e = os.Rename(path, p); e != nil {
				t.Fatal(e)
			}
			r, e := makePackParity(p, p+".parity")
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("archive=%s archive_bytes=%d records=%d pack=%d parity=%d pack_id=%s full=%s", name, len(a), len(entries), r.PackBytes, r.SidecarBytes, r.PackID, r.PackSHA256)
		})
	}
}

type countedPack struct {
	data     []byte
	bad      []int
	calls, n int64
}

func (p *countedPack) ReadAt(dst []byte, off int64) (int, error) {
	p.calls++
	if off >= int64(len(p.data)) {
		return 0, io.EOF
	}
	n := copy(dst, p.data[off:])
	p.n += int64(n)
	for _, v := range p.bad {
		if int64(v) >= off && int64(v) < off+int64(n) {
			dst[int64(v)-off] ^= 0x40
		}
	}
	if n < len(dst) {
		return n, io.EOF
	}
	return n, nil
}

func TestLR50ExactWire(t *testing.T) {
	x := readFixture(t, "auth0.pack")
	sizes := []int{0, 1, 63, 64, 65, 127, 128, 129, pblock - 1, pblock, pblock + 1, pblock + 63, pblock + 64, pblock + 65, packParityStripe - 1, packParityStripe, packParityStripe + 1, packParityStripe + 63, packParityStripe + 64, packParityStripe + 65, len(x)}
	for _, size := range sizes {
		p := x[:size]
		var side bytes.Buffer
		r, e := encodePackParity(bytes.NewReader(p), int64(size), bodyID(p), &side)
		if e != nil || r.PackSHA256 != digestBytes(p) || r.SidecarBytes != int64(side.Len()) {
			t.Fatalf("size=%d result=%+v err=%v", size, r, e)
		}
		if _, err := encodePackParity(bytes.NewReader(p), int64(size), "different body", io.Discard); err == nil {
			t.Fatal("unmatched body accepted")
		}
		t.Logf("wire %d %d %s", size, side.Len(), digestBytes(side.Bytes()))
	}
	for i := 0; i < 3; i++ {
		name := fmt.Sprintf("auth%d.pack", i)
		x := readFixture(t, name)
		o := readFixture(t, name+".parity")
		var side bytes.Buffer
		if _, e := encodePackParity(bytes.NewReader(x), int64(len(x)), bodyID(x), &side); e != nil || !bytes.Equal(side.Bytes(), o) {
			t.Fatalf("full pack %s: %v", name, e)
		}
	}
}

func TestLR50Recover(t *testing.T) {
	x := readFixture(t, "auth0.pack")
	parity := readFixture(t, "auth0.pack.parity")
	cases := []struct {
		name string
		bad  []int
		cut  int
		fail bool
		side int
	}{
		{"healthy", nil, 0, false, 0}, {"first", []int{21}, 0, false, 0}, {"middle", []int{4*pblock + 17}, 0, false, 0},
		{"last", []int{7*pblock + 19}, 0, false, 0}, {"three-stripes", []int{15, packParityStripe + 33, 2*packParityStripe + 77}, 0, false, 0},
		{"footer-tail", nil, 47, false, 0}, {"same-stripe-double", []int{54, 2*pblock + 56}, 0, true, 0}, {"two-member-tail", nil, pblock + 19, true, 0},
		{"side-parity", nil, 0, true, lenPackParityHeader + packParityMembers*sha256.Size + 41}, {"side-seal", nil, 0, true, len(parity) - 1},
		{"bad-first-and-side", []int{17}, 0, true, lenPackParityHeader + packParityMembers*sha256.Size + 17},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := &countedPack{data: x[:len(x)-c.cut], bad: c.bad}
			a := parity
			if c.side != 0 {
				a = bytes.Clone(parity)
				a[c.side] ^= 1
			}
			var out bytes.Buffer
			r, e := recoverPackParity(p, int64(len(p.data)), bytes.NewReader(a), int64(len(a)), &out)
			if (e != nil) != c.fail {
				t.Fatalf("result=%+v err=%v", r, e)
			}
			if !c.fail {
				if !bytes.Equal(x, out.Bytes()) {
					t.Fatal("incorrect pack")
				}
				want := len(c.bad)
				if c.cut != 0 {
					want++
				}
				wantBytes, wantCalls := int64(len(p.data)), int64((len(x)+pblock-1)/pblock)
				if os.Getenv("LR50_BOUNDED") == "yes" {
					missing := append([]int(nil), c.bad...)
					if c.cut != 0 {
						missing = append(missing, len(p.data))
					}
					for _, v := range missing {
						start := v / packParityStripe * packParityStripe
						member := v / pblock * pblock
						end := min(start+packParityStripe, len(x))
						wantBytes += int64(end - start - min(pblock, len(x)-member))
						wantCalls += int64((end-start+pblock-1)/pblock - 1)
					}
				}
				if r.RestoredBlocks != want || r.PackSHA256 != digestBytes(x) || p.n != wantBytes || p.calls != wantCalls {
					t.Fatalf("unexpected recovery %+v reads=%d/%d", r, p.calls, p.n)
				}
			}
			t.Logf("restore %s %d %d %d %d %v", c.name, p.calls, p.n, out.Len(), r.RestoredBlocks, e)
		})
	}
}

func TestLR50Install(t *testing.T) {
	x := readFixture(t, "auth1.pack")
	par := readFixture(t, "auth1.pack.parity")
	root := t.TempDir()
	orig := filepath.Join(root, "broken.pack")
	side := filepath.Join(root, "side")
	out := filepath.Join(root, "fixed.pack")
	bad := bytes.Clone(x)
	bad[2*pblock+11] ^= 1
	for name, p := range map[string][]byte{orig: bad, side: par} {
		if e := os.WriteFile(name, p, 0600); e != nil {
			t.Fatal(e)
		}
	}
	r, e := restorePackParity(orig, side, out)
	if e != nil || r.RestoredBlocks != 1 || r.PackID != bodyID(x) {
		t.Fatalf("%+v %v", r, e)
	}
	q, e := os.ReadFile(out)
	if e != nil || !bytes.Equal(q, x) {
		t.Fatalf("wrong installed data: %v", e)
	}
	if _, e = restorePackParity(orig, side, out); e == nil {
		t.Fatal("overwrote installed pack")
	}
	par[len(par)-1] ^= 1
	if e = os.WriteFile(side, par, 0600); e != nil {
		t.Fatal(e)
	}
	refused := filepath.Join(root, "refused")
	if _, e = restorePackParity(orig, side, refused); e == nil {
		t.Fatal("accepted damaged sidecar")
	}
	if _, e = os.Stat(refused); !os.IsNotExist(e) {
		t.Fatalf("failed output was linked: %v", e)
	}
	list, e := filepath.Glob(filepath.Join(root, ".pack-parity-*"))
	if e != nil || len(list) != 0 {
		t.Fatalf("staging not cleaned: %v %v", list, e)
	}
}

func BenchmarkLR50(b *testing.B) {
	for _, i := range []int{0, 1, 2} {
		b.Run(fmt.Sprintf("auth%d", i), func(b *testing.B) {
			p := readFixture(b, fmt.Sprintf("auth%d.pack", i))
			side := readFixture(b, fmt.Sprintf("auth%d.pack.parity", i))
			body := bodyID(p)
			b.Run("encode", func(b *testing.B) {
				b.SetBytes(int64(len(p)))
				b.ReportAllocs()
				for j := 0; j < b.N; j++ {
					if _, e := encodePackParity(bytes.NewReader(p), int64(len(p)), body, io.Discard); e != nil {
						b.Fatal(e)
					}
				}
			})
			for _, k := range []struct {
				name string
				p    []int
			}{{"healthy", nil}, {"damaged", []int{3*pblock + 19}}, {"perstripe", []int{1, packParityStripe + 1, 2*packParityStripe + 1, 3*packParityStripe + 1}}} {
				b.Run(k.name, func(b *testing.B) {
					r := &countedPack{data: p, bad: k.p}
					b.SetBytes(int64(len(p)))
					b.ReportAllocs()
					for j := 0; j < b.N; j++ {
						if _, e := recoverPackParity(r, int64(len(p)), bytes.NewReader(side), int64(len(side)), io.Discard); e != nil {
							b.Fatal(e)
						}
					}
					b.ReportMetric(float64(r.n)/float64(b.N), "pack-B/op")
					b.ReportMetric(float64(r.calls)/float64(b.N), "pack-calls/op")
				})
			}
		})
	}
}
