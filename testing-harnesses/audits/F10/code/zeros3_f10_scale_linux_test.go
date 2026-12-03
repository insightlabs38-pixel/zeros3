//go:build linux

package main

// F10 audit overlay (not part of the engine): scaling of an unchanged and a
// one-version optimizer pass with the plan cache, with I/O and a CPU profile
// per pass, and plan-cache behaviour across a simulated executable upgrade
// under a given budget. Generated families as in TestDF24Scale (b5Text,
// 192 KiB, 3 versions, b5Mutate): scaling only, not authentic data.
//
//	ZEROS3_F10_SCALE       comma list of family counts
//	ZEROS3_F10_UPGRADES    simulated executable upgrades after setup (default 0)
//	ZEROS3_F10_AFTER       unchanged passes after each upgrade (default 3)
//	ZEROS3_F10_PROFILE_DIR write unchanged-<n>.pprof there
//	ZEROS3_DF20_OUT        JSONL output (rows go through df20Emit)
//	ZEROS3_PLAN_CACHE      engine control: <MiB> budget (default 256)
import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestF10Scale(t *testing.T) {
	spec := os.Getenv("ZEROS3_F10_SCALE")
	if spec == "" {
		t.Skip("set ZEROS3_F10_SCALE")
	}
	upgrades := df19EnvInt("ZEROS3_F10_UPGRADES", 0)
	after := df19EnvInt("ZEROS3_F10_AFTER", 3)
	for _, f := range strings.Split(spec, ",") {
		n, err := strconv.Atoi(f)
		mustOK(t, err)
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			exe := 0
			setExe := func() {
				k := exe
				rgExecSum = func() ([32]byte, error) {
					return sha256.Sum256([]byte(fmt.Sprint("f10 scale executable ", k))), nil
				}
			}
			setExe()
			l := newAuthLab(t)
			for fam := range n {
				v := b5Text(uint64(9000+fam), 192<<10)
				for i := range 3 {
					l.put(fmt.Sprintf("f%03d", fam), v)
					v = b5Mutate(v, uint64(fam*100+i), 10)
				}
			}
			l.reclaim()
			df24Optimize(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
			l.reclaim()
			df24Optimize(t, l, OptimizePolicy{})
			run := func(mode string, prof bool) {
				var pf *os.File
				if d := os.Getenv("ZEROS3_F10_PROFILE_DIR"); prof && d != "" {
					pf, err = os.Create(filepath.Join(d, fmt.Sprintf("%s-%d.pprof", mode, n)))
					mustOK(t, err)
					mustOK(t, pprof.StartCPUProfile(pf))
				}
				io0, cpu, t0 := df20ReadIO(t), fb13CPU(), time.Now()
				rep, err := l.s.AuthorityOptimize(context.Background(), df24Policy(OptimizePolicy{}))
				mustOK(t, err)
				d := df20ReadIO(t).sub(io0)
				if pf != nil {
					pprof.StopCPUProfile()
					pf.Close()
				}
				var cacheBytes, cacheFiles int64
				if ents, err := os.ReadDir(filepath.Join(l.s.root, rgPlanCacheDir)); err == nil {
					for _, e := range ents {
						if info, err := e.Info(); err == nil {
							cacheBytes += info.Size()
							cacheFiles++
						}
					}
				}
				df20Emit(t, "F10_SCALE", map[string]any{"families": n, "contents": n * 3, "mode": mode, "exe": exe,
					"cpu_s": (fb13CPU() - cpu).Seconds(), "wall_s": time.Since(t0).Seconds(), "candidate_s": rep.CandidateSeconds,
					"search_s": rep.SearchSeconds, "encodes": rep.Encodes, "work_bytes": rep.WorkBytes, "io": d, "reuse": rep.Reuse,
					"dir_bytes": cacheBytes, "dir_files": cacheFiles, "budget_env": os.Getenv("ZEROS3_PLAN_CACHE")})
			}
			run("unchanged", true)
			for u := range upgrades {
				exe++
				setExe()
				for i := range after {
					run(fmt.Sprintf("upgrade%d-pass%d", u+1, i+1), false)
				}
			}
		})
	}
}
