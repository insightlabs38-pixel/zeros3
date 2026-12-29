package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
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

func main() {
	if len(os.Args) != 2 {
		panic("wheel")
	}
	fs, artifact := wheel(os.Args[1])
	sort.Slice(fs, func(i, j int) bool { return fs[i].name < fs[j].name })
	type named struct {
		SHA    string
		Length int
	}
	m := map[[32]byte]int{}
	manifest := sha256.New()
	var logical, refs int
	for _, f := range fs {
		fmt.Fprintf(manifest, "%s %d %s\n", f.name, len(f.body), sha(f.body))
		logical += len(f.body)
		for b := f.body; len(b) > 0; {
			n := findCDCBoundary(b)
			if n <= 0 || n > len(b) {
				panic("boundary")
			}
			h := sha256.Sum256(b[:n])
			if prev, ok := m[h]; ok && prev != n {
				panic("length")
			}
			m[h] = n
			refs++
			b = b[n:]
		}
	}
	rows := make([]named, 0, len(m))
	for h, n := range m {
		rows = append(rows, named{fmt.Sprintf("%x", h), n})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].SHA < rows[j].SHA })
	out := struct {
		Artifact, Manifest         string
		Files, Logical, References int
		Rows                       []named
	}{artifact, fmt.Sprintf("%x", manifest.Sum(nil)), len(fs), logical, refs, rows}
	must(json.NewEncoder(os.Stdout).Encode(out))
}
