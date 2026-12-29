package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
)

func TestBacklogNativeALPRestartableControl3845(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3188/out/result.json")
	must(e)
	var manifest struct{ Sources []struct{ File, SHA string } }
	must(json.Unmarshal(raw, &manifest))
	type source struct {
		name, path, sha string
		b               []byte
		id              [32]byte
	}
	src := []source{{name: "alp_extended.zstd.parquet", path: "/workspace/scratch/59970b1bf780/zs-alp3157/alp_extended.zstd.parquet", sha: "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0"}}
	for _, x := range manifest.Sources {
		src = append(src, source{name: x.File, path: filepath.Join("/workspace/scratch/59970b1bf780/zs-alp-holdout3188", x.File), sha: x.SHA})
	}
	if len(src) != 4 {
		t.Fatal("four exact sources")
	}
	for i := range src {
		b, e := os.ReadFile(src[i].path)
		must(e)
		id := sha256.Sum256(b)
		if fmt.Sprintf("%x", id) != src[i].sha || len(b) < 97 {
			t.Fatal("actual source")
		}
		src[i].b = b
		src[i].id = id
	}
	profiles := []struct {
		name     string
		compress bool
		log      uint8
		native   bool
	}{{"raw", false, 0, false}, {"auto", true, 0, false}, {"restart4KiB", true, 12, false}, {"restart16KiB", true, 14, false}, {"restart64KiB", true, 16, false}, {"native16KiB", true, 14, true}}
	for _, sub := range [][]int{{0, 1, 2, 3}, {1, 2, 3}} {
		for _, p := range profiles {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			comp := newBlockCompressor(p.compress, p.log)
			if p.native {
				comp.native = true
			}
			b, e := s.newPackBuilder(tierHot, comp, len(sub))
			must(e)
			order := append([]int(nil), sub...)
			sort.Slice(order, func(i, j int) bool { return bytes.Compare(src[order[i]].id[:], src[order[j]].id[:]) < 0 })
			for _, i := range order {
				b.Add(src[i].id, src[i].b)
			}
			path, ent, e := b.Finish()
			must(e)
			info, e := s.publishPack(tierHot, path, ent)
			must(e)
			if len(ent) != len(sub) {
				t.Fatal("pack row count")
			}
			st, e := os.Stat(info.path)
			must(e)
			alloc := int64(0)
			if f, ok := st.Sys().(*syscall.Stat_t); ok {
				alloc = f.Blocks * 512
			}
			stored := st.Size()
			by := map[[32]byte]byte{}
			for _, e := range ent {
				by[e.sha] = e.codec
			}
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			var whole, selected int64
			fallbacks := 0
			blocked := 0
			for _, i := range sub {
				x := src[i]
				all, e := s.casRead(x.id)
				must(e)
				if !bytes.Equal(all, x.b) || sha256.Sum256(all) != x.id {
					t.Fatal("native raw complete source")
				}
				whole += int64(len(all))
				codec := by[x.id]
				if isBlockedCodec(codec) {
					blocked++
				}
				var logical int64
				var falls int
				for _, off := range []int64{0, int64(len(x.b) / 2), int64(len(x.b) - 97)} {
					v, at, full, e := s.casReadSpan(x.id, int64(len(x.b)), off, 97, nil)
					must(e)
					if at > off || off-at+97 > int64(len(v)) || !bytes.Equal(v[off-at:off-at+97], x.b[off:off+97]) {
						t.Fatal("exact span")
					}
					if full {
						if sha256.Sum256(v) != x.id {
							t.Fatal("fallback SHA")
						}
						falls++
					}
					logical += int64(len(v))
				}
				selected += logical
				fallbacks += falls
				t.Logf("actual scope=%v profile=%s source=%s codec=%d sourceBytes=%d threeSelected=%d fallback=%d", sub, p.name, x.name, codec, len(x.b), logical, falls)
			}
			must(s.Close())
			if p.name == "auto" {
				want := int64(268838)
				if len(sub) == 3 {
					want = 105357
				}
				if stored != want {
					t.Fatal("same actual 3809 raw pack", stored, want)
				}
			}
			t.Logf("actual scope=%v profile=%s stored=%d allocated=%d wholeLogical=%d threeSelectedLogical=%d blocked=%d wholeFallback=%d", sub, p.name, stored, alloc, whole, selected, blocked, fallbacks)
		}
	}
}
