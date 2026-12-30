package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

type Row struct {
	File           string
	Offset, Size   int64
	Keys, Postings int
	ContentSHA     string
}

func u(n uint64) []byte { return binary.AppendUvarint(nil, n) }
func common(a, b string) int {
	i := 0
	for i < min(len(a), len(b)) && a[i] == b[i] {
		i++
	}
	return i
}
func main() {
	if len(os.Args) != 3 {
		panic("source output")
	}
	src, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(src)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		panic("source identity")
	}
	f, e := os.Create(os.Args[2])
	if e != nil {
		panic(e)
	}
	defer f.Close()
	out := bufio.NewWriter(f)
	var rows []Row
	var off int64
	emit := func(name string, keys map[string][]uint64) {
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		var b []byte
		var used, posts, count int
		last := ""
		flush := func() {
			if count == 0 {
				return
			}
			n, e := out.Write(b)
			if e != nil || n != len(b) {
				panic("write")
			}
			rows = append(rows, Row{name, off, int64(len(b)), count, posts, fmt.Sprintf("%x", sha256.Sum256(b))})
			off += int64(len(b))
			b = nil
			used = 0
			posts = 0
			count = 0
			last = ""
		}
		for _, k := range sorted {
			p := keys[k]
			estimate := func(prev string) int {
				c := common(prev, k)
				n := len(u(uint64(c))) + len(u(uint64(len(k)-c))) + len(k) - c + len(u(uint64(len(p))))
				var a uint64
				for _, v := range p {
					n += len(u(v - a))
					a = v
				}
				return n
			}
			n := estimate(last)
			if count > 0 && used+n > 16384 {
				flush()
				n = estimate(last)
			}
			used += n
			last = k
			b = append(b, u(uint64(len(k)))...)
			b = append(b, k...)
			b = append(b, u(uint64(len(p)))...)
			for _, v := range p {
				b = append(b, u(v)...)
			}
			posts += len(p)
			count++
		}
		flush()
	}
	ids := map[string][]uint64{}
	set := token.NewFileSet()
	fi := set.AddFile(os.Args[1], set.Base(), len(src))
	var sc scanner.Scanner
	sc.Init(fi, src, func(p token.Position, msg string) { panic(fmt.Sprint(p, msg)) }, 0)
	var n uint64
	for {
		_, tok, lit := sc.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.IDENT {
			ids[lit] = append(ids[lit], n)
			n++
		}
	}
	emit("owner-go-identifiers", ids)
	root := filepath.Join(runtime.GOROOT(), "src")
	var names []string
	e = filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			q, e := filepath.Rel(root, p)
			if e != nil {
				return e
			}
			names = append(names, filepath.ToSlash(q))
		}
		return nil
	})
	if e != nil {
		panic(e)
	}
	sort.Strings(names)
	paths := map[string][]uint64{}
	for i, k := range names {
		paths[k] = []uint64{uint64(i)}
	}
	emit("go-toolchain-source-paths", paths)
	if e = out.Flush(); e != nil {
		panic(e)
	}
	if e = json.NewEncoder(os.Stdout).Encode(struct {
		Go                    string
		IdentifierOccurrences uint64
		PathCount             int
		Rows                  []Row
	}{runtime.Version(), n, len(names), rows}); e != nil {
		panic(e)
	}
}
