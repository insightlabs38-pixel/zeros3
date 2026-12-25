package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"
)

type settleObject1086 struct {
	owner, key string
	data       []byte
}
type settleReceipt1086 struct {
	packIDs        []string
	physical       int64
	records        int
	objectsPacks   int
	maxObjectPacks int
	chunks         map[string]int64
}

func TestBacklogSettleLoose1086(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1086_ROOT")
	files := []string{"wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "elf116-corpus/rg-14.1.1.elf", "dex111-corpus/kiss-228.dex"}
	data := make([][]byte, len(files))
	for i, f := range files {
		b, e := os.ReadFile(filepath.Join(w, f))
		if e != nil {
			t.Fatal(e)
		}
		data[i] = b
	}
	var objs []settleObject1086
	for i := range data {
		for j := 0; j < 64; j++ {
			f := i
			if j%4 == 0 {
				f = 0
			}
			b := data[f]
			n := min(len(b)/3, 8192+(j%7)*2048)
			off := (j * 99731) % (len(b) - n)
			objs = append(objs, settleObject1086{fmt.Sprintf("owner-%d", i), fmt.Sprintf("key/%02d", j), b[off : off+n]})
		}
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	results := map[[3]int]settleReceipt1086{}
	for _, layout := range []packLayout{layoutDigest, layoutLocality} {
		for _, order := range []int{0, 1} {
			for _, waves := range []int{1, 2} {
				t.Run(fmt.Sprintf("%s-%d-%d", layout, order, waves), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() {
						if s != nil {
							s.Close()
						}
					}()
					for i := range data {
						if e = s.CreateBucket(fmt.Sprintf("owner-%d", i)); e != nil {
							t.Fatal(e)
						}
					}
					co := defaultCompactOptions()
					co.TargetBytes, co.MinBytes, co.Layout, co.Compress = 128<<10, 1, layout, true
					var compactTime time.Duration
					var prior []string
					compact := func() {
						s.Close()
						s = nil
						at := time.Now()
						if _, e = compactStore(dir, co); e != nil {
							t.Fatal(e)
						}
						compactTime += time.Since(at)
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
					}
					getInv := func() []packInventoryFile {
						f, e := loadOrInitFormat(dir, filepath.Join(dir, "FORMAT.json"))
						if e != nil {
							t.Fatal(e)
						}
						r, e := listPackInventory(dir, f.StoreFormatVersion)
						if e != nil {
							t.Fatal(e)
						}
						return r
					}
					// Both arms contain the same objects in the first logical half; only arrival order changes.
					for wave := 0; wave < waves; wave++ {
						start, end := 0, 64
						if waves == 2 {
							start, end = wave*32, (wave+1)*32
						}
						put := func(i, j int) {
							o := objs[i*64+j]
							if _, e = s.PutObject(o.owner, o.key, o.data, "application/octet-stream", nil); e != nil {
								t.Fatal(e)
							}
						}
						if order == 0 {
							for i := range data {
								for j := start; j < end; j++ {
									put(i, j)
								}
							}
						} else {
							for j := start; j < end; j++ {
								for i := range data {
									put(i, j)
								}
							}
						}
						pre := getInv()
						loose := 0
						for _, name := range []string{"chunks"} {
							base := filepath.Join(dir, name)
							if _, e := os.Stat(base); e == nil {
								if e = filepath.WalkDir(base, func(_ string, d fs.DirEntry, e error) error {
									if e != nil {
										return e
									}
									if d.Type().IsRegular() {
										loose++
									}
									return nil
								}); e != nil {
									t.Fatal(e)
								}
							}
						}
						t.Logf("settleloose1086 precompact layout=%s order=%d waves=%d wave=%d packs=%d loose_files=%d", layout, order, waves, wave, len(pre), loose)
						compact()
						if waves == 2 && wave == 0 {
							for _, p := range getInv() {
								prior = append(prior, p.name)
							}
						}
					}
					r := settleReceipt1086{chunks: map[string]int64{}}
					owners := map[string]map[string]bool{}
					persisted := 0
					packset := map[string]bool{}
					for _, p := range getInv() {
						_, records, e := statPackFile(p.path)
						if e != nil {
							t.Fatal(e)
						}
						fi, e := os.Stat(p.path)
						if e != nil {
							t.Fatal(e)
						}
						r.physical += fi.Size()
						r.records += len(records)
						r.packIDs = append(r.packIDs, p.name)
						packset[p.name] = true
						for _, x := range records {
							id := fmt.Sprintf("%x", x.sha)
							if n, ok := r.chunks[id]; ok && n != int64(x.logical) {
								t.Fatal("length disagrees")
							}
							r.chunks[id] = int64(x.logical)
							if owners[id] == nil {
								owners[id] = map[string]bool{}
							}
							owners[id][p.name] = true
						}
					}
					for _, id := range prior {
						if packset[id] {
							persisted++
						}
					}
					sort.Strings(r.packIDs)
					var objectRefs, totalLogical int64
					all := map[string]int64{}
					for _, o := range objs {
						entry, body, e := s.GetObject(o.owner, o.key)
						if e != nil || !bytes.Equal(o.data, body) || sha256.Sum256(o.data) != sha256.Sum256(body) {
							t.Fatal("exact body", e)
						}
						m, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
						if e != nil {
							t.Fatal(e)
						}
						ps := map[string]bool{}
						for _, c := range m.Chunks {
							objectRefs++
							totalLogical += c.Length
							all[c.SHA256] = c.Length
							for p := range owners[c.SHA256] {
								ps[p] = true
							}
						}
						r.objectsPacks += len(ps)
						r.maxObjectPacks = max(r.maxObjectPacks, len(ps))
					}
					if !reflect.DeepEqual(all, r.chunks) {
						t.Fatal("native settled pack coverage differs", len(all), len(r.chunks))
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("native deep", v, e)
					}
					results[[3]int{int(layout), order, waves}] = r
					t.Logf("settleloose1086 layout=%s order=%d waves=%d objects=%d refs=%d logical=%d chunks=%d packs=%d records=%d bytes=%d object_pack_sum=%d max_object_packs=%d prior_packs=%d retained_prior=%d compact_ns=%d", layout, order, waves, len(objs), objectRefs, totalLogical, len(r.chunks), len(r.packIDs), r.records, r.physical, r.objectsPacks, r.maxObjectPacks, len(prior), persisted, compactTime.Nanoseconds())
				})
			}
		}
	}
	for _, l := range []packLayout{layoutDigest, layoutLocality} {
		for _, waves := range []int{1, 2} {
			a, b := results[[3]int{int(l), 0, waves}], results[[3]int{int(l), 1, waves}]
			if !reflect.DeepEqual(a.chunks, b.chunks) {
				t.Fatal("arrival changed chunk set")
			}
			t.Logf("settleloose1086 compare layout=%s waves=%d arrival_exact_pack_ids=%t physical_equal=%t", l, waves, reflect.DeepEqual(a.packIDs, b.packIDs), a.physical == b.physical)
		}
	}
}
