package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type lr281Index struct {
	keys        []uint64
	starts, dir []uint32
	nodes       []int32
	shift       uint8
}

func lr281Compact(x *rsIndex) lr281Index {
	n := 0
	for i, h := range x.hs {
		if i == 0 || x.hs[i-1] != h {
			n++
		}
	}
	y := lr281Index{keys: make([]uint64, n), starts: make([]uint32, n+1),
		dir: make([]uint32, len(x.dir)), nodes: x.nodes, shift: x.shift}
	j := 0
	for i, h := range x.hs {
		if i == 0 || x.hs[i-1] != h {
			y.keys[j], y.starts[j] = h, uint32(i)
			y.dir[(h>>y.shift)+1]++
			j++
		}
	}
	y.starts[n] = uint32(len(y.nodes))
	for i := 1; i < len(y.dir); i++ {
		y.dir[i] += y.dir[i-1]
	}
	return y
}

func (x lr281Index) postings(h uint64) []int32 {
	b := h >> x.shift
	lo, hi := x.dir[b], x.dir[b+1]
	k, ok := slices.BinarySearch(x.keys[lo:hi], h)
	if !ok {
		return nil
	}
	i := int(lo) + k
	return x.nodes[x.starts[i]:x.starts[i+1]]
}

func TestLR281ExactFingerprintRuns(t *testing.T) {
	dir := os.Getenv("LR275_INPUT")
	nginx := os.Getenv("LR281_NGINX")
	if dir == "" || nginx == "" {
		t.Fatal("authentic release inputs required")
	}
	for _, cfg := range []struct {
		name     string
		versions []string
		whole    bool
	}{
		{"curl-members", []string{"curl-8.20.0", "curl-8.21.0", "curl-8.22.0", "curl-8.23.0"}, false},
		{"lua-members", []string{"lua-5.4.6", "lua-5.4.7", "lua-5.4.8", "lua-5.4.9"}, false},
		{"nginx-holdout", []string{"nginx-1.28.2", "nginx-1.28.3"}, false},
		{"whole-releases", []string{"curl-8.20.0", "curl-8.21.0", "curl-8.22.0", "lua-5.4.6", "lua-5.4.8", "lua-5.4.9"}, true},
	} {
		t.Run(cfg.name, func(t *testing.T) {
			var fs []lr275File
			seen := map[[32]byte]bool{}
			for i, v := range cfg.versions {
				path := filepath.Join(dir, v+".tar.gz")
				if cfg.name == "nginx-holdout" {
					path = filepath.Join(nginx, v+".tar.gz")
				}
				if cfg.whole {
					b, e := os.ReadFile(path)
					mustOK(t, e)
					fs = append(fs, lr275File{data: b})
					continue
				}
				for _, f := range lr275Read(t, path, i) {
					if !seen[f.sha] {
						seen[f.sha] = true
						fs = append(fs, f)
					}
				}
			}
			p := rsDefaultParams()
			fs2, levels := make([][]rsFeat, len(fs)), make([]uint8, len(fs))
			for i, f := range fs {
				fs2[i], levels[i] = p.features(f.data)
			}
			x := newRSIndex(p, fs2, levels)
			y := lr281Compact(x)
			if len(x.hs) == 0 || len(y.keys) == 0 || len(y.nodes) != len(x.hs) {
				t.Fatal("empty/inconsistent native index")
			}
			oracle := sha256.New()
			var id [8]byte
			for _, h := range y.keys {
				a, b := x.postings(h), y.postings(h)
				if !slices.Equal(a, b) || len(a) == 0 {
					t.Fatal("exact existing posting mismatch")
				}
				binary.LittleEndian.PutUint64(id[:], h)
				oracle.Write(id[:])
				binary.LittleEndian.PutUint64(id[:], uint64(len(a)))
				oracle.Write(id[:])
				for _, v := range b {
					binary.LittleEndian.PutUint32(id[:4], uint32(v))
					oracle.Write(id[:4])
				}
			}
			probes := make([]uint64, 0, 20000)
			for i := 0; i < 10000; i++ {
				h := y.keys[(i*104729)%len(y.keys)]
				probes = append(probes, h)
				h ^= 1 << uint((i*7)%int(max(1, y.shift)))
				a, b := x.postings(h), y.postings(h)
				if !slices.Equal(a, b) {
					t.Fatal("same-bucket miss/tie mismatch")
				}
				probes = append(probes, h)
			}
			t.Logf("LR281 family=%s nativeN=%d hashGroups=%d directory=%d exact=%d oldPlaneB=%d compactPlaneB=%d digest=%x",
				cfg.name, len(x.hs), len(y.keys), len(y.dir), len(y.keys)+10000,
				12*len(x.hs)+4*len(x.dir), 8*len(y.keys)+4*len(y.starts)+4*len(y.dir)+4*len(y.nodes), oracle.Sum(nil))
			var want int
			for _, q := range probes {
				want += len(x.postings(q))
			}
			for cycle := 0; cycle < 6; cycle++ {
				for _, kind := range []int{cycle % 2, 1 - cycle%2, 2} {
					f := x.postings
					if kind == 1 {
						f = y.postings
					}
					runtime.GC()
					s := time.Now()
					c := ma483CPU(t)
					n := 0
					for range 24 {
						for _, q := range probes {
							n += len(f(q))
						}
					}
					ns := ma483CPU(t) - c
					if n != want*24 {
						t.Fatal("timed postings mismatch")
					}
					t.Logf("LR281 family=%s cycle=%d kind=%d queries=%d cpuNS=%.3f wallNS=%.3f", cfg.name, cycle, kind, 24*len(probes), float64(ns.Nanoseconds())/float64(24*len(probes)), float64(time.Since(s).Nanoseconds())/float64(24*len(probes)))
				}
			}
		})
	}
}
