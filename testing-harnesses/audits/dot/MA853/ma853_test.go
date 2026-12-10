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

type ma853FileBytes struct{ sizes, blocks, files int64 }

func ma853TotalFiles(t *testing.T, root string) ma853FileBytes {
	t.Helper()
	var out ma853FileBytes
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

type ma853Archive struct{ name, wire string }

func TestMA853GitReclaimedStorage(t *testing.T) {
	groups := map[string][]ma853Archive{}
	for _, family := range []string{"git", "libarchive"} {
		for _, prefix := range []string{"", "-h256"} {
			for _, wire := range []string{"ofs", "ref"} {
				groups["hash-paired"] = append(groups["hash-paired"], ma853Archive{family + prefix + "-" + wire, wire})
			}
		}
	}
	for _, family := range []string{"jq", "nginx", "curl"} {
		for _, wire := range []string{"ofs", "ref"} {
			groups["release-paired"] = append(groups["release-paired"], ma853Archive{"natural-" + family + "-" + wire, wire})
		}
	}
	for _, group := range []string{"hash-paired", "release-paired"} {
		fs := groups[group]
		for _, mode := range []string{"cdc", "native-policy", "forced-proven"} {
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
					z := ma853TotalFiles(t, l.dir)
					s := repStoreBytes(t, l.s)
					a, e := l.s.AuthorityStatus()
					mustOK(t, e)
					t.Logf("MA853 group=%s mode=%s phase=%s live=%d input_B=%d files=%d file_bytes=%d block_bytes=%d chunk_file_bytes=%d author_records=%d selected_during_migration=%d forms=%v wall_ms=%d", group, mode, phase, len(l.want), payload, z.files, z.sizes, z.blocks, s.ChunkStoreFileBytes, a.Records, selected, a.ByForm, time.Since(before).Milliseconds())
				}
				report("initial-cdc", 0)
				before = time.Now()
				selected := 0
				switch mode {
				case "native-policy":
					rr := l.migrate(AuthPolicy{AllowRep: true, AllowDelta: false, MinSaving: .01})
					selected = rr.Admitted
					t.Logf("MA853 policy %s admitted=%d objects=%d cdc_basis=%d added=%d", group, rr.Admitted, rr.Objects, rr.CDCBytes, rr.AddedBytes)
				case "forced-proven":
					for _, q := range fs {
						b := l.want[q.name]
						m := l.man(q.name)
						root, _, e := l.s.repConstructAt(m, nil, nil, 0, true)
						mustOK(t, e)
						src := l.s.newRepSource(root.Descs, nil)
						c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
						mustOK(t, e)
						if c.Rep.Kind != repKindGit {
							t.Fatal("not native Git")
						}
						src.close()
						d := sha256.Sum256(b)
						mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
						selected++
					}
				}
				l.reclaim()
				l.exact("all native Git retained")
				l.verifyOK("all native Git deep")
				report("all-reclaimed", selected)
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
				report("ref-only-reclaimed", selected)
			})
		}
	}
}
