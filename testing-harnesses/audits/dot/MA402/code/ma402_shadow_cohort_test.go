package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

type ma402Frame struct {
	name        string
	wire        []byte
	digest, key [32]byte
	born        int
}
type ma402Unit struct {
	file  string
	state packInfo
	loc   map[int]packLoc
	keep  bool
	disk  int64
}

func ma402Blocks(t *testing.T, name string) int64 {
	t.Helper()
	st, e := os.Stat(name)
	if e != nil {
		t.Fatal(e)
	}
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}

func ma402Snapshot(t *testing.T, s *Store, frames []ma402Frame, live map[int]bool, age bool, limit int) (map[int]bool, int64, int64, int64, int) {
	t.Helper()
	dir := t.TempDir()
	ord := make([]int, len(frames))
	for i := range ord {
		ord[i] = i
	}
	slices.SortStableFunc(ord, func(a, b int) int {
		if x := cmp.Compare(frames[a].name[0], frames[b].name[0]); x != 0 {
			return x
		}
		if age {
			return cmp.Compare(frames[a].born, frames[b].born)
		}
		return 0
	})
	var units []ma402Unit
	var disk, kept, pinned int64
	for i := 0; i < len(ord); {
		j := i + 1
		head := frames[ord[i]]
		size := int64(len(head.wire)) + packFixedBytes + packRecordBytes
		for j < len(ord) {
			f := frames[ord[j]]
			n := int64(len(f.wire)) + packRecordBytes
			if f.name[0] != head.name[0] || age && f.born != head.born || limit > 0 && size+n > int64(limit) {
				break
			}
			size += n
			j++
		}
		pb, e := s.newPackBuilder(tierHot, nil, j-i)
		if e != nil {
			t.Fatal(e)
		}
		indexes := make(map[[32]byte]int, j-i)
		var dead int64
		keep := false
		for _, x := range ord[i:j] {
			f := frames[x]
			if _, exists := indexes[f.digest]; exists {
				t.Fatal("fixture has a duplicate digest in a pack")
			}
			indexes[f.digest] = x
			pb.addEncoded(f.digest, len(f.wire), f.wire, packCodecRaw)
			if live[x] {
				keep = true
			} else {
				dead += int64(len(f.wire)) + packRecordBytes
			}
		}
		temp, _, e := pb.Finish()
		if e != nil {
			t.Fatal(e)
		}
		name := filepath.Join(dir, hex.EncodeToString(pb.sum[:])+".pack")
		if e = os.Rename(temp, name); e != nil {
			t.Fatal(e)
		}
		st, e := os.Stat(name)
		if e != nil || st.Size() != size {
			t.Fatalf("physical length vs model: %v (%d wanted)", e, size)
		}
		inf, rr, e := loadPackFile(name)
		if e != nil {
			t.Fatal(e)
		}
		inf.path = name
		u := ma402Unit{file: name, state: inf, loc: map[int]packLoc{}, keep: keep, disk: ma402Blocks(t, name)}
		for _, r := range rr {
			idx, ok := indexes[r.sha]
			if !ok {
				t.Fatal("unknown frame in index")
			}
			u.loc[idx] = packLoc{off: r.off, stored: r.stored, logical: r.logical, codec: r.codec}
		}
		if len(u.loc) != j-i {
			t.Fatal("incomplete pack")
		}
		units = append(units, u)
		disk += u.disk
		if keep {
			kept += u.disk
			pinned += dead
		}
		i = j
	}
	available := make(map[int]bool, len(frames))
	for _, u := range units {
		if !u.keep {
			if err := os.Remove(u.file); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(u.file); !os.IsNotExist(err) {
				t.Fatal("purged pack remains", err)
			}
			continue
		}
		ps := &packState{packs: []packInfo{u.state}}
		var h packHandles
		for i, loc := range u.loc {
			f := frames[i]
			got, e := ps.readPackedH(f.digest, loc, &h)
			if e != nil || !bytes.Equal(got, f.wire) {
				h.close()
				t.Fatal("survivor differs", f.name, e)
			}
			if _, ok := rgPlanCacheOpen(got, f.name[0], f.key); !ok {
				h.close()
				t.Fatal("invalid frame", f.name)
			}
			available[i] = true
		}
		h.close()
	}
	for i := range live {
		if !available[i] {
			t.Fatal("purge lost live frame", frames[i].name)
		}
	}
	return available, disk, kept, pinned, len(units)
}

func TestMA402ShadowCohorts(t *testing.T) {
	lab := df24Lab(t)
	for j := range 10 {
		key := fmt.Sprintf("family-%03d", j)
		x := b5Text(uint64(399+j), 98<<10)
		lab.put(key, x)
		lab.put(key, b5Mutate(x, uint64(3990+j), 10))
	}
	lab.reclaim()
	var frames []ma402Frame
	seen := map[string]int{}
	prev := map[string]map[int]bool{}
	loosePrev := map[int]bool{}
	for pass, phase := range []string{"default", "sketch", "default-return", "edited", "locality", "edited-return"} {
		pol := OptimizePolicy{}
		switch phase {
		case "sketch":
			pol.Discovery = "sketch"
		case "edited":
			lab.put("new-edited", b5Mutate(b5Text(241, 300<<10), 3999, 12))
			lab.reclaim()
		case "locality":
			pol.Locality = []int{0, 64}
		}
		g := df24Graph(t, lab.s, pol)
		live := map[int]bool{}
		var loose int64
		names, e := os.ReadDir(g.pc.dir)
		if e != nil {
			t.Fatal(e)
		}
		for _, ent := range names {
			n := ent.Name()
			if len(n) != 65 {
				continue
			}
			path := filepath.Join(g.pc.dir, n)
			wire, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			dig := sha256.Sum256(wire)
			key, e := decodeHexSHA256(n[1:])
			if e != nil {
				t.Fatal(e)
			}
			if _, ok := rgPlanCacheOpen(wire, n[0], key); !ok {
				t.Fatal("invalid frame", n)
			}
			id := n + string(dig[:])
			i, ok := seen[id]
			if !ok {
				i = len(frames)
				seen[id] = i
				frames = append(frames, ma402Frame{n, wire, dig, key, pass})
			}
			if g.pc.used[n] {
				live[i] = true
				loose += ma402Blocks(t, path)
			}
		}
		if len(live) == 0 {
			t.Fatal("no live entries")
		}
		miss := func(prev map[int]bool) (int, int64) {
			var n int
			var logical int64
			for i := range live {
				if !prev[i] {
					n++
					logical += int64(len(frames[i].wire))
				}
			}
			return n, logical
		}
		n, b := miss(loosePrev)
		t.Logf("MA402 phase %s shape loose kept_B %d frames %d next_read_misses %d missing_wire_B %d", phase, loose, len(live), n, b)
		loosePrev = live
		for _, variant := range []struct {
			name string
			age  bool
			cap  int
		}{{"kind", false, 0}, {"kind64", false, 64 << 10}, {"age", true, 0}, {"age64", true, 64 << 10}} {
			got, disk, kept, dead, units := ma402Snapshot(t, lab.s, frames, live, variant.age, variant.cap)
			n, b := miss(prev[variant.name])
			t.Logf("MA402 phase %s shape %s all_B %d kept_B %d pinned_dead_B %d units %d survivors %d next_read_misses %d missing_wire_B %d", phase, variant.name, disk, kept, dead, units, len(got), n, b)
			prev[variant.name] = got
		}
	}
}
