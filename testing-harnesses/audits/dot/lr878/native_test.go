package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

type lr878Kind struct {
	n                  int
	logical, allocated int64
}

func lr878Census(t *testing.T, root, label string) {
	t.Helper()
	paths, e := os.ReadDir(root)
	mustOK(t, e)
	hist := map[byte]lr878Kind{}
	var whole, wholePhysical int64
	counts := make([]int, 3)
	chunks := make([]int64, 3)
	logical := make([]int64, 3)
	for _, x := range paths {
		n := x.Name()
		if len(n) != 65 || x.IsDir() {
			continue
		}
		name := filepath.Join(root, n)
		b, e := os.ReadFile(name)
		mustOK(t, e)
		k, e := hex.DecodeString(n[1:])
		mustOK(t, e)
		if len(k) != 32 {
			t.Fatal("bad cache key name")
		}
		if _, good := rgPlanCacheOpen(b, n[0], [32]byte(k)); !good {
			t.Fatal("cache frame invalid", n)
		}
		hFile, e := os.OpenFile(name, os.O_RDWR, 0600)
		mustOK(t, e)
		mustOK(t, hFile.Sync())
		mustOK(t, hFile.Close())
		fi, e := x.Info()
		mustOK(t, e)
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			t.Fatal("missing physical block accounting")
		}
		size, blocks := int64(len(b)), st.Blocks*512
		if blocks <= 0 {
			t.Fatal("unexpected zero allocation", n)
		}
		h := hist[n[0]]
		h.n++
		h.logical += size
		h.allocated += blocks
		hist[n[0]] = h
		whole += size
		wholePhysical += blocks
		for j, limit := range []int64{512, 1024, 4096} {
			if size <= limit {
				counts[j]++
				chunks[j] += blocks
				logical[j] += size
			}
		}
	}
	if len(hist) < 3 || wholePhysical <= whole {
		t.Fatal("unexercised native census", hist, wholePhysical, whole)
	}
	var kinds []int
	for k := range hist {
		kinds = append(kinds, int(k))
	}
	sort.Ints(kinds)
	for _, k := range kinds {
		h := hist[byte(k)]
		t.Logf("LR878 kind=%c family=%s count=%d logical=%d allocated=%d", k, label, h.n, h.logical, h.allocated)
	}
	for j, limit := range []int{512, 1024, 4096} {
		packed := int64(0)
		if counts[j] > 0 {
			packed = (logical[j] + 41*int64(counts[j]) + 16 + 4095) &^ 4095
		}
		t.Logf("LR878_RESULT family=%s threshold=%d selected=%d total_loose=%d loose_selected=%d logical_selected=%d packed_selected=%d settled=%d", label, limit, counts[j], wholePhysical, chunks[j], logical[j], packed, wholePhysical-chunks[j]+packed)
	}
}
func TestLR878LongArchiveCacheCensus(t *testing.T) {
	root := os.Getenv("LR878_ROOT")
	for _, f := range []struct{ name, path string }{
		{"three", "ma3148"}, {"vue", "ma3178"},
	} {
		t.Run(f.name, func(t *testing.T) {
			fixtures := filepath.Join(root, f.path)
			r, e := os.ReadFile(filepath.Join(fixtures, "raw/manifest.tsv"))
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			last := map[string]string{}
			number := 0
			for _, line := range strings.Split(strings.TrimSpace(string(r)), "\n") {
				fields := strings.Split(line, "\t")
				if len(fields) != 4 || len(fields[2]) != 64 || !strings.HasPrefix(fields[0], f.name+"/") {
					t.Fatal("invalid fixture manifest")
				}
				if last[fields[0]] == fields[2] {
					continue
				}
				body, e := os.ReadFile(filepath.Join(fixtures, "tmp", "obj", fields[2]))
				mustOK(t, e)
				if fmt.Sprintf("%x", sha256.Sum256(body)) != fields[2] || strconv.Itoa(len(body)) != fields[3] {
					t.Fatal("fixture contents differed")
				}
				l.put(fields[0], body)
				last[fields[0]] = fields[2]
				number++
			}
			expected := 30
			if f.name == "vue" {
				expected = 100
			}
			if number < expected {
				t.Fatal("too few versions", number)
			}
			l.close()
			l.open()
			pol := OptimizePolicy{}
			cold := df24Graph(t, l.s, pol)
			if cold.pc == nil || cold.pc.st.Written == 0 || cold.encs == 0 {
				t.Fatal("cache did not generate")
			}
			want := df24Sig(cold)
			warm := df24Graph(t, l.s, pol)
			if df24Sig(warm) != want || warm.pc.st.OptionHits == 0 || warm.pc.st.Corrupt != 0 {
				t.Fatal("warm options changed or not exercised")
			}
			t.Logf("LR878 graph family=%s keys=%d versions=%d cache_writes=%d warm_option_hits=%d warm_encodes=%d exact=%x", f.name, len(last), number, cold.pc.st.Written, warm.pc.st.OptionHits, warm.encs, want)
			l.exact("census of warm optimizer cache")
			lr878Census(t, filepath.Join(l.dir, rgPlanCacheDir), f.name)
		})
	}
}
