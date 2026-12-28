package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var noWriteStage2739 bool

func TestBacklogStageNoWrite2739(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, family := range []string{"engine", "Go", "Python"} {
		t.Run(family, func(t *testing.T) {
			var data [][]byte
			if family == "engine" {
				src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
				must(e)
				for i := 0; i < 1024; i++ {
					data = append(data, src[i*1024:(i+1)*1024])
				}
				git, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3820/tmp/full.pack")
				must(e)
				for i := 0; i < 8; i++ {
					data = append(data, git[(i+1)*32768:(i+2)*32768])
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
				t.Fatal("actual source count")
			}
			orig := map[[32]byte][]byte{}
			var batch []compactCandidate
			for _, v := range data {
				sum := sha256.Sum256(v)
				if _, ok := orig[sum]; ok {
					continue
				}
				orig[sum] = v
				batch = append(batch, compactCandidate{sum: sum, size: int64(len(v))})
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			path, ent, e := s.stagePack(tierWarm, batch, func(sum [32]byte) ([]byte, error) {
				v := orig[sum]
				if v == nil {
					return nil, fmt.Errorf("source absent")
				}
				return v, nil
			}, nil, newBlockCompressor(true, 0))
			must(e)
			info, e := s.publishPack(tierWarm, path, ent)
			must(e)
			for i, c := range batch {
				v := orig[c.sum]
				md := md5.Sum(v)
				m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(c.sum[:]), Length: int64(len(v))}}, int64(len(v)), c.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
				_, _, e = s.publish(publicationIntent{bucket: "fixture", key: fmt.Sprintf("source/%04d", i), man: m})
				must(e)
			}
			for _, reverse := range []bool{false, true} {
				selected := slices.Clone(batch)
				if reverse {
					slices.Reverse(selected)
				}
				for rep := 0; rep < 3; rep++ {
					var a, b [32]byte
					var ea, eb []packEntry
					for j := 0; j < 2; j++ {
						arm := (j + rep) % 2
						at := time.Now()
						if arm == 0 {
							path, ent, e := s.stagePackWithin(tierWarm, selected, s.casRead, nil, newBlockCompressor(true, 0), -1, nil, &a)
							must(e)
							physical, verified, e := verifyPackFile(path)
							must(e)
							if !slices.Equal(ent, verified) || physical.id != hex.EncodeToString(a[:]) {
								t.Fatal("native physical identity")
							}
							ea = ent
							must(os.Remove(path))
						} else {
							noWriteStage2739 = true
							path, ent, e := s.stagePackWithin(tierWarm, selected, s.casRead, nil, newBlockCompressor(true, 0), -1, nil, &b)
							noWriteStage2739 = false
							must(e)
							if path != "" {
								t.Fatal("reference wrote staging file")
							}
							eb = ent
						}
						t.Logf("actual family=%s reverse=%v rep=%d arm=%d elapsed=%s", family, reverse, rep, arm, time.Since(at))
					}
					if a != b || !slices.Equal(ea, eb) {
						t.Fatal("exact no-write body/index identity", family, reverse)
					}
					if !reverse && hex.EncodeToString(a[:]) != info.id {
						t.Fatal("native exact same original identity")
					}
					t.Logf("actual family=%s reverse=%v identity=%x existing=%v rows=%d", family, reverse, a, hex.EncodeToString(a[:]) == info.id, len(ea))
				}
			}
			for i, c := range batch {
				_, v, e := s.GetObject("fixture", fmt.Sprintf("source/%04d", i))
				must(e)
				if !bytes.Equal(v, orig[c.sum]) {
					t.Fatal("native original")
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
