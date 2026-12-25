package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type item639 struct {
	name string
	raw  []byte
}

func load639(t *testing.T, kind string) []item639 {
	var out []item639
	var total int
	add := func(name string, b []byte) {
		if len(b) >= 1024 && len(b) <= 64<<10 && total+len(b) <= 3<<20 {
			out = append(out, item639{name, b})
			total += len(b)
		}
	}
	switch kind {
	case "typescript":
		f, e := os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_639_TS"), "4.3.3.tgz"))
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		defer gz.Close()
		r := tar.NewReader(gz)
		for {
			h, e := r.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if h.Typeflag == tar.TypeReg && h.Size >= 1024 && h.Size <= 64<<10 && total+int(h.Size) <= 3<<20 {
				b, e := io.ReadAll(r)
				if e != nil {
					t.Fatal(e)
				}
				add(h.Name, b)
			}
		}
	case "go":
		e := filepath.WalkDir(os.Getenv("ZEROS3_BACKLOG_639_GO"), func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !strings.HasSuffix(p, ".go") {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return e
			}
			if st.Size() >= 1024 && st.Size() <= 64<<10 && total+int(st.Size()) <= 3<<20 {
				b, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				add(p, b)
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	case "clr":
		fs, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_639_CLR"), "*.dll"))
		if e != nil {
			t.Fatal(e)
		}
		for _, p := range fs {
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < len(b); i += 8192 {
				add(fmt.Sprintf("%s-%d", p, i), bytes.Clone(b[i:min(i+8192, len(b))]))
			}
		}
	}
	if len(out) < 25 || total < 512<<10 {
		t.Fatalf("insufficient actual corpus %s objects=%d total=%d", kind, len(out), total)
	}
	slices.SortFunc(out, func(a, b item639) int { return strings.Compare(a.name, b.name) })
	t.Logf("corpus=%s objects=%d logical_bytes=%d", kind, len(out), total)
	return out
}
func TestBacklogSealReuse639(t *testing.T) {
	for _, kind := range []string{"typescript", "go"} {
		for _, stable := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/stable=%t", kind, stable), func(t *testing.T) {
				items := load639(t, kind)
				root := filepath.Join(t.TempDir(), "S")
				s, e := OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				domRoot := t.TempDir()
				doms := make([]string, 6)
				for i := range doms {
					doms[i] = filepath.Join(domRoot, fmt.Sprint("d", i))
				}
				if e = protectInit(root, protInitOptions{K: 4, M: 2, Domains: doms, SharedDevice: true}); e != nil {
					t.Fatal(e)
				}
				s, e = openStoreWith(root, true, true, true)
				if e != nil {
					t.Fatal(e)
				}
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				for i, v := range items {
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(v.raw), true, ingestOptions{size: int64(len(v.raw)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("o%04d", i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				opt := defaultMaintOptions()
				opt.RecompressRaw = false
				opt.Repack = false
				opt.MaxSourcePacks = 0
				one, e := s.maintainOnline(t.Context(), opt)
				if e != nil || one.Protect == nil || one.Protect.Meta == nil {
					t.Fatal("ordinary native generation", e)
				}
				if !one.Protect.Meta.Published || s.protMeta == nil {
					t.Fatal("native metadata generation absent", one.Protect.Meta)
				}
				type seg639 struct {
					path       string
					raw        []byte
					packs      map[uint64]bool
					pieceCount int
				}
				var segs []seg639
				old := s.protMeta
				oldPacks := map[uint64]protGenPack{}
				for _, p := range old.gen.Packs {
					oldPacks[p.N] = p
				}
				for _, ent := range old.ents {
					if ent.kind != protEntFile || !strings.HasPrefix(ent.path, segDirName+"/") {
						continue
					}
					p := filepath.Join(root, ent.path)
					raw, e := os.ReadFile(p)
					if e != nil {
						t.Fatal("captured segment source", e)
					}
					if int64(len(raw)) < ent.size {
						t.Fatal("captured prefix shorter")
					}
					raw = raw[:ent.size]
					var at int64
					packIDs := map[uint64]bool{}
					pieces := 0
					for _, row := range ent.rows {
						if row.n <= 0 || at+row.n > int64(len(raw)) {
							t.Fatal("native row span")
						}
						part := raw[at : at+row.n]
						if row.pack != 0 {
							if sha256.Sum256(part) != row.sum {
								t.Fatal("native metadata piece identity")
							}
							packIDs[row.pack] = true
							pieces++
						}
						at += row.n
					}
					if at != int64(len(raw)) {
						t.Fatal("native metadata coverage")
					}
					segs = append(segs, seg639{ent.path, raw, packIDs, pieces})
				}
				t.Logf("generation=%d captured_segments=%d meta_new=%d meta_written=%d pack_written=%d", old.gen.Seq, len(segs), one.Protect.Meta.NewBytes, one.Protect.Meta.Encoded.Written, one.Protect.Encoded.Written)
				if len(segs) == 0 {
					t.Log("No ordinary open segment eligible; no overlap claim")
					return
				}
				before, e := listPackInventory(root, s.formatSnapshot().StoreFormatVersion)
				if e != nil {
					t.Fatal(e)
				}
				seen := map[string]bool{}
				for _, p := range before {
					seen[p.path] = true
				}
				s.sealSegments()
				after, e := listPackInventory(root, s.formatSnapshot().StoreFormatVersion)
				if e != nil {
					t.Fatal(e)
				}
				cfg, e := readProtectConfig(root)
				if e != nil || cfg == nil {
					t.Fatal(e)
				}
				var prefix, tail, packAlloc, oldAlloc int64
				used := map[uint64]bool{}
				matched := map[string][32]byte{}
				match := 0
				for _, seg := range segs {
					found := false
					for _, p := range after {
						if seen[p.path] {
							continue
						}
						raw, e := os.ReadFile(p.path)
						if e != nil {
							t.Fatal(e)
						}
						if len(raw) > len(seg.raw) && bytes.Equal(seg.raw, raw[:len(seg.raw)]) {
							matched[filepath.Base(p.path)] = sha256.Sum256(raw)
							match++
							found = true
							prefix += int64(len(seg.raw))
							tail += int64(len(raw) - len(seg.raw))
							packAlloc += cfg.geom(int64(len(raw))).allocated(false)
							for n := range seg.packs {
								used[n] = true
							}
							t.Logf("native_seal prefix=%d tail=%d metadata_pieces=%d sealed_sha=%x native_geometry_alloc=%d", len(seg.raw), len(raw)-len(seg.raw), seg.pieceCount, sha256.Sum256(raw), cfg.geom(int64(len(raw))).allocated(false))
							break
						}
					}
					if !found {
						t.Fatal("native sealed prefix not found")
					}
				}
				for n := range used {
					p, ok := oldPacks[n]
					if !ok {
						t.Fatal("metadata referenced pack absent")
					}
					oldAlloc += cfg.geom(p.Size).allocated(false)
				}
				two, e := s.maintainOnline(t.Context(), opt)
				if e != nil || two.Protect == nil || two.Protect.Meta == nil || !two.Protect.Meta.Published || s.protMeta == nil {
					t.Fatal("second ordinary generation", e)
				}
				retained := map[string]bool{}
				for _, p := range s.protMeta.gen.Packs {
					retained[p.ID] = true
				}
				var extra int64
				for n := range used {
					p := oldPacks[n]
					if !retained[p.ID] {
						extra += cfg.geom(p.Size).allocated(false)
					}
				}
				t.Logf("reference_economics match=%d reusable_prefix=%d mandatory_tail=%d new_pack_geom_alloc=%d old_metadata_geom_alloc=%d incremental_old_pin_geom_alloc=%d actual_second_pack_written=%d actual_second_meta_written=%d", match, prefix, tail, packAlloc, oldAlloc, extra, two.Protect.Encoded.Written, two.Protect.Meta.Encoded.Written)
				// Confirm exact pack identity is named by the actually published ordinary generation.
				protected := 0
				for _, ent := range s.protMeta.ents {
					if ent.kind == protEntPack {
						if want, ok := matched[filepath.Base(ent.path)]; ok {
							raw, e := os.ReadFile(filepath.Join(root, ent.path))
							if e != nil || sha256.Sum256(raw) != want {
								t.Fatal("same protected sealed pack", e)
							}
							protected++
						}
					}
				}
				if protected != len(matched) {
					t.Fatal("native protected same sealed pack count", protected, len(matched))
				}
				// Follow actual ordinary generations across churn. No forced refresh flag; no new native representation.
				// The only counterfactual is the extra nominal columns a shared-prefix design would have to pin.
				ids := map[string]bool{}
				for n := range used {
					ids[oldPacks[n].ID] = true
				}
				oldGeometry := map[string]int64{}
				for n := range used {
					q := oldPacks[n]
					oldGeometry[q.ID] = cfg.geom(q.Size).allocated(false)
				}
				expected := make([][]byte, len(items))
				for i, v := range items {
					expected[i] = v.raw
				}
				sumEpochs := int64(0)
				observedEpochs := 0
				for epoch := 0; epoch < 8; epoch++ {
					// After the baseline second-generation receipt, small real-body overwrite cohorts
					// cause native metadata and ordinary maintenance traffic. Never change protection bytes.
					if epoch > 0 {
						for j := 0; j < min(24, len(items)); j++ {
							i := (epoch*17 + j) % len(items)
							v := items[(i+epoch*13)%len(items)].raw
							done := s.beginOp()
							ing, e := s.ingestStream(bytes.NewReader(v), true, ingestOptions{size: int64(len(v)), overlapFlush: true})
							if e == nil {
								_, e = s.commitIngested("b", fmt.Sprintf("o%04d", i), ing, "application/octet-stream", nil, putCondition{})
							}
							done()
							if e != nil {
								t.Fatal("ordinary overwrite", e)
							}
							expected[i] = v
						}
					}
					var packWritten, metaWritten int64
					if epoch > 0 {
						opts := defaultMaintOptions()
						if stable {
							opts.RecompressRaw = false
							opts.Repack = false
							opts.MaxSourcePacks = 0
						}
						result, e := s.maintainOnline(t.Context(), opts)
						if e != nil || result.Protect == nil || result.Protect.Meta == nil || s.protMeta == nil {
							t.Fatal("ordinary epoch", e)
						}
						packWritten = int64(result.Protect.Encoded.Written)
						metaWritten = int64(result.Protect.Meta.Encoded.Written)
					}
					inv, e := listPackInventory(root, s.formatSnapshot().StoreFormatVersion)
					if e != nil {
						t.Fatal(e)
					}
					liveOriginal := 0
					for _, q := range inv {
						if want, ok := matched[filepath.Base(q.path)]; ok {
							data, e := os.ReadFile(q.path)
							if e != nil || sha256.Sum256(data) != want {
								t.Fatal("exact original sealed identity", e)
							}
							liveOriginal++
						}
					}
					p, e := openProtPlaces(root, cfg, false)
					if e != nil {
						t.Fatal(e)
					}
					ordinary, e := scanProtSets(p)
					if e != nil {
						p.close()
						t.Fatal(e)
					}
					mp, e := protMetaPlaces(p, false)
					if e != nil {
						p.close()
						t.Fatal(e)
					}
					metadata, e := scanProtSets(mp)
					if e != nil {
						p.close()
						t.Fatal(e)
					}
					currentMeta := map[string]bool{}
					for _, q := range s.protMeta.gen.Packs {
						currentMeta[q.ID] = true
						if len(metadata[q.ID]) == 0 {
							p.close()
							t.Fatal("generation named metadata set absent from metadata directory", q.ID)
						}
					}
					var ordinaryActual, metaActual, oldActual, missing int64
					for i, inventory := range []map[string][]*protSet{ordinary, metadata} {
						places := p
						if i == 1 {
							places = mp
						}
						for id, setList := range inventory {
							for _, set := range setList {
								for _, pf := range set.files {
									if e = protFileSound(filepath.Join(places.all[pf.place].dir, pf.name), pf); e != nil {
										p.close()
										t.Fatal("healthy native column", e)
									}
									n := (pf.size + 4095) / 4096 * 4096
									if i == 0 {
										ordinaryActual += n
									} else {
										metaActual += n
										if ids[id] {
											oldActual += n
										}
									}
								}
							}
						}
					}
					actual := ordinaryActual + metaActual
					p.close()
					for id, n := range oldGeometry {
						if len(metadata[id]) == 0 {
							missing += n
						}
					}
					t.Logf("actual_nominal_split epoch=%d pack=%d metadata=%d total=%d", epoch, ordinaryActual, metaActual, actual)
					// Conservative union upper bound: if any exact sealed pack is still active, charge all
					// formerly referenced metadata sets naturally absent from the real native inventory.
					// If all were replaced, this particular sealed identity supplies no ongoing reuse.
					extra := int64(0)
					if liveOriginal > 0 {
						extra = missing
						observedEpochs++
					}
					sumEpochs += extra
					t.Logf("epoch=%d stable=%t gen=%d exact_original_sealed=%d/%d metadata_original_named=%d total_native_nominal=%d old_sets_actual_nominal=%d old_sets_absent_nominal=%d hypothetical_extra_pin_upper=%d pack_written=%d meta_written=%d", epoch, stable, s.protMeta.gen.Seq, liveOriginal, len(matched), func() int {
						n := 0
						for id := range ids {
							if currentMeta[id] {
								n++
							}
						}
						return n
					}(), actual, oldActual, missing, extra, packWritten, metaWritten)
					for i, want := range expected {
						ent, m, e := s.headServed("b", fmt.Sprintf("o%04d", i))
						if e != nil || ent.size != int64(len(want)) {
							t.Fatal("native current head", e)
						}
						got, e := s.readServedRange(m, 0, ent.size)
						if e != nil || !bytes.Equal(got, want) {
							t.Fatal("native current full body", e)
						}
					}
				}
				t.Logf("epoch_summary stable=%t original_identity_epochs=%d/8 extra_pin_nominal_byte_epochs_upper=%d original_new_pack_nominal=%d prefix=%d tail=%d", stable, observedEpochs, sumEpochs, packAlloc, prefix, tail)
				for i := range items {
					items[i].raw = expected[i]
				}
				for i, v := range items {
					ent, m, e := s.headServed("b", fmt.Sprintf("o%04d", i))
					if e != nil || ent.size != int64(len(v.raw)) {
						t.Fatal("native original head", e)
					}
					got, e := s.readServedRange(m, 0, ent.size)
					if e != nil || !bytes.Equal(got, v.raw) {
						t.Fatal("native original whole", e)
					}
				}
				vr, e := s.Verify(true)
				if e != nil || !vr.OK() {
					t.Fatal("native deep", e, vr.Issues)
				}
				// Native healthy restore, all domains present, no alteration to protected data.
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s = nil
				dest := filepath.Join(t.TempDir(), "R")
				_, v, e := protectRestore(t.Context(), doms, "", dest)
				if e != nil || !v.OK() {
					t.Fatal("healthy native restore", e)
				}
				restored, e := OpenStore(dest)
				if e != nil {
					t.Fatal(e)
				}
				defer restored.Close()
				for i, x := range items {
					en, m, e := restored.headServed("b", fmt.Sprintf("o%04d", i))
					if e != nil || en.size != int64(len(x.raw)) {
						t.Fatal("restore head", e)
					}
					got, e := restored.readServedRange(m, 0, en.size)
					if e != nil || !bytes.Equal(got, x.raw) {
						t.Fatal("restored original", e)
					}
				}
			})
		}
	}
}
