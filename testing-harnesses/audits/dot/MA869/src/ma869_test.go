package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

type ma869FileBytes struct{ sizes, blocks, files int64 }

func ma869TotalFiles(t *testing.T, root string) ma869FileBytes {
	t.Helper()
	var out ma869FileBytes
	seen := map[[2]uint64]bool{}
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		if d.IsDir() {
			if rel == "tmp" || strings.HasPrefix(rel, "tmp"+string(filepath.Separator)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		s := f.Sys().(*syscall.Stat_t)
		key := [2]uint64{uint64(s.Dev), uint64(s.Ino)}
		if seen[key] {
			return nil
		}
		seen[key] = true
		out.sizes += f.Size()
		out.blocks += s.Blocks * 512
		out.files++
		return nil
	})
	mustOK(t, e)
	return out
}

func TestMA869VersionedSSTStorage(t *testing.T) {
	history := map[string][]string{}
	list, e := os.ReadFile("../inputs.tsv")
	mustOK(t, e)
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		a := strings.Split(line, "\t")
		if len(a) != 4 {
			t.Fatal("bad input ledger")
		}
		history[a[0]] = append(history[a[0]], a[2])
	}
	for _, fam := range []string{"jq", "nginx", "curl"} {
		tags := history[fam]
		if len(tags) != 3 {
			t.Fatal("need all three versions")
		}
		for _, sz := range []int{4096, 16384} {
			for _, mode := range []string{"cdc", "policy", "forced"} {
				t.Run(fam+"/"+strconv.Itoa(sz)+"/"+mode, func(t *testing.T) {
					l := newAuthLab(t)
					var payload int64
					for _, tag := range tags {
						b, e := os.ReadFile(fmt.Sprintf("../data/%s_%s_%d.sst", fam, tag, sz))
						mustOK(t, e)
						l.put(tag, b)
						payload += int64(len(b))
					}
					l.reclaim()
					report := func(phase string) {
						z := ma869TotalFiles(t, l.dir)
						s := repStoreBytes(t, l.s)
						a, e := l.s.AuthorityStatus()
						mustOK(t, e)
						t.Logf("MA869 family=%s block=%d mode=%s phase=%s n=%d input=%d files=%d apparent=%d ext4=%d chunk=%d authority=%d", fam, sz, mode, phase, len(l.want), payload, z.files, z.sizes, z.blocks, s.ChunkStoreFileBytes, a.Records)
					}
					report("baseline")
					if mode == "policy" {
						p := l.migrate(AuthPolicy{AllowRep: true, AllowDelta: false, MinSaving: .01})
						t.Logf("MA869 policy family=%s block=%d admitted=%d candidates=%d cdc=%d added=%d", fam, sz, p.Admitted, p.Objects, p.CDCBytes, p.AddedBytes)
					}
					if mode == "forced" {
						for _, key := range tags {
							data := l.want[key]
							root, _, e := l.s.repConstructAt(l.man(key), nil, nil, 0, true)
							mustOK(t, e)
							src := l.s.newRepSource(root.Descs, nil)
							call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
							mustOK(t, e)
							if call.Rep.Kind != repKindSST {
								t.Fatal("not native SST")
							}
							_, recipe, e := repSCsstRecipeAuditMA869(call)
							mustOK(t, e)
							src.close()
							d := sha256.Sum256(data)
							mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
							t.Logf("MA869 body key=%s block=%d recipe_blocks=%d groups=%d members=%d sha=%x", key, sz, len(recipe.Blocks), len(recipe.Groups), len(recipe.Digests), d)
						}
					}
					l.reclaim()
					l.exact("all retained")
					l.verifyOK("all retained")
					report("full")
					for _, key := range tags[:2] {
						mustOK(t, l.s.DeleteObject("b", key))
						payload -= int64(len(l.want[key]))
						delete(l.want, key)
					}
					keep := 0
					hp, e := l.s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
					mustOK(t, e)
					if hp.HistoricalSelected != 2 || hp.HistoricalExamined != 2 {
						t.Fatalf("planned expiry saw %d and selected %d historical versions", hp.HistoricalExamined, hp.HistoricalSelected)
					}
					mustOK(t, l.s.ApplyHistoryPrune(&hp))
					if hp.VersionsPruned != 2 {
						t.Fatalf("applied expiry retired %d versions, want 2", hp.VersionsPruned)
					}
					t.Logf("MA869 expiry family=%s block=%d mode=%s selected=%d pruned=%d", fam, sz, mode, hp.HistoricalSelected, hp.VersionsPruned)
					l.reclaim()
					l.offline(func() {})
					l.exact("latest after actual expiry and reopen")
					l.verifyOK("latest after cleanup")
					report("latest")
				})
			}
		}
	}
}
func repSCsstRecipeAuditMA869(c *repCall) ([]byte, *repSSRecipe, error) {
	b, e := repSCsstRecipe(c)
	if e != nil {
		return nil, nil, e
	}
	p, e := repSSParseRecipe(b, repStructuredSSTLimits())
	return b, p, e
}
