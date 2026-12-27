package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogProtectionCopyAccounting2087(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	b, e := s.newPackBuilder(tierCold, nil, 8)
	must(e)
	rng := rand.New(rand.NewSource(2087))
	for i := 0; i < 8; i++ {
		raw := make([]byte, 32<<10)
		rng.Read(raw)
		b.Add(sha256.Sum256(raw), raw)
	}
	pack, _, e := b.Finish()
	must(e)
	body, e := os.ReadFile(pack)
	must(e)
	pf, e := os.Open(pack)
	must(e)
	_, sum, e := readPackLayout(pf, int64(len(body)))
	must(e)
	must(pf.Close())
	id := hex.EncodeToString(sum[:])
	geom := protGeom{k: 2, m: 2, slice: protDefaultSlice, size: int64(len(body))}
	makePlaces := func(groups []string) *protPlaces {
		dir := t.TempDir()
		p := &protPlaces{all: []protPlace{{local: true, dir: filepath.Join(dir, "local")}}}
		for i, group := range groups {
			path := filepath.Join(dir, fmt.Sprint(i))
			must(os.MkdirAll(filepath.Join(path, "tmp"), 0700))
			p.all = append(p.all, protPlace{dir: path, group: group})
		}
		must(os.MkdirAll(p.all[0].dir, 0700))
		return p
	}
	original := makePlaces([]string{"A", "B", "C", "D", "E", "F"})
	var stats protEncodeStats
	must(protEncodePack(pack, id, geom, false, original, nil, nil, &stats, map[int]bool{}))
	sets, e := scanProtSets(original)
	must(e)
	if len(sets[id]) != 1 {
		t.Fatal("encoded native set")
	}
	cols := map[int][]byte{}
	for _, f := range sets[id][0].files {
		must(protFileSound(filepath.Join(original.all[f.place].dir, f.name), f))
		v, e := os.ReadFile(filepath.Join(original.all[f.place].dir, f.name))
		must(e)
		cols[f.first] = v
	}
	if len(cols) != 4 {
		t.Fatal("native columns")
	}
	for _, duplicate := range []bool{false, true} {
		t.Run(fmt.Sprintf("existing-copy-%t", duplicate), func(t *testing.T) {
			p := makePlaces([]string{"A", "A", "A", "B", "B", "B"})
			cfg := &protectConfig{K: 2, M: 2}
			for i, place := range p.all[1:] {
				cfg.Domains = append(cfg.Domains, protDomainConf{ID: fmt.Sprint(i), Group: place.group})
			}
			put := func(col, place int) {
				must(os.WriteFile(filepath.Join(p.all[place].dir, protFileName(id, geom, col)), cols[col], 0600))
			}
			for i := 0; i < 4; i++ {
				put(i, i+1)
			}
			if duplicate {
				put(0, 5)
			}
			scan := func() *protSet {
				z, e := scanProtSets(p)
				must(e)
				if len(z[id]) != 1 {
					t.Fatal("native set count")
				}
				return z[id][0]
			}
			ps := scan()
			if !ps.complete(geom, p, false) || ps.spread(ps.columns(geom, p), p) != 0 {
				t.Fatal("initial placement")
			}
			var rep protSyncReport
			size := func(q string) (int64, bool) { return geom.size, q == id }
			must(protRespread(context.Background(), cfg, map[string][]*protSet{id: {ps}}, p, size, 0, nil, &rep))
			if len(rep.Bad) != 0 || rep.Uncovered != 0 || rep.Degraded != 0 || rep.Encoded.Packs != 0 {
				t.Fatalf("native move %+v", rep)
			}
			if duplicate && rep.MovedBytes != 0 || !duplicate && rep.MovedBytes <= 0 {
				t.Fatalf("copy accounting %+v", rep)
			}
			ps = scan()
			if len(ps.files) != 4 || ps.spread(ps.columns(geom, p), p) != 1 || !ps.complete(geom, p, false) {
				t.Fatal("placement postcondition")
			}
			for _, f := range ps.files {
				must(protFileSound(filepath.Join(p.all[f.place].dir, f.name), f))
			}
			for _, lost := range []string{"A", "B"} {
				q := *ps
				q.files = nil
				for _, f := range ps.files {
					if p.all[f.place].group != lost {
						q.files = append(q.files, f)
					}
				}
				rd, e := openProtSet(&q, p, "")
				must(e)
				reconstructed := make([]byte, len(body))
				n, e := rd.ReadAt(reconstructed, 0)
				must(e)
				rd.close()
				if n != len(body) || !bytes.Equal(reconstructed, body) {
					t.Fatal("exact group recovery", lost)
				}
			}
			var again protSyncReport
			must(protRespread(context.Background(), cfg, map[string][]*protSet{id: {scan()}}, p, size, 0, nil, &again))
			if again.MovedBytes != 0 || len(again.Bad) != 0 || len(scan().files) != 4 {
				t.Fatal("settle")
			}
			t.Logf("actual native duplicate=%t moved=%d final-columns=%d group-recovery exact", duplicate, rep.MovedBytes, len(ps.files))
		})
	}
}
