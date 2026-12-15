package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
)

func ma4056Footprint(t *testing.T, dir string) (regular, blocks, files int64) {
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

func TestMA4056ActiveModelExt4(t *testing.T) {
	storeTmp := os.Getenv("ZEROS3_AUDIT_EXT4_TMP")
	if storeTmp == "" {
		t.Fatal("missing explicit ext4 fixture root")
	}
	var fsInfo syscall.Statfs_t
	mustOK(t, syscall.Statfs(storeTmp, &fsInfo))
	if fsInfo.Type != 0xef53 {
		t.Fatalf("fixture backing must be ext-family, got %#x", fsInfo.Type)
	}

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
			for _, mode := range []string{"cdc", "model"} {
				t.Run(mode, func(t *testing.T) {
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

					a0, b0, c0 := ma4056Footprint(t, l.dir)
					l.put(key, raw)
					if mode == "model" {
						r := l.migrate(AuthPolicy{MinSaving: -100, MinRepGroup: 1, MaxDepth: 2, MaxBases: 2, AllowRep: true, NoZN7: true})
						if r.Admitted != 1 {
							t.Fatalf("forced model proof failed: %+v", r)
						}
					}
					l.reclaim()
					l.close()
					l.open()
					rec, e := l.s.authLoad(digest)
					mustOK(t, e)
					if mode == "cdc" && rec != nil {
						t.Fatal("CDC control unexpectedly has authority")
					}
					if mode == "model" {
						if rec == nil || rec.Form != authFormRep || rec.Root == nil {
							t.Fatal("actual model root absent")
						}
						k, _, e := l.s.repTopCodec(rec.Root)
						mustOK(t, e)
						if k != repKindModel {
							t.Fatalf("expected kind-8, got %d", k)
						}
					}
					l.verifyOK("before signed holdout replay")
					a, b, c := ma4056Footprint(t, l.dir)
					l.s.SetAuthorityCache(0)
					const n = 4096
					var offsets []int
					for _, off := range parts {
						for _, at := range []int{base + off, base + off + 2031, base + off + 32767, base + off + ((256 << 10) - 1)} {
							if at+n > len(raw) {
								t.Fatalf("invalid range for %s", key)
							}
							offsets = append(offsets, at)
						}
					}
					var stored, logical, chunks atomic.Int64
					func() {
						repSourceObserver = func(st repReadStats, _ repCodecTrace) {
							stored.Add(st.StoredBytes)
							logical.Add(st.LogicalBytes)
							chunks.Add(st.Chunks)
						}
						defer func() { repSourceObserver = nil }()
						for _, at := range offsets {
							_, _, got, e := l.s.GetObjectRange("b", key, byteRange{int64(at), int64(at + n - 1)})
							mustOK(t, e)
							if !bytes.Equal(got, raw[at:at+n]) {
								t.Fatalf("direct ranged replay differs at %d", at)
							}
						}
					}()
					if mode == "model" && stored.Load() == 0 {
						t.Fatal("ranged model instrumentation was bypassed")
					}
					signed := gf2SignedReader(t, l)
					if !bytes.Equal(signed(key, 0, 0), raw) {
						t.Fatal("different signed whole bytes")
					}
					for _, at := range offsets {
						if !bytes.Equal(signed(key, at, n), raw[at:at+n]) {
							t.Fatalf("signed range differs at %d", at)
						}
					}
					wanted := n * len(offsets)
					t.Logf("MA4056 baseline family=%s mode=%s input=%d regular=%d alloc=%d files=%d range_requested=%d codec_source_bytes=%d source_logical_bytes=%d source_chunks=%d", family, mode, len(raw), a-a0, b-b0, c-c0, wanted, stored.Load(), logical.Load(), chunks.Load())
				})
			}
			t.Logf("MA4056 exact: %s offsets=%v", family, parts)
		})
	}
}
