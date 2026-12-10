package main

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma855FileBytes struct{ sizes, blocks, files int64 }

func ma855TotalFiles(t *testing.T, root string) ma855FileBytes {
	t.Helper()
	var out ma855FileBytes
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

type ma855Archive struct{ name, wire string }

func TestMA855GitRetentionPrunedStorage(t *testing.T) {
	groups := map[string][]ma855Archive{}
	for _, family := range []string{"git", "libarchive"} {
		for _, prefix := range []string{"", "-h256"} {
			for _, wire := range []string{"ofs", "ref"} {
				groups["hash-paired"] = append(groups["hash-paired"], ma855Archive{family + prefix + "-" + wire, wire})
			}
		}
	}
	for _, family := range []string{"jq", "nginx", "curl"} {
		for _, wire := range []string{"ofs", "ref"} {
			groups["release-paired"] = append(groups["release-paired"], ma855Archive{"natural-" + family + "-" + wire, wire})
		}
	}
	for _, group := range []string{"hash-paired", "release-paired"} {
		fs := groups[group]
		for _, mode := range []string{"cdc", "native-policy"} {
			t.Run(group+"/"+mode, func(t *testing.T) {
				l := newAuthLab(t)
				var payload int64
				for _, q := range fs {
					b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + q.name + ".pack")
					mustOK(t, e)
					l.put(q.name, b)
					payload += int64(len(b))
				}
				before := time.Now()
				l.reclaim()
				report := func(phase string, selected int) {
					z := ma855TotalFiles(t, l.dir)
					s := repStoreBytes(t, l.s)
					a, e := l.s.AuthorityStatus()
					mustOK(t, e)
					t.Logf("MA855 group=%s mode=%s phase=%s live=%d input_B=%d files=%d file_bytes=%d block_bytes=%d chunk_file_bytes=%d author_records=%d selected_during_migration=%d forms=%v wall_ms=%d", group, mode, phase, len(l.want), payload, z.files, z.sizes, z.blocks, s.ChunkStoreFileBytes, a.Records, selected, a.ByForm, time.Since(before).Milliseconds())
				}
				report("initial-cdc", 0)
				before = time.Now()
				selected := 0
				switch mode {
				case "native-policy":
					rr := l.migrate(AuthPolicy{AllowRep: true, AllowDelta: false, MinSaving: .01})
					selected = rr.Admitted
					t.Logf("MA855 policy %s admitted=%d objects=%d cdc_basis=%d added=%d", group, rr.Admitted, rr.Objects, rr.CDCBytes, rr.AddedBytes)

				}
				l.reclaim()
				l.exact("all native Git retained")
				l.verifyOK("all native Git deep")
				report("all-reclaimed", selected)
				if mode == "native-policy" {
					for _, q := range fs {
						m := l.man(q.name)
						dig, e := decodeHexSHA256(m.ObjectSHA256)
						mustOK(t, e)
						r, e := l.s.authLoad(dig)
						mustOK(t, e)
						if r == nil || r.Root == nil {
							continue
						}
						src := l.s.newRepSource(r.Root.Descs, nil)
						c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(r.Root.Rep)
						mustOK(t, e)
						if c.Rep.Kind != repKindGit || len(c.Rep.Indexes) != 1 {
							t.Fatal("stored root did not use the native Git index")
						}
						table, e := readTable(c, len(c.Rep.Members), maxGitTable)
						mustOK(t, e)
						src.close()
						t.Logf("MA855 digest name=%s table=%x index=%x", q.name, sha256.Sum256(table), c.Rep.Indexes[0].Ref)
					}
				}
				before = time.Now()
				for _, q := range fs {
					if q.wire != "ofs" {
						continue
					}
					mustOK(t, l.s.DeleteObject("b", q.name))
					payload -= int64(len(l.want[q.name]))
					delete(l.want, q.name)
				}
				l.reclaim()
				l.exact("only native REF retained")
				l.verifyOK("retained REF deep")
				report("after-delete-history-live", selected)
				keep := 0
				plan, e := l.s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
				mustOK(t, e)
				mustOK(t, l.s.ApplyHistoryPrune(&plan))
				if plan.VersionsPruned < len(fs)/2 {
					t.Fatalf("expected deleted-pack versions to be retired, got %d", plan.VersionsPruned)
				}
				t.Logf("MA855 pruned group=%s mode=%s versions=%d", group, mode, plan.VersionsPruned)
				before = time.Now()
				l.reclaim()
				l.offline(func() {})
				l.exact("exact REF after genuine history prune and reopen")
				l.verifyOK("retention-pruned REF")
				report("after-history-prune", selected)
				if mode == "native-policy" {
					before = time.Now()
					reverted := 0
					for _, q := range fs {
						if q.wire != "ref" {
							continue
						}
						m := l.man(q.name)
						d, e := decodeHexSHA256(m.ObjectSHA256)
						mustOK(t, e)
						a, e := l.s.authLoad(d)
						mustOK(t, e)
						if a == nil {
							continue
						}
						mustOK(t, l.s.AuthorityRevert(d))
						reverted++
					}
					l.reclaim()
					l.offline(func() {})
					l.exact("explicit native CDC restoration")
					l.verifyOK("reverted REF deep")
					t.Logf("MA855 restored group=%s roots=%d", group, reverted)
					report("after-explicit-revert", selected)
				}

			})
		}
	}
}
