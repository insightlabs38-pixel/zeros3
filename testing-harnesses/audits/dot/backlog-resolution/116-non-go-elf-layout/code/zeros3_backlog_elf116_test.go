package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type elf116unit struct {
	off, n int
	key    string
}
type elf116rep struct {
	data, meta []byte
	units      int
	covered    int
}

func elf116Make(t *testing.T, raw []byte, path, mode string) elf116rep {
	t.Helper()
	f, e := elf.NewFile(bytes.NewReader(raw))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var spans []elf116unit
	if mode == "sections" {
		for _, s := range f.Sections {
			if s.Type == elf.SHT_NOBITS || s.Size == 0 || s.Offset > uint64(len(raw)) || s.Size > uint64(len(raw))-s.Offset {
				continue
			}
			spans = append(spans, elf116unit{int(s.Offset), int(s.Size), s.Name})
		}
	} else {
		ts := f.Section(".text")
		if ts == nil || ts.Offset+ts.Size > uint64(len(raw)) {
			t.Fatal("text geometry")
		}
		add := func(lo, hi uint64, key string) {
			if lo < ts.Addr || hi <= lo || hi-ts.Addr > ts.Size {
				return
			}
			off := ts.Offset + lo - ts.Addr
			spans = append(spans, elf116unit{int(off), int(hi - lo), key})
		}
		syms, e := f.Symbols()
		if e == nil && mode == "units" {
			for _, s := range syms {
				if elf.ST_TYPE(s.Info) == elf.STT_FUNC && s.Size > 0 && s.Value <= ^uint64(0)-s.Size && s.Name != "" {
					add(s.Value, s.Value+s.Size, s.Name)
				}
			}
		}
		if len(spans) == 0 || mode == "fde" {
			fd, e := os.Open(path + ".fde")
			if e != nil {
				t.Fatal("readelf FDE corpus", e)
			}
			defer fd.Close()
			scan := bufio.NewScanner(fd)
			for scan.Scan() {
				a := strings.Split(scan.Text(), " pc=")
				if len(a) != 2 || !strings.Contains(a[0], " FDE ") {
					continue
				}
				v := strings.Split(a[1], "..")
				if len(v) != 2 {
					continue
				}
				lo, e1 := strconv.ParseUint(v[0], 16, 64)
				hi, e2 := strconv.ParseUint(strings.Fields(v[1])[0], 16, 64)
				if e1 != nil || e2 != nil || lo < ts.Addr || hi <= lo || hi-ts.Addr > ts.Size {
					continue
				}
				off := int(ts.Offset + lo - ts.Addr)
				n := int(hi - lo)
				key := fmt.Sprintf("%x", sha256.Sum256(raw[off:off+n]))
				add(lo, hi, key)
			}
			if e = scan.Err(); e != nil {
				t.Fatal(e)
			}
		}
	}
	sort.Slice(spans, func(i, j int) bool {
		a, b := spans[i], spans[j]
		if a.off != b.off {
			return a.off < b.off
		}
		if a.n != b.n {
			return a.n > b.n
		}
		return a.key < b.key
	})
	var disjoint, gaps []elf116unit
	pos := 0
	covered := 0
	for _, u := range spans {
		if u.off < pos {
			continue
		}
		if u.off > pos {
			gaps = append(gaps, elf116unit{off: pos, n: u.off - pos})
		}
		disjoint = append(disjoint, u)
		pos = u.off + u.n
		covered += u.n
	}
	if pos < len(raw) {
		gaps = append(gaps, elf116unit{off: pos, n: len(raw) - pos})
	}
	if len(disjoint) == 0 {
		t.Fatal("no disjoint units")
	}
	sort.SliceStable(disjoint, func(i, j int) bool { return disjoint[i].key < disjoint[j].key })
	units := len(disjoint)
	disjoint = append(disjoint, gaps...)
	meta := binary.AppendUvarint([]byte("EL116"), uint64(len(raw)))
	meta = binary.AppendUvarint(meta, uint64(len(disjoint)))
	var stream bytes.Buffer
	for _, u := range disjoint {
		meta = binary.AppendUvarint(meta, uint64(u.off))
		meta = binary.AppendUvarint(meta, uint64(u.n))
		stream.Write(raw[u.off : u.off+u.n])
	}
	r := elf116rep{stream.Bytes(), meta, units, covered}
	if !bytes.Equal(elf116Restore(t, r.data, r.meta), raw) {
		t.Fatal("layout roundtrip")
	}
	t.Logf("layout mode=%s file=%s units=%d covered=%d input=%d sidecar=%d stream_sha=%x", mode, filepath.Base(path), units, covered, len(raw), len(meta), sha256.Sum256(r.data))
	return r
}
func elf116Restore(t *testing.T, stream, meta []byte) []byte {
	t.Helper()
	if len(meta) < 5 || string(meta[:5]) != "EL116" {
		t.Fatal("recipe identity")
	}
	d := meta[5:]
	read := func() int {
		v, n := binary.Uvarint(d)
		if n <= 0 || v > uint64(len(stream)) {
			t.Fatal("recipe field")
		}
		d = d[n:]
		return int(v)
	}
	total, count := read(), read()
	if total != len(stream) {
		t.Fatal("recipe length")
	}
	out := make([]byte, total)
	var ranges []elf116unit
	pos := 0
	for i := 0; i < count; i++ {
		off, n := read(), read()
		if n == 0 || n > total-off || n > total-pos {
			t.Fatal("recipe range")
		}
		copy(out[off:off+n], stream[pos:pos+n])
		ranges = append(ranges, elf116unit{off: off, n: n})
		pos += n
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].off < ranges[j].off })
	end := 0
	for _, u := range ranges {
		if u.off != end {
			t.Fatal("recipe non-exact partition")
		}
		end += u.n
	}
	if len(d) != 0 || end != total || pos != total {
		t.Fatal("recipe coverage")
	}
	return out
}
func TestBacklogELF116(t *testing.T) {
	root := os.Getenv("ZEROS3_ELF116_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	pairs := [][2]string{{"rg-14.1.1", "rg-15.0.0"}, {"rg-15.0.0", "rg-15.1.0"}, {"zstd-1.5.5", "zstd-1.5.6"}, {"zstd-1.5.6", "zstd-1.5.7"}}
	for _, p := range pairs {
		t.Run(p[0]+"-"+p[1], func(t *testing.T) {
			pa, pb := filepath.Join(root, p[0]+".elf"), filepath.Join(root, p[1]+".elf")
			a, e := os.ReadFile(pa)
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(pb)
			if e != nil {
				t.Fatal(e)
			}
			raw := dex111delta(t, a, b)
			r, rc := dex111pack(t, s, []dex111item{{0, a}, {1, raw}}, "raw")
			if !bytes.Equal(dex111apply(t, r[0], r[1]), b) {
				t.Fatal("raw restore")
			}
			for _, mode := range []string{"sections", "units"} {
				ca, cb := elf116Make(t, a, pa, mode), elf116Make(t, b, pb, mode)
				d := dex111delta(t, ca.data, cb.data)
				r, cost := dex111pack(t, s, []dex111item{{0, ca.data}, {0, ca.meta}, {1, d}, {0, cb.meta}}, mode)
				if !bytes.Equal(elf116Restore(t, r[0], r[1]), a) || !bytes.Equal(elf116Restore(t, dex111apply(t, r[0], r[2]), r[3]), b) {
					t.Fatal("layout native exact restore")
				}
				t.Logf("pair=%s,%s mode=%s raw=%d layout=%d saving=%.6f", p[0], p[1], mode, rc, cost, float64(rc-cost)/float64(rc))
			}
		})
	}
}
