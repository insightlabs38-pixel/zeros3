package main

import (
	"archive/zip"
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
	if len(os.Args) != 3 {
		panic("wheel dir and SQLite dir")
	}
	var results []catResult
	w := os.Args[1]
	if w != "-" {
		var paths []string
		for _, v := range []string{"2.0.0", "2.0.5", "2.0.10", "2.0.15", "2.0.20", "2.0.25", "2.0.30", "2.0.35", "2.0.40"} {
			matches, e := filepath.Glob(filepath.Join(w, "*"+v+"-*.whl"))
			must(e)
			if len(matches) != 1 {
				panic(fmt.Sprintf("wheel version %s: %v", v, matches))
			}
			paths = append(paths, matches[0])
		}
		results = append(results, study("SQLAlchemy-nine-actual-source-releases", paths, wheel))
		var branch []string
		for _, i := range []int{0, 1, 2, 3, 4, 3, 5, 7, 6, 8} {
			branch = append(branch, paths[i])
		}
		results = append(results, study("SQLAlchemy-controlled-revert-and-interleave", branch, wheel))
	}
	var receipt struct {
		Files []struct {
			File, SHA string
			Size      int
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3932/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &receipt))
	var paths []string
	expect := map[string]string{}
	for _, f := range receipt.Files {
		p := filepath.Join(os.Args[2], f.File)
		paths = append(paths, p)
		expect[p] = f.SHA
	}
	loadSQLite := func(p string) ([]file, string) {
		b, e := os.ReadFile(p)
		must(e)
		got := sha(b)
		if got != expect[p] {
			panic("source receipt")
		}
		return []file{{filepath.Base(p), b}}, got
	}
	results = append(results, study("SQLite-four-actual-revisions", paths, loadSQLite))
	var branch []string
	for _, i := range []int{0, 1, 2, 1, 3, 0} {
		branch = append(branch, paths[i])
	}
	results = append(results, study("SQLite-controlled-revert-and-interleave", branch, loadSQLite))
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	must(enc.Encode(results))
}
