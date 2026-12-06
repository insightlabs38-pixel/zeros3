package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

type sample struct {
	kind, name             string
	original, body, recipe []byte
	cs                     []cmd
}

func samples(root string) []sample {
	var ss []sample
	dirs, e := filepath.Glob(filepath.Join(root, "*", "*"))
	if e != nil || len(dirs) == 0 {
		panic("corpus")
	}
	for _, dir := range dirs {
		rd := func(f string) []byte {
			p, e := os.ReadFile(filepath.Join(dir, f))
			if e != nil {
				panic(e)
			}
			return p
		}
		s := sample{kind: filepath.Base(filepath.Dir(dir)), name: filepath.Base(dir), original: rd("block.snappy"), body: rd("body.bin"), recipe: rd("recipe.bin")}
		r := reader{b: s.recipe}
		n := 0
		for len(r.b) > 0 && !r.bad {
			u := r.u()
			if isCopy(uint8(u & 7)) {
				r.u()
			}
			n++
		}
		if r.bad {
			panic("wire")
		}
		s.cs, e = getCanon(s.recipe, n)
		if e != nil {
			panic(e)
		}
		ss = append(ss, s)
	}
	return ss
}
func check(s sample, a arc, r *counter) {
	b, e := a.readRange(r, s.body, 0, len(s.original))
	if e != nil || !bytes.Equal(b, s.original) {
		panic(fmt.Sprintf("%s/%s %v %v", s.kind, s.name, a.entries, e))
	}
}
func fullCheck(s sample, a arc, r *counter) {
	regen := make([]byte, 0, len(s.recipe))
	for i := range a.entries {
		_, cs, e := a.part(r, i, s.body)
		if e != nil {
			panic(e)
		}
		for _, c := range cs {
			regen = canon(regen, c)
		}
	}
	if !bytes.Equal(regen, s.recipe) {
		panic("exact commands")
	}
}
func matrix(ss []sample) {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprintln(w, "family\tname\tmode\tcodec\ttarget\tcmds\tbody\tphysical\tbaseline_wire\tframes\ttable_bytes\tpayload_bytes\tstored_bytes\topen_ns\tbuild_ns\twhole_ns\twhole_read_bytes\trecipe_sha")
	for _, s := range ss {
		large := len(s.original) > 8192 && len(s.cs) > 32
		targets := []int{0}
		if large {
			targets = append(targets, 4096, 16384, 65536)
		}
		for _, k := range targets {
			g := partition(s.cs, k, len(s.body))
			if k != 0 && len(g) == 1 {
				continue
			}
			for _, m := range modes {
				if wanted := os.Getenv("LR57_MODE_ONLY"); wanted != "" && m != "cond" && m != "cond-dist" {
					continue
				}
				for _, c := range codecs {
					now := time.Now()
					b, over := build(s.cs, g, len(s.body), len(s.original), m, c)
					enc := time.Since(now).Nanoseconds()
					base := bytes.NewReader(b)
					r := &counter{rd: base}
					now = time.Now()
					a, e := openArc(r, len(b))
					open := time.Since(now).Nanoseconds()
					if e != nil {
						panic(e)
					}
					now = time.Now()
					check(s, a, r)
					whole := time.Since(now).Nanoseconds()
					cd := r.n
					fullCheck(s, a, r)
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", s.kind, s.name, m, c, k, len(s.cs), len(s.body), len(s.original), len(s.recipe), len(g), over, len(b)-over, len(b), open, enc, whole, cd, sha256.Sum256(s.recipe))
				}
			}
		}
	}
}
func needle(ss []sample, dir string) {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprintln(w, "family\tname\tmode\tcodec\ttarget\troot_bytes\tstored\trequest_size\trequests\tcold_bytes\tcold_calls\twarm_bytes\twarm_calls\tcold_ns\twarm_ns\tdigest")
	if e := os.MkdirAll(dir, 0755); e != nil {
		panic(e)
	}
	for _, s := range ss {
		if len(s.original) < 20000 || len(s.cs) < 128 {
			continue
		}
		for _, k := range []int{0, 4096, 16384, 65536} {
			g := partition(s.cs, k, len(s.body))
			if k != 0 && len(g) == 1 {
				continue
			}
			for _, m := range []string{"row", "split", "rep4", "rank", "ctxdelta", "cond"} {
				c := "z9"
				b, over := build(s.cs, g, len(s.body), len(s.original), m, c)
				fname := filepath.Join(dir, "archive.bin")
				if e := os.WriteFile(fname, b, 0644); e != nil {
					panic(e)
				}
				f, e := os.Open(fname)
				if e != nil {
					panic(e)
				}
				// First checks an actual opened file, then records reads on
				// the same inode; these are logical bytes, not device I/O.
				cr := &counter{rd: f}
				a, e := openArc(cr, len(b))
				if e != nil {
					panic(e)
				}
				check(s, a, cr)
				for _, width := range []int{64, 4096} {
					rng := rand.New(rand.NewSource(57009))
					var cb, wb, cc, wc int
					var cn, wn int64
					h := sha256.New()
					times := 12
					for i := 0; i < times; i++ {
						off := rng.Intn(len(s.original) - width + 1)
						if i == 0 {
							off = 0
						}
						if i == 1 {
							off = len(s.original) - width
						}
						if i == 2 && k != 0 {
							off = min(max(0, k-width/2), len(s.original)-width)
						}
						cold := &counter{rd: f}
						t := time.Now()
						aa, e := openArc(cold, len(b))
						if e != nil {
							panic(e)
						}
						x, e := aa.readRange(cold, s.body, off, width)
						cn += time.Since(t).Nanoseconds()
						if e != nil || !bytes.Equal(x, s.original[off:off+width]) {
							panic("cold range")
						}
						warm := &counter{rd: f}
						t = time.Now()
						yy, e := a.readRange(warm, s.body, off, width)
						wn += time.Since(t).Nanoseconds()
						if e != nil || !bytes.Equal(x, yy) {
							panic("warm range")
						}
						cb += cold.n
						cc += cold.reads
						wb += warm.n
						wc += warm.reads
						h.Write(x)
					}
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", s.kind, s.name, m, c, k, over, len(b), width, times, cb, cc, wb, wc, cn, wn, h.Sum(nil))
				}
				if e = f.Close(); e != nil {
					panic(e)
				}
			}
		}
	}
	if e := os.Remove(filepath.Join(dir, "archive.bin")); e != nil {
		panic(e)
	}
}
func resource(ss []sample) {
	fmt.Println("family\tname\tmode\tcodec\ttarget\tbuild_total_alloc\twhole_total_alloc\tresident_root_bytes")
	var a, b runtime.MemStats
	for _, s := range ss {
		if s.kind != "s2" && s.kind != "s2_holdout" {
			continue
		}
		for _, k := range []int{0, 16384} {
			g := partition(s.cs, k, len(s.body))
			for _, m := range modes {
				runtime.ReadMemStats(&a)
				p, root := build(s.cs, g, len(s.body), len(s.original), m, "z9")
				runtime.ReadMemStats(&b)
				enc := b.TotalAlloc - a.TotalAlloc
				r := &counter{rd: bytes.NewReader(p)}
				runtime.ReadMemStats(&a)
				ar, e := openArc(r, len(p))
				if e != nil {
					panic(e)
				}
				check(s, ar, r)
				runtime.ReadMemStats(&b)
				fmt.Printf("%s\t%s\t%s\tz9\t%d\t%d\t%d\t%d\n", s.kind, s.name, m, k, enc, b.TotalAlloc-a.TotalAlloc, root)
			}
		}
	}
}
func main() {
	ss := samples(os.Args[2])
	switch os.Args[1] {
	case "matrix":
		fmt.Fprintln(os.Stderr, "zstd", zversion(), "streams", len(ss))
		matrix(ss)
	case "reads":
		needle(ss, os.Args[3])
	case "native":
		writeNative(ss, os.Args[3])
	case "alloc":
		resource(ss)
	}
}
