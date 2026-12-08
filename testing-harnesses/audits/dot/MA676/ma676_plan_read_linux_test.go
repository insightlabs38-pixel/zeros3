package main

import (
	"bytes"
	"compress/flate"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA676WarmNativePlans(t *testing.T) {
	l := df24Lab(t)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	cold := df24Graph(t, l.s, OptimizePolicy{})
	if cold.pc == nil || cold.pc.st.Written == 0 {
		t.Fatal("missing native warm plan seed")
	}
	poolRead676 = os.Getenv("MA676_MODE") == "pooled"
	defer func() { poolRead676 = false }()
	prior := df24Graph(t, l.s, OptimizePolicy{})
	if prior.pc.st.OptionHits == 0 || prior.pc.st.OptionMisses != 0 || df24Sig(prior) != want {
		t.Fatal("seed did not go warm")
	}
	const trials = 20
	var allocated, objects, ns int64
	for range trials {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		g := df24Graph(t, l.s, OptimizePolicy{})
		ns += time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&b)
		allocated += int64(b.TotalAlloc - a.TotalAlloc)
		objects += int64(b.Mallocs - a.Mallocs)
		if g.pc.st.OptionMisses != 0 || g.pc.st.OptionHits != prior.pc.st.OptionHits || g.pc.st.Written != 0 || df24Sig(g) != want {
			t.Fatalf("warm path changed: %+v", g.pc.st)
		}
	}
	t.Logf("MA676 mode=%s plan=%x trials=%d option_hits_each=%d alloc=%d objects=%d ns=%d exact=true", os.Getenv("MA676_MODE"), want, trials, prior.pc.st.OptionHits, allocated, objects, ns)
}

func TestMA676PooledInflateResetsAfterFailure(t *testing.T) {
	poolRead676 = true
	defer func() { poolRead676 = false }()
	for i := range 64 {
		payload := genRandomBytes(int64(676+i), 91+i*997)
		var z bytes.Buffer
		w, _ := flate.NewWriter(&z, flate.BestSpeed)
		_, e := w.Write(payload)
		mustOK(t, e)
		mustOK(t, w.Close())
		compressed := z.Bytes()
		if _, e := readPlanPayload676(compressed[:len(compressed)-2]); e == nil {
			t.Fatal("torn stream accepted")
		}
		got, e := readPlanPayload676(compressed)
		mustOK(t, e)
		if !bytes.Equal(got, payload) {
			t.Fatal("prior failed stream tainted next reader")
		}
	}
}
