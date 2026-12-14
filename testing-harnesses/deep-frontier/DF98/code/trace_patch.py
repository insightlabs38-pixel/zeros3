# trace_patch.py SRC DST: lab-only instrumentation of zeros3.go (never committed
# to the engine). Each cached remote read of at most 64 KiB prints one line to
# stderr: "DF98T len total_us owned pend_spec pend_demand semwait_us hedged won".
import sys
s = open(sys.argv[1]).read()
def rep(a, b):
    global s
    assert s.count(a) == 1, a[:70]; s = s.replace(a, b)
rep("""	first, last := off/remotePageBytes, (off+int64(len(p))-1)/remotePageBytes
	pages, owned := r.acquire(key, first, last)""", """	first, last := off/remotePageBytes, (off+int64(len(p))-1)/remotePageBytes
	pages, owned := r.acquire(key, first, last)
	if len(p) <= 64<<10 {
		t0 := time.Now()
		ps, pd := 0, 0
		for _, pg := range pages {
			if !closedChan(pg.ready) && !slices.Contains(owned, pg.k.idx) {
				if rr := pg.run.Load(); rr != nil && rr.spec {
					ps++
				} else {
					pd++
				}
			}
		}
		h0, w0 := r.stats.Hedges.Load(), r.stats.HedgeWins.Load()
		sw := new(atomic.Int64)
		ctx = context.WithValue(ctx, df98SemWaitKey{}, sw)
		defer func() {
			fmt.Fprintf(os.Stderr, "DF98T %d %d %d %d %d %d %d %d\\n", len(p), time.Since(t0).Microseconds(), len(owned), ps, pd, sw.Load(), r.stats.Hedges.Load()-h0, r.stats.HedgeWins.Load()-w0)
		}()
	}""")
rep("""		if r.fills.startDemand() {
			r.fill(r.life, key, size, pages, owned, first, true)""", """		if r.fills.startDemand() {
			lctx := r.life
			if v := ctx.Value(df98SemWaitKey{}); v != nil {
				lctx = context.WithValue(lctx, df98SemWaitKey{}, v)
			}
			r.fill(lctx, key, size, pages, owned, first, true)""")
rep("""		select {
		case r.sem <- struct{}{}:
		case <-ctx.Done():
			if bg {""", """		ts := time.Now()
		select {
		case r.sem <- struct{}{}:
			if v, _ := ctx.Value(df98SemWaitKey{}).(*atomic.Int64); v != nil {
				v.Add(time.Since(ts).Microseconds())
			}
		case <-ctx.Done():
			if bg {""")
s += "\ntype df98SemWaitKey struct{}\n"
open(sys.argv[2], "w").write(s)
