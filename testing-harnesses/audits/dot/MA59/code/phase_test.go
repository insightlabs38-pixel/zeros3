package main

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sync"
	"testing"
	"time"
)

type ma59Stat struct {
	n, repeated, data, repeatedData, table, repeatedTable, ns, repeatedNS int64
}

var ma59Counters struct {
	sync.Mutex
	on   bool
	set  map[string]bool
	rows map[byte]ma59Stat
}

func ma59MemTable(x *dwDcoreIndex) int64 {
	if x == nil {
		return 0
	}
	return int64(len(x.table)) * 8
}

func ma59Multi(src []xdSrc, elapsed time.Duration, x *dwDcoreIndex) {
	var ids [][32]byte
	var size int64
	for _, a := range src {
		ids = append(ids, a.sha)
		size += int64(len(a.data))
	}
	ma59Observe('m', ids, size, elapsed, ma59MemTable(x))
}

func ma59Observe(kind byte, ids [][32]byte, data int64, elapsed time.Duration, table int64) {
	ma59Counters.Lock()
	defer ma59Counters.Unlock()
	if !ma59Counters.on {
		return
	}
	key := make([]byte, 1, 1+32*len(ids))
	key[0] = kind
	for _, sha := range ids {
		key = append(key, sha[:]...)
	}
	k := string(key)
	r := ma59Counters.rows[kind]
	r.n++
	r.data += data
	r.table += table
	r.ns += int64(elapsed)
	if ma59Counters.set[k] {
		r.repeated++
		r.repeatedData += data
		r.repeatedTable += table
		r.repeatedNS += int64(elapsed)
	}
	ma59Counters.set[k] = true
	ma59Counters.rows[kind] = r
}

func TestMA59Phases(t *testing.T) {
	fixtures := os.Getenv("MA59_FIXTURES")
	if fixtures == "" {
		t.Skip("set MA59_FIXTURES to the LR37 native fixture directory")
	}
	for _, c := range []struct{ family, discovery string }{
		{"text-wide", "region"}, {"binary-wide", "region"}, {"ladder-wide", "region"}, {"text-wide", "sketch"},
	} {
		t.Run(c.family+"/"+c.discovery, func(t *testing.T) {
			l := &authLab{t: t, dir: t.TempDir()}
			mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(fixtures, c.family))))
			// Drop only the copied fixture's preexisting, executable-specific plan metadata.
			mustOK(t, os.RemoveAll(filepath.Join(l.dir, rgPlanCacheDir)))
			l.open()
			defer l.close()
			p := df24Policy(OptimizePolicy{Profile: "mixed", Discovery: c.discovery}).norm()
			for _, mode := range []string{"uncached", "cold", "warm"} {
				if mode == "warm" {
					l.close()
					l.open()
				}
				q := p
				q.noPlanCache = mode == "uncached"
				g, err := l.s.rgBuild(t.Context(), q)
				mustOK(t, err)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				ma59Counters.Lock()
				ma59Counters.on, ma59Counters.set, ma59Counters.rows = true, map[string]bool{}, map[byte]ma59Stat{}
				ma59Counters.Unlock()
				var prof *os.File
				if out := os.Getenv("MA59_PHASE_PROFILES"); out != "" {
					prof, err = os.Create(filepath.Join(out, c.family+"-"+c.discovery+"-"+mode+".cpu"))
					mustOK(t, err)
					mustOK(t, pprof.StartCPUProfile(prof))
				}
				now := time.Now()
				err = g.generate(t.Context())
				ns := time.Since(now).Nanoseconds()
				if prof != nil {
					pprof.StopCPUProfile()
					mustOK(t, prof.Close())
				}
				runtime.ReadMemStats(&after)
				mustOK(t, err)
				t.Logf("MA59PHASE family=%s discovery=%s mode=%s generation_ns=%d alloc=%d encodes=%d work=%d sig=%x stats=%+v", c.family, c.discovery, mode, ns, after.TotalAlloc-before.TotalAlloc, g.encs, g.work, df24Sig(g), g.disc)
				if g.pc != nil {
					t.Logf("MA59REUSE mode=%s opts=%d/%d features=%d/%d", mode, g.pc.st.OptionHits, g.pc.st.OptionMisses, g.pc.st.FeatureHits, g.pc.st.FeatureMisses)
				}
				ma59Counters.Lock()
				ma59Counters.on = false
				for _, key := range []byte{'s', 'm', 'w'} {
					v := ma59Counters.rows[key]
					t.Logf("MA59INDEX kind=%c n=%d repeated=%d data=%d repeated_data=%d table=%d repeated_table=%d ns=%d repeated_ns=%d", key, v.n, v.repeated, v.data, v.repeatedData, v.table, v.repeatedTable, v.ns, v.repeatedNS)
				}
				ma59Counters.Unlock()
			}
		})
	}
}
