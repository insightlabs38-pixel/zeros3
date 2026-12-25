package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type prot737Input struct {
	id, path string
	size     int64
	sha      [32]byte
}

// Targeted complete inventory for one requested pack ID, preserving the same
// place order and sorted file-name order, canonical parse, size and stat rules.
func prot737One(p *protPlaces, id string) ([]*protSet, error) {
	var sets []*protSet
	for i, d := range p.all {
		dir, e := os.Open(d.dir)
		if e != nil {
			if d.local && os.IsNotExist(e) {
				continue
			}
			return nil, e
		}
		var matches []os.DirEntry
		for {
			rows, e := dir.ReadDir(256)
			for _, x := range rows {
				if strings.HasPrefix(x.Name(), id+".") {
					matches = append(matches, x)
				}
			}
			if e == io.EOF {
				break
			}
			if e != nil {
				dir.Close()
				return nil, e
			}
		}
		dir.Close()
		slices.SortFunc(matches, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
		for _, x := range matches {
			f, ok := parseProtFileName(x.Name())
			if !ok || f.id != id {
				continue
			}
			info, e := x.Info()
			if e != nil {
				continue
			}
			f.place, f.size = i, info.Size()
			g := protGeom{k: f.k, m: f.m, slice: f.slice}
			j := slices.IndexFunc(sets, func(ps *protSet) bool { return ps.is(g) })
			if j < 0 {
				j = len(sets)
				sets = append(sets, &protSet{id: f.id, k: f.k, m: f.m, slice: f.slice})
			}
			sets[j].files = append(sets[j].files, f)
		}
	}
	return sets, nil
}
func TestBacklogNativeProtectionCatalog737(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_737_ROOT")
	for _, prof := range []struct {
		family  string
		count   int
		domains int
	}{{"A", 512, 0}, {"B", 128, 6}} {
		t.Run(fmt.Sprintf("%s/d=%d", prof.family, prof.domains), func(t *testing.T) {
			dir := t.TempDir()
			store := filepath.Join(dir, "store")
			s, e := OpenStore(store)
			if e != nil {
				t.Fatal(e)
			}
			s.Close()
			var domains []string
			for i := range prof.domains {
				p := filepath.Join(dir, fmt.Sprintf("domain%d", i))
				if e = os.MkdirAll(p, 0755); e != nil {
					t.Fatal(e)
				}
				domains = append(domains, p)
			}
			lock, e := acquireStoreLock(store, true)
			if e != nil {
				t.Fatal(e)
			}
			e = protectInit(store, protInitOptions{K: 4, M: 2, Domains: domains, SharedDevice: true})
			lock.release()
			if e != nil {
				t.Fatal(e)
			}
			cfg, e := readProtectConfig(store)
			if e != nil {
				t.Fatal(e)
			}
			p, e := openProtPlaces(store, cfg, true)
			if e != nil {
				t.Fatal(e)
			}
			placesOpen := true
			defer func() {
				if placesOpen {
					p.close()
				}
			}()
			s, e = OpenStore(store)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			source, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+prof.family, "src", "new.go"))
			if e != nil || len(source) < 1<<20 {
				t.Fatal(e)
			}
			var all []prot737Input
			var st protEncodeStats
			ids := map[string]bool{}
			for i := 0; i < prof.count; i++ {
				b, e := s.newPackBuilder(tierHot, nil, 2)
				if e != nil {
					t.Fatal(e)
				}
				n := 8192 + i%7*2048
				off := i * 7919 % (len(source) - 2*n)
				a, z := source[off:off+n], source[off+n:off+2*n]
				if sha256.Sum256(a) == sha256.Sum256(z) {
					b.Abort()
					t.Fatal("duplicate record")
				}
				b.Add(sha256.Sum256(a), a)
				b.Add(sha256.Sum256(z), z)
				path, _, e := b.Finish()
				if e != nil {
					t.Fatal(e)
				}
				id := hex.EncodeToString(b.sum[:])
				if ids[id] {
					t.Fatal("pack id repeat")
				}
				ids[id] = true
				raw, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				size := int64(len(raw))
				if e = protPackSound(path, id, size, nil); e != nil {
					t.Fatal(e)
				}
				g := cfg.geom(size)
				if !g.valid() {
					t.Fatal(g)
				}
				touched := map[int]bool{}
				if e = protEncodePack(path, id, g, prof.domains == 0, p, &protSet{id: id, k: g.k, m: g.m, slice: g.slice}, nil, &st, touched); e != nil {
					t.Fatal(e)
				}
				for j := range touched {
					if e = syncDir(p.all[j].dir); e != nil {
						t.Fatal(e)
					}
				}
				all = append(all, prot737Input{id, path, size, sha256.Sum256(raw)})
			}
			// Nonset names, including a matching-prefix noncanonical file, must be ignored exactly.
			if e = os.WriteFile(filepath.Join(p.all[0].dir, all[0].id+".not-a-set"), []byte("unrelated"), 0600); e != nil {
				t.Fatal(e)
			}
			full, e := scanProtSets(p)
			if e != nil || len(full) != len(all) {
				t.Fatal(len(full), e)
			}
			for _, x := range all {
				got, e := scanProtSetsFor(p, x.id)
				if e != nil || !reflect.DeepEqual(got, full[x.id]) {
					t.Fatal("exact inventory", x.id, e)
				}
				for _, ps := range got {
					if _, bad := ps.sound(p); len(bad) != 0 {
						t.Fatal("native set checks", bad)
					}
				}
			}
			missing := fmt.Sprintf("%x", sha256.Sum256([]byte("not an actual fixture pack")))
			targets := []string{all[0].id, all[len(all)/2].id, all[len(all)-1].id, missing}
			for round := 0; round < 4; round++ {
				for arm := 0; arm < 3; arm++ {
					mode := (round + arm) % 3
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for _, id := range targets {
						var got []*protSet
						if mode == 1 {
							got, e = prot737One(p, id)
						} else if mode == 2 {
							got, e = scanProtSetsFor(p, id)
						} else {
							var m map[string][]*protSet
							m, e = scanProtSets(p)
							got = m[id]
						}
						if e != nil || !reflect.DeepEqual(got, full[id]) {
							t.Fatal("exact target", id, e)
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("protcatalog737 family=%s packs=%d domains=%d set_files=%d round=%d mode=%d targets=%d alloc=%d wall=%s", prof.family, len(all), prof.domains, st.Files, round, mode, len(targets), b.TotalAlloc-a.TotalAlloc, elapsed)
				}
			}
			// Read independently selected actual protected pack bodies through their native set.
			for _, idx := range []int{0, len(all) / 2, len(all) - 1} {
				x := all[idx]
				sets, e := prot737One(p, x.id)
				if e != nil || len(sets) != 1 {
					t.Fatal(e, len(sets))
				}
				path := x.path
				if prof.domains > 0 {
					path = ""
				}
				rd, e := openProtSet(sets[0], p, path)
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(rd, 0, x.size))
				rd.close()
				if e != nil || n != x.size || !bytes.Equal(h.Sum(nil), x.sha[:]) {
					t.Fatal("actual protected body", n, e)
				}
			}
			h := &healer{s: s, cfg: cfg, ctx: context.Background()}
			for _, idx := range []int{0, len(all) / 2, len(all) - 1} {
				x := all[idx]
				info := packInfo{id: x.id, path: x.path, size: x.size, tier: tierHot}
				if prof.domains > 0 {
					info.path = filepath.Join(dir, "nonexistent-pack")
				}
				src := &healSource{}
				if e = src.open(h, info); e != nil {
					t.Fatal("native heal source", e)
				}
				for sum, ent := range src.entries {
					b, e := src.record(sum)
					if e != nil || int64(len(b)) != int64(ent.logical) || sha256.Sum256(b) != sum {
						t.Fatal("actual healed record", e)
					}
				}
				src.r.close()
				published := false
				_, _, e = h.fromSet(info, nil, func(staged string) error {
					raw, e := os.ReadFile(staged)
					if e != nil {
						return e
					}
					if sha256.Sum256(raw) != x.sha || int64(len(raw)) != x.size {
						return fmt.Errorf("staged exact native pack")
					}
					published = true
					return nil
				})
				if e != nil || !published {
					t.Fatal("native repair staging", e, published)
				}
			}
			// Close the explicitly opened writer domains before exercising the
			// existing rewriteSet maintenance fence on a healthy real set.
			p.close()
			placesOpen = false
			x := all[0]
			if e = h.rewriteSet(packInfo{id: x.id, path: x.path, size: x.size, tier: tierHot}, full[x.id][0]); e != nil {
				t.Fatal("native rewrite exact target", e)
			}
			// Missing local directory is allowed, a missing declared external place is
			// not silently converted into a successful partial inventory.
			gone := filepath.Join(dir, "missing")
			local := &protPlaces{all: []protPlace{{dir: gone, local: true}}}
			if x, e := scanProtSetsFor(local, all[0].id); e != nil || len(x) != 0 {
				t.Fatal(x, e)
			}
			ext := &protPlaces{all: []protPlace{{dir: gone}}}
			if _, e := scanProtSetsFor(ext, all[0].id); !errors.Is(e, os.ErrNotExist) {
				t.Fatal(e)
			}
		})
	}
}
