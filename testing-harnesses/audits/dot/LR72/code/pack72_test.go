package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

type state72 struct {
	native physical71
	cuts   []int
	head   [32]byte
	stats  stats72
}

func cat72(x state72) []byte {
	p := packedBytes71(x.native)
	out := append([]byte("BD72"), binary.AppendUvarint(nil, uint64(len(p)))...)
	out = append(out, p...)
	var last int
	for _, v := range x.cuts {
		out = binary.AppendUvarint(out, uint64(v-last))
		last = v
	}
	return out
}
func readCat72(t testing.TB, x []byte) ([32]byte, []byte, [][32]byte, []int, []int) {
	t.Helper()
	if len(x) < 4 || string(x[:4]) != "BD72" {
		t.Fatal("cut catalog")
	}
	x = x[4:]
	n, k := binary.Uvarint(x)
	if k <= 0 || n > uint64(len(x)-k) {
		t.Fatal("bad catalog length")
	}
	x = x[k:]
	sha, meta, ids, sz := parsePhys71(t, x[:n])
	x = x[n:]
	cuts := make([]int, len(ids))
	p := 0
	for i := range cuts {
		v, j := binary.Uvarint(x)
		if j <= 0 || v == 0 || v > maxPayload72 || uint64(p)+v > maxPayload72 {
			t.Fatal("cut extent")
		}
		p += int(v)
		cuts[i] = p
		x = x[j:]
	}
	if len(x) != 0 {
		t.Fatal("cut catalog tail")
	}
	return sha, meta, ids, sz, cuts
}
func restore72(t testing.TB, p file67, x state72) (int64, int64) {
	t.Helper()
	r := replay67{p: p}
	s, m, ids, sz, cuts := readCat72(t, read71(t, p, &r, x.head))
	var chunks [][]byte
	last := 0
	for i, h := range ids {
		b := read71(t, p, &r, h)
		if len(b) != sz[i] {
			t.Fatal("physical record width")
		}
		raw, _, e := repIXSplitComp(b, repCLNumStreams)
		if e != nil || len(raw) != cuts[i]-last {
			t.Fatal("cut catalog not bound to component", i, e)
		}
		chunks = append(chunks, b)
		last = cuts[i]
	}
	y, e := repCLDecode(m, chunks)
	if e != nil || sha256.Sum256(y) != s || !bytes.Equal(y, x.native.a.buf) {
		t.Fatal(x.native.a.name, "whole DLL restore", e)
	}
	return r.bytes, r.reads
}
func priceWindows72(t testing.TB, p file67, x state72, raw []byte) (int64, int64, int64, int64) {
	t.Helper()
	_, _, ids, sz, cuts := readCat72(t, read71(t, p, &replay67{p: p}, x.head))
	if len(cuts) == 0 || cuts[len(cuts)-1] != len(raw) {
		t.Fatal("final cut scope")
	}
	var bs, ns []int64
	var total, maxRead int64
	for k := 0; k < 96; k++ {
		l := k * max(0, len(raw)-4096) / 95
		end := min(l+4096, len(raw))
		j := sort.Search(len(cuts), func(i int) bool { return cuts[i] > l })
		r := replay67{p: p}
		var obtained []byte
		for i := j; i < len(cuts); i++ {
			start := 0
			if i > 0 {
				start = cuts[i-1]
			}
			if start >= end {
				break
			}
			b := read71(t, p, &r, ids[i])
			if len(b) != sz[i] {
				t.Fatal("point record width")
			}
			y, _, e := repIXSplitComp(b, repCLNumStreams)
			if e != nil || len(y) != cuts[i]-start {
				t.Fatal("point logical width", e)
			}
			obtained = append(obtained, y[max(l-start, 0):min(cuts[i], end)-start]...)
		}
		if !bytes.Equal(obtained, raw[l:end]) {
			t.Fatal("normalized payload window", k, l, end)
		}
		bs = append(bs, r.bytes)
		ns = append(ns, r.reads)
		total += r.bytes
		maxRead = max(maxRead, r.reads)
	}
	sort.Slice(bs, func(i, j int) bool { return bs[i] < bs[j] })
	sort.Slice(ns, func(i, j int) bool { return ns[i] < ns[j] })
	return bs[91], ns[91], maxRead, total
}
func hist72(t testing.TB) map[string][]asset116 {
	t.Helper()
	by := map[string][]asset116{}
	var chosen []asset116
	for _, x := range assets116(t) {
		g := physicalVers71.FindStringSubmatch(x.name)
		if g == nil {
			continue
		}
		if f := os.Getenv("LR72_FAMILY"); f != "" && !strings.Contains(g[1], f) {
			continue
		}
		by[g[1]] = append(by[g[1]], x)
		chosen = append(chosen, x)
	}
	for k, x := range by {
		sort.Slice(x, func(i, j int) bool {
			a, b := physicalVers71.FindStringSubmatch(x[i].name), physicalVers71.FindStringSubmatch(x[j].name)
			for h := 2; h < 5; h++ {
				u, _ := strconv.Atoi(a[h])
				v, _ := strconv.Atoi(b[h])
				if u != v {
					return u < v
				}
			}
			return x[i].name < x[j].name
		})
		if len(x) < 2 {
			delete(by, k)
		}
	}
	if os.Getenv("LR72_CONTROLS") != "" && len(chosen) > 1 {
		a := chosen[0]
		by["@identical"] = []asset116{a, a}
		b := chosen[len(chosen)-1]
		by["@unrelated"] = []asset116{a, b}
	}
	return by
}
func TestLR72Archive(t *testing.T) {
	hs := hist72(t)
	keys := make([]string, 0, len(hs))
	for k := range hs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		t.Fatal("no history witnesses")
	}
	fmt.Println("BOUND\tfamily\tmode\tversions\tpack_B\tpack_disk_B\tsurvivor_B\tsurvivor_disk_B\tappend_records\tappend_wire_B\tlatest_frames\tprior_exact_component_count\tprojected_prior_count\tprojected_raw_reuse_B\tmax_planner_footprint\tplanner_us\tcold4k_p95_B\tcold4k_p95_reads\tcold4k_max_reads\tcold4k_sum_B\tfull_fetch_B\tfull_reads\texact_checks")
	fmt.Println("BOUND_OBJECT\tfamily\tmode\tfile\tcomponents\tcontent_B\tbase_matches\tfull_raw_compares_B\tatom_reject\tchosen\tchosen_B\tplan_us\tsha")
	for _, name := range keys {
		history := hs[name]
		for _, mode := range policyList72() {
			if wanted := os.Getenv("LR72_MODES"); wanted != "" && !strings.Contains(","+wanted+",", ","+mode.name+",") {
				continue
			}
			var store packSet71
			var states []state72
			var prior *before72
			var latest []byte
			nOld, oldHits, maxFoot, modelReuseN, modelReuseB := 0, 0, 0, 0, 0
			var planTotal int64
			epoch := make(map[[32]byte]int)
			for version, x := range history {
				nOld = len(store.list)
				s := state72{native: physical71{a: x}}
				now := &before72{source: sha256.Sum256(x.buf)}
				var μs int64
				prepare := planner72(t, mode, prior, now, &s.stats)
				var actualOld int
				spec := repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) {
					st := time.Now()
					z, e := prepare(r, s)
					μs = time.Since(st).Microseconds()
					return z, e
				}, Emit: func(b []byte) error {
					id := sha256.Sum256(b)
					if priorVersion, ok := epoch[id]; ok {
						if priorVersion < version {
							actualOld++
						}
					} else {
						epoch[id] = version
					}
					h := store.add(b)
					s.native.ids = append(s.native.ids, h)
					s.native.sz = append(s.native.sz, len(b))
					return nil
				}}
				r, e := repCLEncodeAt(x.f, bytes.NewReader(x.buf), spec)
				if e != nil {
					t.Fatal(name, mode.name, x.name, e)
				}
				s.native.meta = r.Meta
				s.cuts = append([]int(nil), r.Cuts...)
				if len(s.cuts) != len(s.native.ids) {
					t.Fatal("cut and component scope")
				}
				s.head = store.add(cat72(s))
				states = append(states, s)
				latest = now.raw
				mem := s.stats.planningMemory
				if prior != nil {
					mem += len(prior.raw) + len(prior.frames)*48
				}
				maxFoot = max(maxFoot, mem)
				planTotal += μs
				prior = now
				oldHits = actualOld
				modelReuseN += s.stats.reuseN
				modelReuseB += s.stats.reuseB
				q := 0
				for _, n := range s.native.sz {
					q += n
				}
				fmt.Printf("BOUND_OBJECT\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", name, mode.name, x.name, len(s.cuts), q, actualOld, s.stats.rawChecked, s.stats.atomReject, s.stats.reuseN, s.stats.reuseB, μs, sha256.Sum256(x.buf))
			}
			p := openPack67(t, store.list)
			var wall, rs int64
			for _, x := range states {
				u, v := restore72(t, p, x)
				wall += u
				rs += v
			}
			latestState := states[len(states)-1]
			latestState.native.manifest = latestState.head
			one := openPack67(t, keep71(store, latestState.native))
			restore72(t, one, latestState)
			cb, cr, maxr, ct := priceWindows72(t, p, latestState, latest)
			appended := int64(0)
			for _, q := range store.list[nOld:] {
				e := p.ix[q.key]
				appended += int64(e.stored) + packRecordBytes
			}
			fmt.Printf("BOUND\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", name, mode.name, len(states), p.size, stored71(t, p.f), one.size, stored71(t, one.f), len(store.list)-nOld, appended, len(latestState.cuts), oldHits, modelReuseN, modelReuseB, maxFoot, planTotal, cb, cr, maxr, ct, wall, rs, len(states)+1)
			one.close()
			p.close()
		}
	}
}
