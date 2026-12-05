package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"
)

type lr38Row struct {
	kind, lane, state      string
	key                    int
	size, ns, used, budget int64
}

var lr38Log struct {
	sync.Mutex
	ids  map[[32]byte]int
	rows []lr38Row
}

func lr38Event(kind string, sha [32]byte, lane, state string, size, ns, used, budget int64) {
	lr38Log.Lock()
	defer lr38Log.Unlock()
	if lr38Log.ids == nil {
		return
	}
	i, ok := lr38Log.ids[sha]
	if !ok {
		i = len(lr38Log.ids) + 1
		lr38Log.ids[sha] = i
	}
	lr38Log.rows = append(lr38Log.rows, lr38Row{kind, lane, state, i, size, ns, used, budget})
}
func TestLR38Capture(t *testing.T) {
	from, to := os.Getenv("LR38_FIXTURES"), os.Getenv("LR38_TRACES")
	if from == "" || to == "" {
		t.Skip("explicit trace and fixture dirs required")
	}
	reps, err := strconv.Atoi(os.Getenv("LR38_REPS"))
	mustOK(t, err)
	if reps < 1 || reps > 10 {
		t.Fatal("invalid repetition count")
	}
	procs := runtime.GOMAXPROCS(0)
	snapshot := func(out string) {
		t.Helper()
		lr38Log.Lock()
		defer lr38Log.Unlock()
		f, e := os.Create(out)
		mustOK(t, e)
		w := bufio.NewWriter(f)
		fmt.Fprintln(w, "event\tid\tphase\tstate\tbytes\tbuild_ns\tretained_bytes\tbudget")
		for _, row := range lr38Log.rows {
			fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%d\t%d\t%d\t%d\n", row.kind, row.key, row.lane, row.state, row.size, row.ns, row.used, row.budget)
		}
		mustOK(t, w.Flush())
		mustOK(t, f.Close())
		lr38Log.ids = nil
	}
	for _, c := range []struct {
		family, discovery string
		maxTargets        int64
	}{
		{"text-wide", "region", 0}, {"binary-wide", "region", 0}, {"ladder-wide", "region", 0},
		{"text-wide", "sketch", 0}, {"ladder-wide", "sketch", 0},
	} {
		t.Run(c.family+"/"+c.discovery, func(t *testing.T) {
			l := &authLab{t: t, dir: t.TempDir()}
			mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(from, c.family))))
			l.open()
			defer l.close()
			p := df24NoCache(df24Policy(OptimizePolicy{Profile: "mixed", Discovery: c.discovery})).norm()
			var first [32]byte
			for i := 0; i < reps; i++ {
				g, err := l.s.rgBuild(t.Context(), p)
				mustOK(t, err)
				runtime.GC()
				lr38Log.Lock()
				lr38Log.ids, lr38Log.rows = map[[32]byte]int{}, make([]lr38Row, 0, 8192)
				lr38Log.Unlock()
				tx := time.Now()
				mustOK(t, g.generate(t.Context()))
				elapsed := time.Since(tx)
				sig := df24Sig(g)
				if i == 0 {
					first = sig
				}
				if sig != first {
					t.Fatalf("graph changed: %x %x", sig, first)
				}
				tag := fmt.Sprintf("%s-%s-p%d-%d", c.family, c.discovery, procs, i+1)
				snapshot(filepath.Join(to, tag+".tsv"))
				t.Logf("LR38TRACE tag=%s generation_ns=%d encodes=%d work=%d sig=%x", tag, elapsed.Nanoseconds(), g.encs, g.work, sig)
				g.close()
			}
		})
	}
}
