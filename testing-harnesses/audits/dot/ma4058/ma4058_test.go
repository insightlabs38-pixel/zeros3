package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
)

func ma4058Footprint(t *testing.T, dir string) (regular, blocks, files int64) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == filepath.Join(dir, "tmp") {
			return filepath.SkipDir
		}
		if e.IsDir() {
			return nil
		}
		st, err := e.Info()
		if err != nil {
			return err
		}
		if st.Mode().IsRegular() {
			regular += st.Size()
			blocks += int64(st.Sys().(*syscall.Stat_t).Blocks) * 512
			files++
		}
		return nil
	})
	mustOK(t, err)
	return
}

var ma4058Window = repModelWindow

func TestMA4058ActiveModelWindowWidth(t *testing.T) {
	storeTmp := os.Getenv("ZEROS3_AUDIT_EXT4_TMP")
	if storeTmp == "" {
		t.Fatal("missing explicit ext4 fixture root")
	}
	var fsInfo syscall.Statfs_t
	mustOK(t, syscall.Statfs(storeTmp, &fsInfo))
	if fsInfo.Type != 0xef53 {
		t.Fatalf("fixture backing must be ext-family, got %#x", fsInfo.Type)
	}

	defer func() { ma4058Window = repModelWindow }()
	dir := os.Getenv("ZEROS3_LR964_DIR")
	if dir == "" {
		t.Fatal("missing pinned BF16 data directory")
	}
	manifest, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	mustOK(t, e)
	type sample struct {
		Family, Role, File, Dtype, Sha256 string
		Size                              int
	}
	var list []sample
	mustOK(t, json.Unmarshal(manifest, &list))
	if len(list) != 9 {
		t.Fatal("wrong holdout manifest")
	}
	for _, family := range []string{"qwen", "smol", "olmo"} {
		t.Run(family, func(t *testing.T) {
			var data []byte
			var parts []int
			hdr := map[string]any{}
			for _, s := range list {
				if s.Family != family {
					continue
				}
				part, e := os.ReadFile(filepath.Join(dir, "data", s.File))
				mustOK(t, e)
				digest := sha256.Sum256(part)
				if hex.EncodeToString(digest[:]) != s.Sha256 || len(part) != s.Size || s.Dtype != "BF16" {
					t.Fatal("sample hash or type mismatch")
				}
				p := len(data)
				parts = append(parts, p)
				hdr[s.Role] = map[string]any{"dtype": "BF16", "shape": []int{len(part) / 2}, "data_offsets": []int{p, p + len(part)}}
				data = append(data, part...)
			}
			if len(hdr) != 3 {
				t.Fatal("wrong families")
			}
			hb, e := json.Marshal(hdr)
			mustOK(t, e)
			raw := binary.LittleEndian.AppendUint64(nil, uint64(len(hb)))
			raw = append(raw, hb...)
			base := len(raw)
			raw = append(raw, data...)
			key := "evidence/" + family + ".safetensors"
			digest := sha256.Sum256(raw)
			for _, width := range []int{16 << 10, 64 << 10, repModelWindow} {
				mode := fmt.Sprintf("model-%d", width)
				t.Run(mode, func(t *testing.T) {
					ma4058Window = width
					dir, err := os.MkdirTemp(storeTmp, "store-")
                    mustOK(t, err)
                    t.Cleanup(func(){ if err:=os.RemoveAll(dir); err!=nil{t.Error(err)} })
                    l := &authLab{t:t,dir:dir,want:map[string][]byte{}}
                    l.open()
                    t.Cleanup(l.close)
                    mustOK(t,l.s.CreateBucket("b"))
					var actual syscall.Statfs_t
					mustOK(t, syscall.Statfs(l.dir, &actual))
					if actual.Type != 0xef53 {
						t.Fatalf("store was created on another filesystem: %#x", actual.Type)
					}

					a0, b0, c0 := ma4058Footprint(t, l.dir)
					l.put(key, raw)
					r := l.migrate(AuthPolicy{MinSaving: -100, MinRepGroup: 1, MaxDepth: 2, MaxBases: 2, AllowRep: true, NoZN7: true})
					if r.Admitted != 1 {
						t.Fatalf("forced model proof failed: %+v", r)
					}
					l.reclaim()
					l.close()
					l.open()
					rec, e := l.s.authLoad(digest)
					mustOK(t, e)
					if rec == nil || rec.Form != authFormRep || rec.Root == nil {
						t.Fatal("actual model root absent")
					}
					k, _, e := l.s.repTopCodec(rec.Root)
					mustOK(t, e)
					if k != repKindModel {
						t.Fatalf("expected kind-8, got %d", k)
					}
					rs := l.s.newRepSource(rec.Root.Descs, nil)
					defer rs.close()
					env := &repEnv{Src: rs, Limits: repProdLimits}
					call, e := env.open(rec.Root.Rep)
					mustOK(t, e)
					tensorCount := 0
					for i, m := range call.Rep.Members {
						if m.Role != repDerived {
							continue
						}
						ch, e := call.child(i)
						mustOK(t, e)
						recipe, e := repMDparseModelRecipe(ch.Rep)
						mustOK(t, e)
						if len(recipe.Ops) != 1 || recipe.Ops[0].Tag != repMDopPlanes || recipe.Ops[0].W != 2 || recipe.Ops[0].E != width/2 {
							t.Fatalf("unintended committed plane geometry: %+v", recipe)
						}
						tensorCount++
					}
					if tensorCount != 3 {
						t.Fatal("missing tensor recipes")
					}
					l.verifyOK("before signed holdout replay")
					a, b, c := ma4058Footprint(t, l.dir)
					l.s.SetAuthorityCache(0)
					type query struct{ at, n int }
					edge := []query{}
					scatter := []query{}
					dense := []query{{base + (128 << 10), 128 << 10}, {base + (512 << 10) - 2048, 384 << 10}, {base + (1 << 20), 192 << 10}}
					for _, off := range parts {
						for _, at := range []int{base + off, base + off + 2031, base + off + 32767, base + off + ((256 << 10) - 1)} {
							edge = append(edge, query{at, 4096})
						}
						for j := range 8 {
							scatter = append(scatter, query{base + off + (j*47383+781)%((512<<10)-4096), 4096})
						}
					}
					// Measure synchronous internal reads before opening any
					// signed HTTP connection in this fixture.
					workloads := []struct {
						name string
						qs   []query
					}{{"edges", edge}, {"scatter", scatter}, {"dense", dense}}
					for _, group := range workloads {
						var stored, chunks, logical atomic.Int64
						wanted := 0
						func() {
							repSourceObserver = func(st repReadStats, _ repCodecTrace) {
								stored.Add(st.StoredBytes)
								chunks.Add(st.Chunks)
								logical.Add(st.LogicalBytes)
							}
							defer func() { repSourceObserver = nil }()
							for _, q := range group.qs {
								if q.at+q.n > len(raw) {
									t.Fatal("range outside fixture")
								}
								_, _, got, e := l.s.GetObjectRange("b", key, byteRange{int64(q.at), int64(q.at + q.n - 1)})
								mustOK(t, e)
								if !bytes.Equal(got, raw[q.at:q.at+q.n]) {
									t.Fatalf("direct ranged replay differs at %d", q.at)
								}
								wanted += q.n
							}
						}()
						if stored.Load() == 0 || chunks.Load() == 0 {
							t.Fatal("ranged model instrumentation was bypassed")
						}
						t.Logf("MA4058 ranges family=%s window=%d workload=%s requested=%d stored=%d logical=%d chunks=%d", family, width, group.name, wanted, stored.Load(), logical.Load(), chunks.Load())
					}
					signed := gf2SignedReader(t, l)
					for _, group := range workloads {
						for _, q := range group.qs {
							if !bytes.Equal(signed(key, q.at, q.n), raw[q.at:q.at+q.n]) {
								t.Fatalf("signed range differs at %d", q.at)
							}
						}
					}
					if !bytes.Equal(signed(key, 0, 0), raw) {
						t.Fatal("different signed whole bytes")
					}
					t.Logf("MA4058 width family=%s mode=%s input=%d regular=%d alloc=%d files=%d", family, mode, len(raw), a-a0, b-b0, c-c0)
				})
			}
			t.Logf("MA4058 exact: %s offsets=%v", family, parts)
		})
	}
}
