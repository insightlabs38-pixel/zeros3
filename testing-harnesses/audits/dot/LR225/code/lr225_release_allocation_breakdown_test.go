package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type lr225Row struct {
	Files              int
	Logical, Allocated int64
}

func lr225Breakdown(t *testing.T, dir string) map[string]lr225Row {
	t.Helper()
	report := map[string]lr225Row{}
	e := filepath.WalkDir(dir, func(path string, ent fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ent.IsDir() || !ent.Type().IsRegular() {
			return nil
		}
		fi, e := ent.Info()
		if e != nil {
			return e
		}
		r, e := filepath.Rel(dir, path)
		if e != nil {
			return e
		}
		top, _, _ := strings.Cut(filepath.ToSlash(r), "/")
		if ext := filepath.Ext(r); ext == ".pack" {
			top = "native-packs"
		} else if !strings.Contains(r, string(filepath.Separator)) {
			top = "root-files"
		}
		stat, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("missing physical allocation")
		}
		p := report[top]
		p.Files++
		p.Logical += fi.Size()
		p.Allocated += stat.Blocks * 512
		report[top] = p
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return report
}
func TestLR225ReleaseAllocationBreakdown(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		a := lr222Read(t, root, row.a, row.ha)
		b := lr222Read(t, root, row.b, row.hb)
		for _, compile := range []bool{false, true} {
			for _, packSmall := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/compiled%t-packsmall%t", row.name, compile, packSmall), func(t *testing.T) {
					ctx, stop := context.WithTimeout(t.Context(), 75*time.Second)
					defer stop()
					l := newAuthLab(t)
					l.s.writeBinaryManifests = true
					l.put("versions/"+row.a, a)
					l.put("versions/"+row.b, b)
					if e := l.s.ensureFeature(agFeature); e != nil {
						t.Fatal(e)
					}
					p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
						Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true, CompiledTransforms: compile, PackSmall: packSmall}
					rep, e := l.s.AuthorityOptimize(ctx, p)
					if e != nil || rep.Failed != 0 {
						t.Fatal(e, rep.Changes)
					}
					if _, e = l.s.finishAuthorityArchivePlacement(ctx, 0, packSmall, 0); e != nil {
						t.Fatal(e)
					}
					l.close()
					l.open()
					l.exact("allocation breakdown release check")
					l.verifyOK("breakdown deep")
					total, pack, _ := fb13Allocation(t, l.dir)
					hist := lr225Breakdown(t, l.dir)
					var sum int64
					for _, row := range hist {
						sum += row.Allocated
					}
					if sum != total || hist["native-packs"].Allocated != pack {
						t.Fatal("charge mismatch", sum, total)
					}
					f := "cdc"
					r, e := l.s.authLoad(sha256.Sum256(b))
					if e != nil && !errors.Is(e, os.ErrNotExist) {
						t.Fatal(e)
					}
					if r != nil {
						f = authFormName(r.Form)
						if r.Root != nil {
							k, _, e := l.s.repTopCodec(r.Root)
							if e != nil {
								t.Fatal(e)
							}
							f = fmt.Sprintf("%s-%d", f, k)
						}
					}
					df0Log(t, "LR225", map[string]any{"family": row.name, "compiled": compile, "pack_small": packSmall, "native_alloc": total, "pack_alloc": pack,
						"root_kind": f, "buckets": hist, "candidate_seconds": rep.CandidateSeconds, "planned": rep.Planned})
				})
			}
		}
	}
}
