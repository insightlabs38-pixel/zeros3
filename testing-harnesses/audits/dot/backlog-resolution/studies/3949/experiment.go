package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

type cutFn func([]byte) (int, int)

func ae(d []byte, h int, fast bool) (int, int) {
	if len(d) > cdcMaxChunkSize {
		d = d[:cdcMaxChunkSize]
	}
	var maximum byte
	at := 0
	for i, b := range d {
		if b > maximum {
			maximum = b
			at = i
			if fast && b == 255 {
				return min(len(d), i+h+1), i + 1
			}
		}
		if i == at+h {
			return i + 1, i + 1
		}
	}
	return len(d), len(d)
}

type file struct {
	Name string
	Data []byte
}
type group struct {
	Name  string
	Files []file
}
type stat struct {
	Name, SHA                                                string
	Bytes, Chunks, Min, Max, HardMax, Inspected, MatchedBase int
	Mean, Std                                                float64
}
type result struct {
	Corpus, Method                                               string
	Horizon                                                      int
	Files                                                        []stat
	Unique, References, UniqueBytes, TotalBytes, Cost64, Cost128 int
}

func mustFile(path string) []byte {
	b, e := os.ReadFile(path)
	if e != nil {
		panic(e)
	}
	return b
}
func variants(prefix string, data []byte) []file {
	k := len(data) / 3
	ins := bytes.Clone(data[len(data)*3/4 : len(data)*3/4+113])
	insert := append(append(bytes.Clone(data[:k]), ins...), data[k:]...)
	del := append(bytes.Clone(data[:k]), data[k+113:]...)
	edit := bytes.Clone(data)
	copy(edit[k:k+4096], data[len(data)*3/4:len(data)*3/4+4096])
	return []file{{prefix + "-base", data}, {prefix + "-insert", insert}, {prefix + "-delete", del}, {prefix + "-edit", edit}}
}
func measure(g group, method string, h int, fn cutFn) result {
	r := result{Corpus: g.Name, Method: method, Horizon: h}
	seen := map[[32]byte]int{}
	prior := map[[32]byte]bool{}
	for j, f := range g.Files {
		v := stat{Name: f.Name, Bytes: len(f.Data), SHA: fmt.Sprintf("%x", sha256.Sum256(f.Data)), Min: len(f.Data)}
		sq := 0.0
		full := sha256.New()
		for off := 0; off < len(f.Data); {
			d := f.Data[off:]
			n, inspected := fn(d)
			if n <= 0 || n > len(d) || n > cdcMaxChunkSize {
				panic("boundary")
			}
			if h > 0 {
				scalar, _ := ae(d, h, false)
				if scalar != n {
					panic("AE fast differs")
				}
			}
			p := d[:n]
			full.Write(p)
			id := sha256.Sum256(p)
			if old, ok := seen[id]; ok && old != n {
				panic("digest geometry")
			}
			seen[id] = n
			if j == 0 {
				prior[id] = true
			} else if prior[id] {
				v.MatchedBase += n
			}
			v.Chunks++
			v.Min = min(v.Min, n)
			v.Max = max(v.Max, n)
			if n == cdcMaxChunkSize {
				v.HardMax++
			}
			v.Inspected += inspected
			sq += float64(n) * float64(n)
			off += n
		}
		if fmt.Sprintf("%x", full.Sum(nil)) != v.SHA {
			panic("tiling")
		}
		v.Mean = float64(v.Bytes) / float64(v.Chunks)
		v.Std = math.Sqrt(max(0, sq/float64(v.Chunks)-v.Mean*v.Mean))
		r.Files = append(r.Files, v)
		r.TotalBytes += v.Bytes
		r.References += v.Chunks
	}
	r.Unique = len(seen)
	for _, n := range seen {
		r.UniqueBytes += n
	}
	r.Cost64 = r.UniqueBytes + 64*r.References
	r.Cost128 = r.UniqueBytes + 128*r.References
	return r
}
func main() {
	root := os.Getenv("ZS3949_DATA")
	if root == "" {
		root = "/workspace/scratch/59970b1bf780"
	}
	elf := os.Getenv("ZS3949_ELF")
	if elf == "" {
		elf = filepath.Join("/workspace/scratch/59970b1bf780", "zs-dot.xdz0Ui/toolchain/go/bin/go")
	}
	engine := mustFile("/tmp/zs-base235/zeros3.go")
	random := make([]byte, 32<<20)
	rand.New(rand.NewSource(3949)).Read(random)
	stock := func(d []byte) (int, int) { return findCDCBoundary(d), 0 }
	fixed := func(d []byte) (int, int) { return min(len(d), 65536), 0 }
	calibration := group{"calibration-random", []file{{"random", random}}}
	actual := measure(calibration, "native-gear", 0, stock)
	matched := int(math.Round(actual.Files[0].Mean)) - 256
	if matched < 16384 || matched > 262144 {
		panic("unexpected calibration")
	}
	groups := []group{calibration, {"owner-source-controlled-edits", variants("go", engine)}, {"toolchain-ELF-controlled-edits", variants("elf", mustFile(elf))}, {"zero-control", []file{{"zero", make([]byte, 32<<20)}}}}
	sqlite := group{"actual-sqlite-history", nil}
	for _, n := range []string{"0-base.db", "1-edit.db", "2-append.db", "3-delete-vacuum.db"} {
		sqlite.Files = append(sqlite.Files, file{n, mustFile(filepath.Join(root, "zs-sqlite-history3932-a", n))})
	}
	pq := group{"actual-keyed-parquet-history", nil}
	for _, n := range []string{"base", "edit", "append", "delete-vacuum"} {
		name := "key-True-cdc2-" + n + ".parquet"
		pq.Files = append(pq.Files, file{name, mustFile(filepath.Join(root, "zs-keyed3946-a", name))})
	}
	groups = append(groups, sqlite, pq)
	methods := []struct {
		Name string
		H    int
		Fn   cutFn
	}{{"native-gear", 0, stock}, {"fixed64K", 0, fixed}}
	for _, v := range []struct {
		Name string
		H    int
	}{{"AE-old-formula", int(math.Round(65536 / (math.E - 1)))}, {"AE-corrected-64K", 65536 - 256}, {"AE-calibrated-stock-mean", matched}} {
		h := v.H
		methods = append(methods, struct {
			Name string
			H    int
			Fn   cutFn
		}{v.Name, h, func(d []byte) (int, int) { return ae(d, h, true) }})
	}
	var out []result
	for _, g := range groups {
		for _, m := range methods {
			out = append(out, measure(g, m.Name, m.H, m.Fn))
		}
	}
	enc := json.NewEncoder(os.Stdout)
	if e := enc.Encode(out); e != nil {
		panic(e)
	}
}
