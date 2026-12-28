package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogPresetRepeat2717(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, family := range []string{"Go", "Python", "engine-slices"} {
		t.Run(family, func(t *testing.T) {
			var data [][]byte
			if family == "engine-slices" {
				src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
				must(e)
				for i := 0; i < 1024; i++ {
					data = append(data, src[i*1024:(i+1)*1024])
				}
			} else {
				root, ext := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src", ".go"
				if family == "Python" {
					root, ext = "/opt/codex/runtimes/codex-primary-runtime/dependencies/python/lib/python3.12", ".py"
				}
				must(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if len(data) >= 1024 {
						return filepath.SkipAll
					}
					if !d.Type().IsRegular() || filepath.Ext(p) != ext {
						return nil
					}
					v, e := os.ReadFile(p)
					if e != nil {
						return e
					}
					if len(v) >= 128 && len(v) <= packPresetMaxRecord {
						data = append(data, v)
					}
					return nil
				}))
			}
			if len(data) < 600 {
				t.Fatal("actual files", len(data))
			}
			originals := map[[32]byte][]byte{}
			var batch []compactCandidate
			for _, v := range data {
				sum := sha256.Sum256(v)
				if _, ok := originals[sum]; ok {
					continue
				}
				originals[sum] = v
				batch = append(batch, compactCandidate{sum: sum, size: int64(len(v))})
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			type row struct {
				sum, payload    [32]byte
				codec           byte
				logical, stored uint32
			}
			type result struct {
				rows              []row
				id                string
				size              int64
				preset, dict, ref int
			}
			makeArm := func(read func([32]byte) ([]byte, error), publish bool) (result, error) {
				at := time.Now()
				path, entries, e := s.stagePack(tierWarm, batch, read, nil, newBlockCompressor(true, 0))
				if e != nil {
					return result{}, e
				}
				var r result
				info, _, e := verifyPackFileWhile(path, func(x packEntry, v, z []byte) bool {
					r.rows = append(r.rows, row{x.sha, sha256.Sum256(z), x.codec, x.logical, x.stored})
					if x.codec == packCodecPreset {
						r.preset++
					}
					if x.codec == packCodecPresetDict {
						r.dict++
					}
					if isRelRecord(x.codec) {
						r.ref++
					}
					if original, ok := originals[x.sha]; ok && !bytes.Equal(v, original) {
						t.Fatal("native original mismatch")
					}
					return true
				})
				if e != nil {
					return result{}, e
				}
				r.id = info.id
				r.size = info.size
				if publish {
					_, e = s.publishPack(tierWarm, path, entries)
				} else {
					e = os.Remove(path)
				}
				t.Logf("actual family=%s published=%v rows=%d preset=%d dict=%d ref=%d physical=%d id=%s elapsed=%s", family, publish, len(r.rows), r.preset, r.dict, r.ref, r.size, r.id, time.Since(at))
				return r, e
			}
			a, e := makeArm(func(sum [32]byte) ([]byte, error) {
				v := originals[sum]
				if v == nil {
					return nil, fmt.Errorf("source absent")
				}
				return v, nil
			}, true)
			must(e)
			b, e := makeArm(s.casRead, false)
			must(e)
			same := len(a.rows) == len(b.rows)
			if same {
				for i := range a.rows {
					if a.rows[i] != b.rows[i] {
						same = false
						break
					}
				}
			}
			t.Logf("actual family=%s same ordered stored records=%v same physical identity=%v", family, same, a.id == b.id)
			for i, x := range batch {
				v := originals[x.sum]
				md := md5.Sum(v)
				k := fmt.Sprintf("source/%04d", i)
				m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(x.sum[:]), Length: int64(len(v))}}, int64(len(v)), x.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
				_, _, e = s.publish(publicationIntent{bucket: "fixture", key: k, man: m})
				must(e)
				_, out, e := s.GetObject("fixture", k)
				must(e)
				if !bytes.Equal(v, out) {
					t.Fatal("native body", i)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
