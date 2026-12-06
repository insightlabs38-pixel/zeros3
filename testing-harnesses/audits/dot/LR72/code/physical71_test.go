package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

type physical71 struct {
	a        asset116
	meta     []byte
	ids      [][32]byte
	sz       []int
	manifest [32]byte
	rva      [3]int
	layoutB  int
}
type packSet71 struct {
	list []blob67
	seen map[[32]byte]bool
}

func (p *packSet71) add(b []byte) [32]byte {
	h := sha256.Sum256(b)
	if p.seen == nil {
		p.seen = map[[32]byte]bool{}
	}
	if !p.seen[h] {
		p.list = append(p.list, blob67{key: h, data: bytes.Clone(b)})
		p.seen[h] = true
	}
	return h
}
func packedBytes71(p physical71) []byte {
	b := []byte("RVA71")
	b = append(b, sha71Bytes(p.a.buf)...)
	b = binary.AppendUvarint(b, uint64(len(p.meta)))
	b = append(b, p.meta...)
	b = binary.AppendUvarint(b, uint64(len(p.ids)))
	for i, h := range p.ids {
		b = append(b, h[:]...)
		b = binary.AppendUvarint(b, uint64(p.sz[i]))
	}
	return b
}
func sha71Bytes(p []byte) []byte { x := sha256.Sum256(p); return x[:] }
func parsePhys71(t testing.TB, b []byte) ([32]byte, []byte, [][32]byte, []int) {
	t.Helper()
	var h [32]byte
	if len(b) < 37 || !bytes.HasPrefix(b, []byte("RVA71")) {
		t.Fatal("manifest")
	}
	copy(h[:], b[5:37])
	b = b[37:]
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b)-k) {
		t.Fatal("meta extent")
	}
	b = b[k:]
	meta := b[:n]
	b = b[n:]
	n, k = binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b)-k)/33 {
		t.Fatal("manifest refs")
	}
	b = b[k:]
	ids := make([][32]byte, n)
	sizes := make([]int, n)
	for i := range ids {
		if len(b) < 33 {
			t.Fatal("manifest component")
		}
		copy(ids[i][:], b[:32])
		b = b[32:]
		z, c := binary.Uvarint(b)
		if c <= 0 || z == 0 || z > 1<<20 {
			t.Fatal("manifest size")
		}
		sizes[i] = int(z)
		b = b[c:]
	}
	if len(b) != 0 {
		t.Fatal("manifest tail")
	}
	return h, meta, ids, sizes
}
func read71(t testing.TB, p file67, r *replay67, h [32]byte) []byte {
	t.Helper()
	e, ok := p.ix[h]
	if !ok {
		t.Fatal("unaddressable pack receipt")
	}
	b, x := r.get(at67{sha: h, n: int(e.logical), whole: true})
	if x != nil {
		t.Fatal(x)
	}
	return b
}
func stored71(t testing.TB, f *os.File) int64 {
	t.Helper()
	x, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	q, ok := x.Sys().(*syscall.Stat_t)
	if !ok {
		return -1
	}
	return q.Blocks * 512
}
func keep71(b packSet71, p physical71) []blob67 {
	m := map[[32]byte]bool{p.manifest: true}
	for _, k := range p.ids {
		m[k] = true
	}
	var out []blob67
	for _, x := range b.list {
		if m[x.key] {
			out = append(out, x)
		}
	}
	return out
}
func checkPhys71(t testing.TB, p file67, x physical71) (int64, int64) {
	t.Helper()
	r := replay67{p: p}
	h, meta, ids, sizes := parsePhys71(t, read71(t, p, &r, x.manifest))
	var ch [][]byte
	for i, k := range ids {
		b := read71(t, p, &r, k)
		if len(b) != sizes[i] {
			t.Fatal("pack component size")
		}
		ch = append(ch, b)
	}
	out, e := repCLDecode(meta, ch)
	if e != nil || sha256.Sum256(out) != h || !bytes.Equal(out, x.a.buf) {
		t.Fatal(x.a.name, "whole physical receipt", e)
	}
	return r.bytes, r.reads
}
func pointsPhys71(t testing.TB, p file67, x physical71) (int64, int64, int64) {
	t.Helper()
	h, _, k, n := parsePhys71(t, read71(t, p, &replay67{p: p}, x.manifest))
	if h != sha256.Sum256(x.a.buf) {
		t.Fatal("manifest identity")
	}
	var all []int64
	var cc int64
	samples := min(96, len(k))
	if samples == 0 {
		t.Fatal("zero parts")
	}
	for i := 0; i < samples; i++ {
		j := i * len(k) / samples
		r := replay67{p: p}
		b := read71(t, p, &r, k[j])
		if len(b) != n[j] || sha256.Sum256(b) != k[j] {
			t.Fatal("point content")
		}
		all = append(all, r.bytes)
		cc = max(cc, r.reads)
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	return int64(samples), all[(samples*95+99)/100-1], cc
}

var physicalVers71 = regexp.MustCompile(`^(.*)-(\d+)\.(\d+)\.(\d+)\.dll$`)

func TestLR71Physical(t *testing.T) {
	family := map[string][]asset116{}
	for _, x := range assets116(t) {
		m := physicalVers71.FindStringSubmatch(x.name)
		if m == nil {
			continue
		}
		if k := os.Getenv("LR71_ARCHIVE_FILTER"); k != "" && !strings.Contains(m[1], k) {
			continue
		}
		family[m[1]] = append(family[m[1]], x)
	}
	ks := make([]string, 0, len(family))
	for k := range family {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	fmt.Println("PHYS\tfamily\tversions\tstored_B\tdisk_B\tsurvivor_B\tsurvivor_disk_B\tfull_fetch_B\tfull_reads\tpoints\tp95_bytes\tmax_reads\trecords\tnewest_components\tlayout_B\tpredicted\tnull\tcorrected\tCLR_tag")
	fmt.Println("PHYS_ASSET\tname\tmeta_B\tcomp_B\tcomponents\tlayout_B\tpredicted\tnull\tcorrected\tsource_sha")
	for _, k := range ks {
		set := family[k]
		if len(set) < 2 {
			continue
		}
		sort.Slice(set, func(i, j int) bool {
			a, b := physicalVers71.FindStringSubmatch(set[i].name), physicalVers71.FindStringSubmatch(set[j].name)
			for h := 2; h < 5; h++ {
				x, _ := strconv.Atoi(a[h])
				y, _ := strconv.Atoi(b[h])
				if x != y {
					return x < y
				}
			}
			return set[i].name < set[j].name
		})
		var ps packSet71
		var states []physical71
		sumL, pd, nu, co := 0, 0, 0, 0
		for _, x := range set {
			p := physical71{a: x}
			collect := func(b []byte) error { p.ids = append(p.ids, ps.add(b)); p.sz = append(p.sz, len(b)); return nil }
			r, e := repCLEncodeAt(x.f, bytes.NewReader(x.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
				Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) {
					if os.Getenv("LR71_FIXED") != "" {
						if len(s) == 0 || s[len(s)-1].End <= 0 {
							return nil, fmt.Errorf("physical geometry")
						}
						end := s[len(s)-1].End
						var cuts []int
						for j := 4096; j < end; j += 4096 {
							cuts = append(cuts, j)
						}
						return append(cuts, end), nil
					}
					return repMCUnitCutAt(r, s, 4096)
				}, Emit: collect})
			if e != nil {
				t.Fatal(x.name, e)
			}
			p.meta = r.Meta
			p.layoutB = r.Stats.StreamLen[repCLStL]
			p.rva = r.Stats.RVA
			p.manifest = ps.add(packedBytes71(p))
			states = append(states, p)
			q := 0
			for _, n := range p.sz {
				q += n
			}
			sumL += p.layoutB
			pd += p.rva[0]
			nu += p.rva[1]
			co += p.rva[2]
			fmt.Printf("PHYS_ASSET\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", x.name, len(p.meta), q, len(p.ids), p.layoutB, p.rva[0], p.rva[1], p.rva[2], sha256.Sum256(x.buf))
		}
		pack := openPack67(t, ps.list)
		var all, ar int64
		for _, p := range states {
			b, r := checkPhys71(t, pack, p)
			all += b
			ar += r
		}
		x := states[len(states)-1]
		ps1 := openPack67(t, keep71(ps, x))
		checkPhys71(t, ps1, x)
		n, p95, rr := pointsPhys71(t, pack, x)
		fmt.Printf("PHYS\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n", k, len(set), pack.size, stored71(t, pack.f), ps1.size, stored71(t, ps1.f), all, ar, n, p95, rr, len(ps.list), len(x.ids), sumL, pd, nu, co, repCLrepMagic)
		pack.close()
		ps1.close()
	}
}
