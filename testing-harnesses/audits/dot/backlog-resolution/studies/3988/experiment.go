package main

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type file struct {
	name string
	body []byte
}
type version struct {
	Name, SHA, Manifest                     string
	Files, References, Unique, LogicalBytes int
}
type span struct {
	Mask uint64
	Size int
}
type catResult struct {
	Name                                                                                                                              string
	Versions                                                                                                                          []version
	GlobalUnique, GlobalBytes, AdjacentOnlyBytes, ReappearingChunks, ReappearingBytes, ExactCategories, RunCategories, HullCategories int
	HullExtraByVersion                                                                                                                []int
	Parents                                                                                                                           [][]int
	GraphParentBytes, GraphFallbackExistingBytes, MaxParentEntries, MaxGlobalEarlierEntries                                           int
	ParentEntries, GlobalEarlierEntries, GraphMissExistingByVersion                                                                   []int
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func sha(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func readZip(f *zip.File) []byte {
	r, e := f.Open()
	must(e)
	defer r.Close()
	b, e := io.ReadAll(r)
	must(e)
	return b
}
func wheel(path string) ([]file, string) {
	z, e := zip.OpenReader(path)
	must(e)
	defer z.Close()
	var rec map[string][]string
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, ".dist-info/RECORD") {
			r := csv.NewReader(strings.NewReader(string(readZip(f))))
			rows, e := r.ReadAll()
			must(e)
			rec = map[string][]string{}
			for _, x := range rows {
				if len(x) != 3 {
					panic("record")
				}
				rec[x[0]] = x
			}
		}
	}
	if rec == nil {
		panic("no RECORD")
	}
	var out []file
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "sqlalchemy/") || !strings.HasSuffix(f.Name, ".py") {
			continue
		}
		b := readZip(f)
		r := rec[f.Name]
		if len(r) != 3 || !strings.HasPrefix(r[1], "sha256=") {
			panic("unverified Python source")
		}
		sum := sha256.Sum256(b)
		n, e := strconv.Atoi(r[2])
		must(e)
		if n != len(b) || base64.RawURLEncoding.EncodeToString(sum[:]) != strings.TrimPrefix(r[1], "sha256=") {
			panic("RECORD mismatch")
		}
		out = append(out, file{f.Name, b})
	}
	if len(out) == 0 {
		panic("empty source selection")
	}
	raw, e := os.ReadFile(path)
	must(e)
	return out, sha(raw)
}
func study(name string, versions []string, load func(string) ([]file, string)) catResult {
	if len(versions) > 63 {
		panic("reference bound")
	}
	out := catResult{Name: name, HullExtraByVersion: make([]int, len(versions)), ParentEntries: make([]int, len(versions)), GlobalEarlierEntries: make([]int, len(versions)), GraphMissExistingByVersion: make([]int, len(versions))}
	parents := make([][]int, len(versions))
	for i := 1; i < len(versions); i++ {
		parents[i] = []int{i - 1}
	}
	switch name {
	case "SQLAlchemy-real-interleaved-release-series", "SQLAlchemy-hybrid-series-adjacent":
		latest := map[string]int{}
		for i, v := range versions {
			parts := strings.Split(filepath.Base(v), "-")
			if len(parts) < 2 {
				panic("wheel version")
			}
			fields := strings.Split(parts[1], ".")
			if len(fields) < 2 {
				panic("version fields")
			}
			line := fields[0] + "." + fields[1]
			parents[i] = nil
			if j, ok := latest[line]; ok {
				parents[i] = []int{j}
			}
			if name == "SQLAlchemy-hybrid-series-adjacent" && i > 0 && (len(parents[i]) == 0 || parents[i][0] != i-1) {
				parents[i] = append(parents[i], i-1)
			}
			latest[line] = i
		}
	case "SQLAlchemy-controlled-revert-and-interleave":
		parents = [][]int{nil, {0}, {1}, {2}, {3}, {3}, {4}, {6}, {6}, {7, 8}}
	case "SQLite-controlled-revert-and-interleave":
		parents = [][]int{nil, {0}, {1}, {1}, {2, 3}, {0}}
	}
	out.Parents = parents
	for i, ps := range parents {
		for _, j := range ps {
			if j >= i || j < 0 {
				panic("parent order")
			}
		}
	}

	chunks := map[[32]byte]span{}
	for i, p := range versions {
		files, identity := load(p)
		sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
		v := version{Name: filepath.Base(p), SHA: identity, Files: len(files)}
		seen := map[[32]byte]bool{}
		manifest := sha256.New()
		for _, f := range files {
			fmt.Fprintf(manifest, "%s %d %s\n", f.name, len(f.body), sha(f.body))
			v.LogicalBytes += len(f.body)
			b := f.body
			for len(b) > 0 {
				n := findCDCBoundary(b)
				if n <= 0 || n > len(b) {
					panic("boundary")
				}
				h := sha256.Sum256(b[:n])
				old := chunks[h]
				if old.Mask != 0 && old.Size != n {
					panic("digest size")
				}
				old.Mask |= uint64(1) << i
				old.Size = n
				chunks[h] = old
				seen[h] = true
				v.References++
				b = b[n:]
			}
		}
		v.Unique = len(seen)
		v.Manifest = fmt.Sprintf("%x", manifest.Sum(nil))
		out.Versions = append(out.Versions, v)
	}
	exact, runs, hulls := map[uint64]bool{}, map[uint64]bool{}, map[uint64]bool{}
	for _, c := range chunks {
		out.GlobalUnique++
		out.GlobalBytes += c.Size
		for i, ps := range parents {
			var pMask uint64
			for _, j := range ps {
				pMask |= uint64(1) << j
			}
			prior := c.Mask&((uint64(1)<<i)-1) != 0
			fromParent := c.Mask&pMask != 0
			if prior {
				out.GlobalEarlierEntries[i]++
			}
			if fromParent {
				out.ParentEntries[i]++
			}
			if c.Mask&(uint64(1)<<i) != 0 && !fromParent {
				out.GraphParentBytes += c.Size
				if prior {
					out.GraphFallbackExistingBytes += c.Size
					out.GraphMissExistingByVersion[i] += c.Size
				}
			}
		}

		exact[c.Mask] = true
		lo := bits.TrailingZeros64(c.Mask)
		hi := bits.Len64(c.Mask) - 1
		hull := ((uint64(1) << (hi - lo + 1)) - 1) << lo
		hulls[hull] = true
		var r uint64
		count := 0
		for i := lo; i <= hi; i++ {
			b := uint64(1) << i
			if c.Mask&b != 0 {
				r |= b
			} else {
				if r != 0 {
					runs[r] = true
					count++
					r = 0
				}
				out.HullExtraByVersion[i] += c.Size
			}
		}
		if r != 0 {
			runs[r] = true
			count++
		}
		out.AdjacentOnlyBytes += count * c.Size
		if count > 1 {
			out.ReappearingChunks++
			out.ReappearingBytes += c.Size
		}
	}
	for i := range parents {
		out.MaxParentEntries = max(out.MaxParentEntries, out.ParentEntries[i])
		out.MaxGlobalEarlierEntries = max(out.MaxGlobalEarlierEntries, out.GlobalEarlierEntries[i])
	}
	if out.GraphParentBytes-out.GlobalBytes != out.GraphFallbackExistingBytes {
		panic("graph fallback accounting")
	}
	if strings.Contains(name, "chronological") || strings.Contains(name, "actual-revisions") {
		if out.GraphParentBytes != out.AdjacentOnlyBytes {
			panic("chain control")
		}
	}
	out.ExactCategories = len(exact)
	out.RunCategories = len(runs)
	out.HullCategories = len(hulls)
	return out
}
func main() {
	if len(os.Args) != 2 {
		panic("wheel dir")
	}
	var vendor []struct{ File, SHA256 string }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3975/out/vendor.json")
	must(e)
	must(json.Unmarshal(b, &vendor))
	var paths []string
	expected := map[string]string{}
	for _, x := range vendor {
		p := filepath.Join(os.Args[1], x.File)
		paths = append(paths, p)
		expected[p] = x.SHA256
	}
	if len(paths) != 15 {
		panic("actual release count")
	}
	load := func(p string) ([]file, string) {
		f, h := wheel(p)
		if h != expected[p] {
			panic("vendor SHA")
		}
		return f, h
	}
	out := classStudy(paths, load)
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	must(enc.Encode(out))
}

type bitmapResult struct {
	Roots, Names, Memberships, FullSortedListBytes, GlobalDictionaryBytes, RawRootBitmapBytes, ZlibRootBitmapBytes, ParentXORZlibBytes, HybridSelectedEncodingBytes, AllHoldSubsets, ExactComparedNames, GroupUnionByteCost, GroupedRoots int
	UnionDigest                                                                                                                                                                                                                           string
}

func bitmapStudy(paths []string, load func(string) ([]file, string)) bitmapResult {
	c := map[[32]byte]span{}
	for i, p := range paths {
		fs, _ := load(p)
		for _, f := range fs {
			for b := f.body; len(b) > 0; {
				n := findCDCBoundary(b)
				if n <= 0 || n > len(b) {
					panic("boundary")
				}
				h := sha256.Sum256(b[:n])
				v := c[h]
				if v.Mask != 0 && v.Size != n {
					panic("length")
				}
				v.Mask |= uint64(1) << i
				v.Size = n
				c[h] = v
				b = b[n:]
			}
		}
	}
	names := make([][32]byte, 0, len(c))
	for h := range c {
		names = append(names, h)
	}
	sort.Slice(names, func(i, j int) bool { return bytes.Compare(names[i][:], names[j][:]) < 0 })
	out := bitmapResult{Roots: len(paths), Names: len(names), GlobalDictionaryBytes: 36 * len(names)}
	nbytes := (len(names) + 7) / 8
	bm := make([][]byte, len(paths))
	for i := range bm {
		bm[i] = make([]byte, nbytes)
	}
	for j, h := range names {
		v := c[h]
		for i := range bm {
			if v.Mask&(uint64(1)<<i) != 0 {
				bm[i][j/8] |= 1 << uint(j%8)
				out.Memberships++
			}
		}
	}
	out.FullSortedListBytes = out.Memberships * 36
	encode := func(b []byte) int {
		var x bytes.Buffer
		w := zlib.NewWriter(&x)
		_, e := w.Write(b)
		must(e)
		must(w.Close())
		r, e := zlib.NewReader(bytes.NewReader(x.Bytes()))
		must(e)
		actual, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		if !bytes.Equal(actual, b) {
			panic("encoded roundtrip")
		}
		return x.Len()
	}
	for i, b := range bm {
		out.RawRootBitmapBytes += len(b)
		plain := encode(b)
		out.ZlibRootBitmapBytes += plain
		best := plain + 1
		if i > 0 {
			delta := make([]byte, len(b))
			for j := range b {
				delta[j] = b[j] ^ bm[i-1][j]
			}
			k := encode(delta)
			out.ParentXORZlibBytes += k + 1
			for j := range delta {
				delta[j] ^= bm[i-1][j]
			}
			if !bytes.Equal(delta, b) {
				panic("xor")
			}
			if k+2 < best {
				best = k + 2
			}
		} else {
			out.ParentXORZlibBytes += plain + 1
		}
		out.HybridSelectedEncodingBytes += best
	}
	// Two fixed groups of consecutive roots. Exact pseudo-merge-style OR only when every group member is held.
	groups := []uint64{31, 31 << 5}
	gb := make([][]byte, len(groups))
	for k, m := range groups {
		gb[k] = make([]byte, nbytes)
		for i, b := range bm {
			if m&(uint64(1)<<i) != 0 {
				for j, v := range b {
					gb[k][j] |= v
				}
			}
		}
	}
	out.GroupUnionByteCost = 2 * nbytes
	out.GroupedRoots = 10
	all := uint64(1) << len(bm)
	hash := sha256.New()
	for mask := uint64(0); mask < all; mask++ {
		have := make([]byte, nbytes)
		remaining := mask
		for k, g := range groups {
			if remaining&g == g {
				for j, v := range gb[k] {
					have[j] |= v
				}
				remaining &^= g
			}
		}
		for i, b := range bm {
			if remaining&(uint64(1)<<i) != 0 {
				for j, v := range b {
					have[j] |= v
				}
			}
		}
		for j, h := range names {
			if (have[j/8]&(1<<uint(j%8)) != 0) != (c[h].Mask&mask != 0) {
				panic("union exact")
			}
			out.ExactComparedNames++
		}
		hash.Write(have)
		out.AllHoldSubsets++
	}
	out.UnionDigest = fmt.Sprintf("%x", hash.Sum(nil))
	return out
}

type classResult struct {
	Roots, Names, Classes, ClassIDBits, DictionaryBytes, ClassTableBytes, PackedClassBytes, PackedClassZlibBytes, RawMaskBytes, RootBitmapBytes, ExactQueries, ExactComparisons int
	Digest                                                                                                                                                                      string
}

func classStudy(paths []string, load func(string) ([]file, string)) classResult {
	c := map[[32]byte]span{}
	for i, p := range paths {
		fs, _ := load(p)
		for _, f := range fs {
			for b := f.body; len(b) > 0; {
				n := findCDCBoundary(b)
				if n <= 0 || n > len(b) {
					panic("boundary")
				}
				h := sha256.Sum256(b[:n])
				v := c[h]
				if v.Mask != 0 && v.Size != n {
					panic("size")
				}
				v.Mask |= uint64(1) << i
				v.Size = n
				c[h] = v
				b = b[n:]
			}
		}
	}
	names := make([][32]byte, 0, len(c))
	classSet := map[uint64]bool{}
	for h, v := range c {
		names = append(names, h)
		classSet[v.Mask] = true
	}
	sort.Slice(names, func(i, j int) bool { return bytes.Compare(names[i][:], names[j][:]) < 0 })
	classes := make([]uint64, 0, len(classSet))
	for m := range classSet {
		classes = append(classes, m)
	}
	sort.Slice(classes, func(i, j int) bool { return classes[i] < classes[j] })
	idx := map[uint64]int{}
	for i, m := range classes {
		idx[m] = i
	}
	bitsPer := bits.Len(uint(len(classes) - 1))
	if bitsPer == 0 {
		bitsPer = 1
	}
	rootBytes := (len(paths) + 7) / 8
	code := make([]byte, (len(names)*bitsPer+7)/8)
	table := make([]byte, len(classes)*rootBytes)
	for i, m := range classes {
		for j := 0; j < rootBytes; j++ {
			table[i*rootBytes+j] = byte(m >> uint(8*j))
		}
	}
	for i, h := range names {
		v := idx[c[h].Mask]
		for j := 0; j < bitsPer; j++ {
			if v&(1<<j) != 0 {
				k := i*bitsPer + j
				code[k/8] |= 1 << uint(k%8)
			}
		}
	}
	decode := func(i int) int {
		v := 0
		for j := 0; j < bitsPer; j++ {
			k := i*bitsPer + j
			if code[k/8]&(1<<uint(k%8)) != 0 {
				v |= 1 << j
			}
		}
		if v >= len(classes) {
			panic("class index")
		}
		return v
	}
	decoded := make([]uint64, len(classes))
	for i := range classes {
		for j := 0; j < rootBytes; j++ {
			decoded[i] |= uint64(table[i*rootBytes+j]) << uint(8*j)
		}
		if decoded[i] != classes[i] {
			panic("table roundtrip")
		}
	}
	checked := make([]int, len(names))
	for i, h := range names {
		checked[i] = decode(i)
		if decoded[checked[i]] != c[h].Mask {
			panic("code roundtrip")
		}
	}
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	_, e := w.Write(code)
	must(e)
	must(w.Close())
	r, e := zlib.NewReader(bytes.NewReader(z.Bytes()))
	must(e)
	got, e := io.ReadAll(r)
	must(e)
	must(r.Close())
	if !bytes.Equal(got, code) {
		panic("zlib")
	}
	out := classResult{Roots: len(paths), Names: len(names), Classes: len(classes), ClassIDBits: bitsPer, DictionaryBytes: len(names) * 36, ClassTableBytes: len(table), PackedClassBytes: len(code), PackedClassZlibBytes: z.Len(), RawMaskBytes: len(names) * rootBytes, RootBitmapBytes: len(paths) * ((len(names) + 7) / 8)}
	digest := sha256.New()
	match := make([]bool, len(classes))
	for mask := uint64(0); mask < uint64(1)<<len(paths); mask++ {
		for i, m := range decoded {
			match[i] = m&mask != 0
		}
		row := make([]byte, (len(names)+7)/8)
		for i, h := range names {
			yes := match[checked[i]]
			if yes != (c[h].Mask&mask != 0) {
				panic("exact class union")
			}
			if yes {
				row[i/8] |= 1 << uint(i%8)
			}
			out.ExactComparisons++
		}
		digest.Write(row)
		out.ExactQueries++
	}
	out.Digest = fmt.Sprintf("%x", digest.Sum(nil))
	return out
}
