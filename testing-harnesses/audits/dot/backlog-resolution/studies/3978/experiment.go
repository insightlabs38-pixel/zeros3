package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type item struct{ Version, File, SHA256 string }
type measure struct {
	Corpus                                                                                                                                               string
	Roots, Queries, ParentHits, FallbackExisting, NewDigests, GlobalReadCalls, ParentReadCalls, GlobalReadBytes, ParentReadBytes, PeakParent, PeakGlobal int
	ParentBuildNS, GlobalQueryNS, ParentQueryNS                                                                                                          int64
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func zipbytes(f *zip.File) []byte {
	r, e := f.Open()
	must(e)
	defer r.Close()
	b, e := io.ReadAll(r)
	must(e)
	return b
}
func digestSet(p, prefix, expected string) map[[32]byte]bool {
	raw, e := os.ReadFile(p)
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != expected {
		panic("archive SHA")
	}
	z, e := zip.OpenReader(p)
	must(e)
	defer z.Close()
	rec := map[string][]string{}
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, ".dist-info/RECORD") {
			r := csv.NewReader(strings.NewReader(string(zipbytes(f))))
			rows, e := r.ReadAll()
			must(e)
			for _, x := range rows {
				if len(x) != 3 {
					panic("record")
				}
				rec[x[0]] = x
			}
		}
	}
	seen := map[[32]byte]bool{}
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, prefix) && strings.HasSuffix(f.Name, ".py") {
			b := zipbytes(f)
			x := rec[f.Name]
			sum := sha256.Sum256(b)
			if len(x) != 3 || x[1] != "sha256="+base64.RawURLEncoding.EncodeToString(sum[:]) || x[2] != strconv.Itoa(len(b)) {
				panic("RECORD")
			}
			for len(b) > 0 {
				n := findCDCBoundary(b)
				if n <= 0 || n > len(b) {
					panic("boundary")
				}
				seen[sha256.Sum256(b[:n])] = true
				b = b[n:]
			}
		}
	}
	return seen
}
func sortedKeys(m map[[32]byte]bool) [][32]byte {
	out := make([][32]byte, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i][:], out[j][:]) < 0 })
	return out
}
func study(name, dir, prefix, manifest, tmp string) measure {
	raw, e := os.ReadFile(manifest)
	must(e)
	var items []item
	must(json.Unmarshal(raw, &items))
	var roots []map[[32]byte]bool
	for _, v := range items {
		roots = append(roots, digestSet(filepath.Join(dir, v.File), prefix, v.SHA256))
	}
	res := measure{Corpus: name, Roots: len(roots)}
	global := map[[32]byte]bool{}
	last := map[string]int{}
	for i, root := range roots {
		line := strings.Join(strings.Split(items[i].Version, ".")[:2], ".")
		same, ok := last[line]
		f, e := os.CreateTemp(tmp, "idx-")
		must(e)
		keys := sortedKeys(global)
		for _, h := range keys {
			n, e := f.Write(h[:])
			must(e)
			if n != 32 {
				panic("index short")
			}
		}
		must(f.Sync())
		res.PeakGlobal = max(res.PeakGlobal, len(keys))
		readIndex := func(h [32]byte, calls *int) bool {
			lo, hi := 0, len(keys)
			var b [32]byte
			for lo < hi {
				mid := lo + (hi-lo)/2
				n, e := f.ReadAt(b[:], int64(mid)*32)
				must(e)
				if n != 32 {
					panic("short index")
				}
				*calls++
				cmp := bytes.Compare(b[:], h[:])
				if cmp < 0 {
					lo = mid + 1
				} else if cmp > 0 {
					hi = mid
				} else {
					return true
				}
			}
			return false
		}
		query := sortedKeys(root)
		res.Queries += len(query)
		begin := time.Now()
		for _, h := range query {
			v := readIndex(h, &res.GlobalReadCalls)
			if v != global[h] {
				panic("global lookup oracle")
			}
		}
		res.GlobalQueryNS += time.Since(begin).Nanoseconds()
		begin = time.Now()
		parent := map[[32]byte]bool{}
		if ok {
			for h := range roots[same] {
				parent[h] = true
			}
		}
		if i > 0 && (!ok || same != i-1) {
			for h := range roots[i-1] {
				parent[h] = true
			}
		}
		res.ParentBuildNS += time.Since(begin).Nanoseconds()
		res.PeakParent = max(res.PeakParent, len(parent))
		begin = time.Now()
		for _, h := range query {
			if parent[h] {
				res.ParentHits++
				if !global[h] {
					panic("parent false positive")
				}
				continue
			}
			present := readIndex(h, &res.ParentReadCalls)
			if present != global[h] {
				panic("fallback oracle")
			}
			if present {
				res.FallbackExisting++
			} else {
				res.NewDigests++
			}
		}
		res.ParentQueryNS += time.Since(begin).Nanoseconds()
		must(f.Close())
		must(os.Remove(f.Name()))
		for h := range root {
			global[h] = true
		}
		last[line] = i
	}
	res.GlobalReadBytes = res.GlobalReadCalls * 32
	res.ParentReadBytes = res.ParentReadCalls * 32
	if res.Queries != res.ParentHits+res.FallbackExisting+res.NewDigests {
		panic("query ledger")
	}
	return res
}
func main() {
	if len(os.Args) != 4 {
		panic("SQLAlchemy dir, Django dir, temp")
	}
	r := []measure{study("SQLAlchemy", os.Args[1], "sqlalchemy/", "/tmp/zs-resume/studies/3975/out/vendor.json", os.Args[3]), study("Django", os.Args[2], "django/", "/tmp/zs-resume/studies/3977/out/vendor.json", os.Args[3])}
	must(json.NewEncoder(os.Stdout).Encode(r))
}
