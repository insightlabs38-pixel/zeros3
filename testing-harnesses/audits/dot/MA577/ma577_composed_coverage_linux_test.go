package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMA577ComposedCoverage(t *testing.T) {
	dir := os.Getenv("LR275_INPUT")
	if dir == "" {
		t.Fatal("require authentic archive corpora")
	}
	for _, cfg := range []struct {
		name  string
		rev   []string
		whole bool
	}{
		{"curl-members", []string{"curl-8.20.0", "curl-8.21.0", "curl-8.22.0", "curl-8.23.0"}, false},
		{"lua-members", []string{"lua-5.4.6", "lua-5.4.7", "lua-5.4.8", "lua-5.4.9"}, false},
		{"whole-releases", []string{"curl-8.20.0", "curl-8.21.0", "curl-8.22.0", "lua-5.4.6", "lua-5.4.8", "lua-5.4.9"}, true},
	} {
		t.Run(cfg.name, func(t *testing.T) {
			var fs []lr275File
			seen := map[[32]byte]bool{}
			for version, rev := range cfg.rev {
				path := filepath.Join(dir, rev+".tar.gz")
				if cfg.whole {
					b, e := os.ReadFile(path)
					mustOK(t, e)
					fs = append(fs, lr275File{name: strings.SplitN(rev, "-", 2)[0], data: b, sha: sha256.Sum256(b)})
					continue
				}
				for _, f := range lr275Read(t, path, version) {
					if !seen[f.sha] {
						fs = append(fs, f)
						seen[f.sha] = true
					}
				}
			}
			p := rsDefaultParams()
			feat, lvl := make([][]rsFeat, len(fs)), make([]uint8, len(fs))
			byName := map[string][]int32{}
			for i, f := range fs {
				feat[i], lvl[i] = p.features(f.data)
				byName[f.name] = append(byName[f.name], int32(i))
			}
			index := newRSIndex(p, feat, lvl)
			type q struct {
				v     int32
				size  int64
				extra []int32
				share []int32
				want  []rsCand
			}
			var qs []q
			hash := sha256.New()
			var retainedBytes int64
			fresh := func(q q) []rsCand {
				eligible := func(u int32) bool { return u != q.v }
				return index.rank(q.v, q.size, eligible, q.extra, q.share)
			}
			for i, f := range fs {
				pick := sha256.Sum256(append(append([]byte(f.name), 0), f.sha[:]...))
				if !cfg.whole && (f.ver < 2 || cfg.name == "curl-members" && pick[0] > 31) {
					continue
				}
				for arm := 0; arm < 2; arm++ {
					var share []int32
					if arm == 1 {
						share = make([]int32, len(feat[i]))
						for j := range share {
							share[j] = int32(1 + j%17)
						}
					}
					qry := q{v: int32(i), size: int64(len(f.data)), extra: byName[f.name], share: share}
					got := fresh(qry)
					qry.want = got
					hash.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(got))))
					for _, c := range got {
						if c.cov >= rsMinCover(qry.size) {
							if cap(c.bits) != len(c.bits) {
								t.Fatal("retained rank row exposes excess capacity")
							}
							retainedBytes += int64(8 * cap(c.bits))
						}
						hash.Write(binary.LittleEndian.AppendUint32(nil, uint32(c.u)))
						hash.Write(binary.LittleEndian.AppendUint64(nil, uint64(c.cov)))
						hash.Write(binary.LittleEndian.AppendUint64(nil, uint64(c.w)))
						hash.Write([]byte{c.lvl})
						hash.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(c.bits))))
						for _, w := range c.bits {
							hash.Write(binary.LittleEndian.AppendUint64(nil, w))
						}
					}
					qs = append(qs, qry)
				}
			}
			if len(qs) < 8 {
				t.Fatal("no exact candidate corpus")
			}
			t.Logf("MA577 retained family=%s bytes=%d", cfg.name, retainedBytes)
			t.Logf("MA558 family=%s k=1 targets=%d nodes=%d order=%x", cfg.name, len(qs), len(fs), hash.Sum(nil))
			for cycle := 0; cycle < 6; cycle++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start, pc := time.Now(), ma483CPU(t)
				for range 7 {
					for _, query := range qs {
						got := fresh(query)
						if len(got) != len(query.want) {
							t.Fatal("timed candidate count differs")
						}
						for i, c := range got {
							if c.u != query.want[i].u || c.cov != query.want[i].cov {
								t.Fatal("timed rank or coverage differs")
							}
						}
					}
				}
				wall, cpu := time.Since(start), ma483CPU(t)-pc
				runtime.ReadMemStats(&b)
				n := len(qs) * 7
				t.Logf("MA558 family=%s k=1 cycle=%d n=%d cpuNS=%d wallNS=%d allocB=%d allocs=%d", cfg.name, cycle, n, cpu.Nanoseconds()/int64(n), wall.Nanoseconds()/int64(n), (b.TotalAlloc-a.TotalAlloc)/uint64(n), (b.Mallocs-a.Mallocs)/uint64(n))
			}
		})
	}
}
