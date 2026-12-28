package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBacklogNativeFileReferenceEconomics3139(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var r struct {
		SourceSHA map[string]string `json:"source_sha"`
		Modes     []struct {
			Mode, File string
			WireSHA    string `json:"wire_sha"`
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3138/out/result.json")
	must(e)
	must(json.Unmarshal(p, &r))
	sources := map[string][]byte{}
	for p, h := range r.SourceSHA {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cog-history3110", p))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source identity")
		}
		sources[p] = b
	}
	measure := func(s *Store) (pack, whole int64) {
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
		must(e)
		must(filepath.WalkDir(s.root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				i, e := d.Info()
				if e != nil {
					return e
				}
				n := i.Sys().(*syscall.Stat_t).Blocks * 512
				whole += n
				if filepath.Ext(p) == ".pack" {
					pack += n
				}
			}
			return nil
		}))
		return
	}
	for _, x := range r.Modes {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-file-reference3138", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			t.Fatal("actual Parquet source")
		}
		for arm := 0; arm < 2; arm++ {
			// Inline may stand alone. Pointer/hybrid arm0 is only the representation's
			// bytes, explicitly not a complete materialized dataset without sources.
			s, e := OpenStore(t.TempDir())
			must(e)
			must(s.CreateBucket("family"))
			if arm == 1 {
				for _, k := range []string{"v0.tif", "v1.tif", "v2.tif"} {
					_, e = s.PutObject("family", k, sources[k], "application/octet-stream", nil)
					must(e)
				}
			}
			bp, bw := measure(s)
			_, e = s.PutObject("family", x.File, b, "application/octet-stream", nil)
			must(e)
			ap, aw := measure(s)
			_, got, e := s.GetObject("family", x.File)
			must(e)
			if !bytes.Equal(got, b) {
				t.Fatal("exact actual representation")
			}
			if arm == 1 {
				for k, w := range sources {
					_, got, e = s.GetObject("family", k)
					must(e)
					if !bytes.Equal(got, w) {
						t.Fatal("exact retained source")
					}
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual FILE-model mode=%s retained-source=%t basepack=%d basewhole=%d finalpack=%d finalwhole=%d marginalpack=%d marginalwhole=%d", x.Mode, arm == 1, bp, bw, ap, aw, ap-bp, aw-bw)
			must(s.Close())
		}
	}
}
