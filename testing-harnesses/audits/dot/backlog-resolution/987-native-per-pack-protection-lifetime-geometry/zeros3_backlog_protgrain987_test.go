package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type grainPack987 struct {
	born, last        int
	logical, physical int64
}
type grainCfg987 struct {
	name   string
	k      int
	column int64
	local  bool
}

func cfg987(c grainCfg987) protectConfig {
	p := protectConfig{FormatVersion: 1, K: c.k, M: 2, Slice: protDefaultSlice, Column: c.column}
	if !c.local {
		p.Domains = make([]protDomainConf, c.k+2)
	}
	return p
}
func TestBacklogProtGrain987(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_987_ROOT")
	path := filepath.Join(w, "protgrain987-study/actual-pack-geometry.tsv")
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	cases := map[string][]grainPack987{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) != 9 {
			t.Fatal("trace")
		}
		vals := make([]int64, 4)
		for i := range vals {
			v, e := strconv.ParseInt(p[i+4], 10, 64)
			if e != nil {
				t.Fatal(e)
			}
			vals[i] = v
		}
		key := strings.Join(p[:3], "/")
		cases[key] = append(cases[key], grainPack987{int(vals[0]), int(vals[1]), vals[2], vals[3]})
	}
	if sc.Err() != nil || len(cases) != 24 {
		t.Fatal("native trace", len(cases), sc.Err())
	}
	configs := []grainCfg987{{"local4-default", 4, protDefaultColumn, true}, {"local8-default", 8, protDefaultColumn, true}, {"local4-small", 4, 4 << 10, true}, {"local8-small", 8, 4 << 10, true}, {"distributed4", 4, protDefaultColumn, false}, {"distributed8", 8, protDefaultColumn, false}}
	names := make([]string, 0, len(cases))
	for k := range cases {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, name := range names {
		rows := cases[name]
		for _, cfg := range configs {
			p := cfg987(cfg)
			var rawEpoch, protectedEpoch, sideEpoch, files, payload, metadata int64
			ks := map[int]int{}
			for _, r := range rows {
				life := int64(r.last - r.born + 1)
				g := p.geom(r.logical)
				if !g.valid() {
					t.Fatal("native geometry")
				}
				ks[g.k]++
				rawEpoch += r.physical * life
				side := g.allocated(cfg.local)
				sideEpoch += side * life
				if cfg.local {
					protectedEpoch += (r.physical + side) * life
					files++
					payload += g.payload(g.k, g.m)
					metadata += g.fileLen(g.k, g.m, true) - g.payload(g.k, g.m)
				} else {
					// Distributed set includes all original data columns, without an
					// additional local copy. Not equivalent to local media-only parity.
					protectedEpoch += side * life
					for j := 0; j < g.k+g.m; j++ {
						if g.colBytes(j) > 0 {
							files++
							payload += g.colBytes(j)
							metadata += g.fileLen(j, 1, false) - g.colBytes(j)
						}
					}
				}
			}
			t.Logf("grain987 trace=%s cfg=%s nativepacks=%d files=%d raw_epoch=%d side_epoch=%d protected_epoch=%d payload=%d metabytes=%d kdist=%v", name, cfg.name, len(rows), files, rawEpoch, sideEpoch, protectedEpoch, payload, metadata, ks)
		}
	}
	// Actual native raw pack source samples and existing complete native
	// pack proof + GF decoder for every two-column omission. All are local
	// disposable healthy data; no existing protection configuration changed.
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, target := range []int{64 << 10, 256 << 10, 512 << 10} {
		n := target / (16 << 10)
		b, e := s.newPackBuilder(tierHot, nil, n)
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < n; i++ {
			off := (i * 17311) % (len(raw) - (16 << 10))
			p := raw[off : off+16<<10]
			b.Add(sha256.Sum256(p), p)
		}
		path, _, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, _, e := verifyPackFile(path)
		if e != nil {
			t.Fatal(e)
		}
		original, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		file, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		for _, c := range configs {
			cfg := cfg987(c)
			g := cfg.geom(info.size)
			cols := make([][]byte, g.k+g.m)
			for j := range cols {
				cols[j] = make([]byte, g.colLen())
			}
			stat := new(protEncodeStats)
			at := time.Now()
			sums, e := protEncode(file, info.id, g, stat, func(j int, off int64, b []byte) error { copy(cols[j][off:], b); return nil }, func(i int, off int64, b []byte) error { copy(cols[g.k+i][off:], b); return nil })
			if e != nil {
				t.Fatal("native protection encode", e)
			}
			enc := time.Since(at)
			for j, col := range cols {
				if len(sums[j]) != g.slices(j) {
					t.Fatal("slice count")
				}
				for i, sum := range sums[j] {
					lo, hi := g.span(j, i)
					if sha256.Sum256(col[lo:hi]) != sum {
						t.Fatal("native slice identity")
					}
				}
			}
			cases := 0
			at = time.Now()
			for a := 0; a < len(cols); a++ {
				for b := a + 1; b < len(cols); b++ {
					use := make([]int, 0, g.k)
					for j := range cols {
						if j != a && j != b && len(use) < g.k {
							use = append(use, j)
						}
					}
					if len(use) != g.k {
						t.Fatal("available column count")
					}
					inv, e := protDecoder(g.k, use)
					if e != nil {
						t.Fatal(e)
					}
					restored := make([]byte, 0, g.size)
					for j := 0; j < g.k; j++ {
						q := make([]byte, g.colLen())
						for i, col := range use {
							protMulAdd(q, cols[col], inv[j][i])
						}
						restored = append(restored, q[:g.colBytes(j)]...)
					}
					if !bytes.Equal(restored, original) {
						t.Fatal("complete original pack proof on decoded column set")
					}
					cases++
				}
			}
			t.Logf("grain987 sample=%d actual=%d cfg=%s k=%d m=%d allocated_side=%d read=%d recovery_cases=%d encode=%s recovery=%s", target, info.size, c.name, g.k, g.m, g.allocated(c.local), stat.ReadBytes, cases, enc, time.Since(at))
		}
		file.Close()
		os.Remove(path)
	}
}
