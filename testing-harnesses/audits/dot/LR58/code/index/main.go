package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type dataset struct {
	name                string
	data                []pair
	full                []point
	source              [32]byte
	size, tail, records uint64
	recipeBytes         int
}

func loadCorpus(root string) []dataset {
	f, e := filepath.Glob(filepath.Join(root, "*", "blocks.bin"))
	if e != nil || len(f) == 0 {
		panic(root)
	}
	out := make([]dataset, 0, len(f))
	for _, path := range f {
		a, e := os.ReadFile(path)
		if e != nil || len(a) < 24 {
			panic(path)
		}
		n := int(LE.Uint64(a[16:]))
		if n <= 0 || n > 1<<19 || len(a) != 24+n*16 {
			panic(path)
		}
		r, e := os.ReadFile(filepath.Join(filepath.Dir(path), "recipe.bin"))
		if e != nil {
			panic(e)
		}
		d := dataset{name: filepath.Base(filepath.Dir(path)), data: make([]pair, n), full: make([]point, n+1), source: sha256.Sum256(r), size: LE.Uint64(a), tail: LE.Uint64(a[8:]), recipeBytes: len(r)}
		var pos, rec uint64
		for i := range d.data {
			v := pair{LE.Uint64(a[24+i*16:]), LE.Uint64(a[32+i*16:])}
			if v.span == 0 || v.span > 1<<24 {
				panic("block limits")
			}
			d.data[i] = v
			d.full[i] = point{i, pos, pos + v.span, rec}
			pos += v.span
			rec += v.records
		}
		if pos+d.tail != d.size {
			panic("native end")
		}
		d.records = rec
		d.full[n] = point{n, pos, d.size, rec}
		out = append(out, d)
	}
	return out
}
func reference(d dataset, off uint64) point {
	i := sort.Search(len(d.full), func(i int) bool { return d.full[i].end > off })
	if i >= len(d.full) {
		panic(off)
	}
	return d.full[i]
}
func printData(w *bufio.Writer, d dataset) {
	x := d.full[len(d.full)-1]
	fmt.Fprintf(w, "data\t%s\t%d\t%d\t%d\t%d\t%d\n", d.name, len(d.data), d.size, x.start, x.record, d.recipeBytes)
}
func queries(d dataset, n int) []uint64 {
	a := []uint64{0, 1, d.size - 1, d.size / 2, d.full[len(d.full)-1].start}
	if v := d.full[len(d.full)-1].start; v > 0 {
		a = append(a, v-1)
	}
	if a[4] >= d.size {
		a[4] = d.size - 1
	}
	g := rand.New(rand.NewSource(58058))
	for i := 0; i < n; i++ {
		if i%4 == 0 {
			v := d.full[g.Intn(len(d.data))]
			a = append(a, v.start, v.end-1)
		} else if i%4 == 1 {
			a = append(a, uint64(g.Int63n(int64(d.size))))
		} else if i%4 == 2 {
			a = append(a, uint64(g.Int63n(int64(min(d.size, 65536)))))
		} else {
			a = append(a, d.size-uint64(g.Int63n(int64(min(d.size, 65536))))-1)
		}
	}
	return a
}
func matrix(dss []dataset, path string) {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprintln(w, "name\tmode\tstride\ttopology\tnative_recipe\tarch_bytes\troot_bytes\tindex_bytes\tpoints\tcold_N\tcold_calls\twarm_N\twarm_calls\tcold_ns\twarm_ns\tbuild_ns\tmode_mask\texact")
	if e := os.MkdirAll(path, 0755); e != nil {
		panic(e)
	}
	for _, d := range dss {
		printData(w, d)
		qs := queries(d, 44)
		for _, stride := range []int{32, 64, 128, 256, 512, len(d.data)} {
			for _, t := range []int{1, 2} {
				if t == 2 && len(d.data) <= stride*16 {
					continue
				}
				for m, label := range methods {
					st := time.Now()
					raw, seal, ix, mask := buildIndex(d.data, d.size, d.source, stride, t, m)
					bt := time.Since(st).Nanoseconds()
					fname := filepath.Join(path, "stable-index.bin")
					if e := os.WriteFile(fname, raw, 0644); e != nil {
						panic(e)
					}
					file, e := os.Open(fname)
					if e != nil {
						panic(e)
					}
					c0 := &meter{r: file}
					opened, e := openIndex(c0, seal)
					if e != nil {
						panic(e)
					}
					var cN, cC, wN, wC int
					var tn, tw int64
					hs := sha256.New()
					for _, off := range qs {
						st := time.Now()
						cold := &meter{r: file}
						a, e := openIndex(cold, seal)
						if e != nil {
							panic(e)
						}
						p, e := a.locate(cold, off)
						tn += time.Since(st).Nanoseconds()
						if e != nil || p != reference(d, off) {
							panic(fmt.Sprintf("cold %s %s %d %d %v %v %v", d.name, label, stride, off, p, reference(d, off), e))
						}
						cN += cold.n
						cC += cold.calls
						st = time.Now()
						warm := &meter{r: file}
						z, e := opened.locate(warm, off)
						tw += time.Since(st).Nanoseconds()
						if e != nil || z != p {
							panic("warm")
						}
						wN += warm.n
						wC += warm.calls
						fmt.Fprintf(hs, "%d/%d/%d/%d/%d", off, p.index, p.start, p.end, p.record)
					}
					if e = file.Close(); e != nil {
						panic(e)
					}
					fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%02x\t%x\n", d.name, label, stride, t, d.recipeBytes, len(raw), seal.rootLen, ix, len(qs), cN, cC, wN, wC, tn, tw, bt, mask, hs.Sum(nil))
				}
			}
		}
	}
	if e := os.Remove(filepath.Join(path, "stable-index.bin")); e != nil {
		panic(e)
	}
}
func validate(root string) {
	dss := loadCorpus(root)
	for _, d := range dss {
		for _, noise := range []int{0, 1, 2, 3, 4} {
			m := noise % len(methods)
			b, seal, _, _ := buildIndex(d.data, d.size, d.source, min(128, len(d.data)), 1+noise%2, m)
			p := &meter{r: bytes.NewReader(b)}
			if _, e := openIndex(p, seal); e != nil {
				panic(e)
			}
			x := bytes.Clone(b)
			x[headerSize+15] ^= 1
			if _, e := openIndex(&meter{r: bytes.NewReader(x)}, seal); e == nil {
				panic("corrupt root accepted")
			}
			a := seal
			a.source[0] ^= 1
			if _, e := openIndex(&meter{r: bytes.NewReader(b)}, a); e == nil {
				panic("wrong source accepted")
			}
			a = seal
			a.policy[0] ^= 1
			if _, e := openIndex(&meter{r: bytes.NewReader(b)}, a); e == nil {
				panic("wrong policy accepted")
			}
			p = &meter{r: bytes.NewReader(b[:len(b)-1])}
			o, e := openIndex(p, seal)
			if e == nil {
				end := d.full[len(d.data)-1].start
				if _, e = o.locate(p, end); e == nil {
					panic("incomplete right segment accepted")
				}
			}
		}
	}
}
func main() {
	switch os.Args[1] {
	case "matrix":
		matrix(loadCorpus(os.Args[2]), os.Args[3])
	case "validate":
		validate(os.Args[2])
		fmt.Println("validated corrupted root, source substitution and missing payload refusal")
	}
}
