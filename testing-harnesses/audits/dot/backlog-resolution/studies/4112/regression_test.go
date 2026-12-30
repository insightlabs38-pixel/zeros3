package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type rangeFile4112 struct {
	Path, SHA string
	Bytes     int64
}
type exception4112 struct {
	at    int
	value byte
}

func TestBacklogNativeFASTAWideRange4112(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m struct {
		RawFiles, NormalizedFiles []rangeFile4112
		Sources                   []struct{ Raw, Map rangeFile4112 }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4112/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	input := os.Getenv("ZS4112_INPUT")
	load := func(f rangeFile4112) []byte {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(input, f.Path))
		must(e)
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("source")
		}
		return b
	}
	files := map[string]rangeFile4112{}
	for _, f := range m.NormalizedFiles {
		files[f.Path] = f
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	type item struct {
		name       string
		raw        []byte
		core, side string
	}
	var items []item
	seen := map[string]bool{}
	put := func(path string, b []byte) {
		t.Helper()
		if seen[path] {
			return
		}
		seen[path] = true
		op := FileTreeOp{Op: "put", Path: path, Data: b}
		must(w.Apply(&op))
	}
	for _, q := range m.Sources {
		if !strings.Contains(q.Raw.Path, "softmasked") {
			continue
		}
		body := load(q.Raw)
		n := bytes.IndexByte(body, '\n')
		if n < 0 {
			t.Fatal("header")
		}
		p := bytes.ReplaceAll(body[n+1:], []byte{'\n'}, nil)
		p = bytes.ReplaceAll(p, []byte{'\r'}, nil)
		var mapv struct{ Core, Case string }
		must(json.Unmarshal(load(q.Map), &mapv))
		cp := "core/" + mapv.Core + ".fas"
		sp := "side/" + mapv.Case + ".case"
		c := load(files[cp])
		side := load(files[sp])
		name := "/raw-" + filepath.Base(q.Raw.Path)
		put(name, p)
		put("/"+strings.ReplaceAll(cp, "/", "-"), c)
		put("/"+strings.ReplaceAll(sp, "/", "-"), side)
		items = append(items, item{name, p, "/" + strings.ReplaceAll(cp, "/", "-"), "/" + strings.ReplaceAll(sp, "/", "-")})
	}
	if len(items) != 3 {
		t.Fatal("source inventory")
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	read := func(f *FileTreeFileReader, off, n int) []byte {
		t.Helper()
		b := make([]byte, n)
		k, e := f.ReadAt(b, int64(off))
		if k != n || e != nil && e != io.EOF {
			t.Fatal("native read", e, k, n)
		}
		return b
	}
	for _, it := range items {
		raw, e := rd.Open(it.name)
		must(e)
		core, e := rd.Open(it.core)
		must(e)
		side, e := rd.Open(it.side)
		must(e)
		head := read(core, 0, 15)
		if string(head[:5]) != "FAS1\x01" {
			t.Fatal("packed frame")
		}
		n, k := binary.Uvarint(head[5:])
		if k <= 0 || n != uint64(len(it.raw)) {
			t.Fatal("size")
		}
		start := 5 + k
		end := start + (int(n)+3)/4
		tail := read(core, end, int(core.Info.Size)-end)
		count, k := binary.Uvarint(tail)
		if k <= 0 || count > n {
			t.Fatal("exception count")
		}
		p := k
		at := 0
		exceptions := make([]exception4112, 0, int(count))
		for i := uint64(0); i < count; i++ {
			d, k := binary.Uvarint(tail[p:])
			if k <= 0 || d > n-uint64(at) {
				t.Fatal("exception delta")
			}
			p += k
			at += int(d)
			if p >= len(tail) || at >= int(n) {
				t.Fatal("exception extent")
			}
			exceptions = append(exceptions, exception4112{at, tail[p]})
			p++
		}
		if p != len(tail) {
			t.Fatal("exception tail")
		}
		rng := rand.New(rand.NewSource(4112))
		for _, sz := range []int{4096, 65536} {
			sz = min(sz, int(n))
			var rawNS, packedNS, wideNS time.Duration
			logical, calls := [2]int{}, [2]int{}
			const tries = 128
			for i := 0; i < tries; i++ {
				lo := rng.Intn(int(n) - sz + 1)
				if i == 0 {
					lo = 0
				}
				if i == 1 {
					lo = int(n) - sz
				}
				hi := lo + sz
				// Alternate order to reduce drift; both are actual warmed native reads.
				var got, wideGot, expected []byte
				direct := func() { a := time.Now(); expected = read(raw, lo, sz); rawNS += time.Since(a) }
				packed := func(wide bool) {
					a := time.Now()
					l, h := lo/4, (hi+3)/4
					bits := read(core, start+l, h-l)
					c0, c1 := lo/8, (hi+7)/8
					caseBits := read(side, c0, c1-c0)
					arm := 0
					if wide {
						arm = 1
					}
					logical[arm] += len(bits) + len(caseBits)
					calls[arm] += 2
					out := make([]byte, sz)
					if wide {
						wideNative4112(out, bits, caseBits, exceptions, lo, l, c0)
						wideGot = out
						wideNS += time.Since(a)
					} else {
						for j := range out {
							i := lo + j
							out[j] = "ACGT"[(bits[i/4-l]>>uint(6-2*(i%4)))&3]
						}
						for k := sort.Search(len(exceptions), func(k int) bool { return exceptions[k].at >= lo }); k < len(exceptions) && exceptions[k].at < hi; k++ {
							q := exceptions[k]
							out[q.at-lo] = q.value
						}
						for j := range out {
							i := lo + j
							if caseBits[i/8-c0]&(1<<uint(7-i%8)) != 0 {
								out[j] |= 32
							}
						}
						got = out
						packedNS += time.Since(a)
					}
				}
				switch i % 3 {
				case 0:
					direct()
					packed(false)
					packed(true)
				case 1:
					packed(false)
					packed(true)
					direct()
				case 2:
					packed(true)
					direct()
					packed(false)
				}

				if !bytes.Equal(got, expected) || !bytes.Equal(wideGot, expected) || !bytes.Equal(got, it.raw[lo:hi]) {
					t.Fatal("actual selected exact bytes", it.name, lo)
				}
			}
			t.Logf("actual %s range=%d samples=%d rawRead=%d packedAndCaseRead=%v selectedCalls=%v upfrontHeaderAndException=%d exceptions=%d rawNS=%d packedNS=%d wideNS=%d", it.name, sz, tries, sz*tries, logical, calls, len(head)+len(tail), len(exceptions), rawNS.Nanoseconds(), packedNS.Nanoseconds(), wideNS.Nanoseconds())
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}

var expand4112 [256]uint32
var cases4112 [256]uint64

func init() {
	for b := 0; b < 256; b++ {
		var v uint32
		var m uint64
		for j := 0; j < 4; j++ {
			v |= uint32("ACGT"[(b>>uint(6-2*j))&3]) << uint(8*j)
		}
		for j := 0; j < 8; j++ {
			if b&(1<<uint(7-j)) != 0 {
				m |= uint64(32) << uint(8*j)
			}
		}
		expand4112[b] = v
		cases4112[b] = m
	}
}
func wideNative4112(dst, packed, caseBits []byte, ex []exception4112, lo, packBase, caseBase int) {
	i, j := lo, 0
	for j < len(dst) && i%4 != 0 {
		dst[j] = "ACGT"[(packed[i/4-packBase]>>uint(6-2*(i%4)))&3]
		i++
		j++
	}
	for len(dst)-j >= 4 {
		binary.LittleEndian.PutUint32(dst[j:j+4], expand4112[packed[i/4-packBase]])
		i += 4
		j += 4
	}
	for j < len(dst) {
		dst[j] = "ACGT"[(packed[i/4-packBase]>>uint(6-2*(i%4)))&3]
		i++
		j++
	}
	for k := sort.Search(len(ex), func(k int) bool { return ex[k].at >= lo }); k < len(ex) && ex[k].at < lo+len(dst); k++ {
		dst[ex[k].at-lo] = ex[k].value
	}
	i, j = lo, 0
	for j < len(dst) && i%8 != 0 {
		if caseBits[i/8-caseBase]&(1<<uint(7-i%8)) != 0 {
			dst[j] |= 32
		}
		i++
		j++
	}
	for len(dst)-j >= 8 {
		m := cases4112[caseBits[i/8-caseBase]]
		if m != 0 {
			binary.LittleEndian.PutUint64(dst[j:j+8], binary.LittleEndian.Uint64(dst[j:j+8])|m)
		}
		i += 8
		j += 8
	}
	for j < len(dst) {
		if caseBits[i/8-caseBase]&(1<<uint(7-i%8)) != 0 {
			dst[j] |= 32
		}
		i++
		j++
	}
}
