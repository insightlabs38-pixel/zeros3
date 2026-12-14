# trace_patch.py SRC DST: lab-only instrumentation of zeros3.go (never committed
# to the engine). Each cached remote read of at most 64 KiB prints one line to
# stderr: "DF98T len total_us owned pend_sent pend_unsent semwait_us hedged won unsent_reprices"
# (the first DF98 trace, raw/trace-t*.txt, split pending pages by speculative/demand owner instead).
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
				if rr := pg.run.Load(); rr != nil {
					ps++ // owned by a sent GET (prefetch, read-ahead or another reader's demand run)
				} else {
					pd++ // its fill has not sent a GET yet (disk-cache phase)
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
rep("""			return remoteHedgeUnsent, false, true""", """			df98NoRun.Add(1)
			return remoteHedgeUnsent, false, true""")
rep("""		h0, w0 := r.stats.Hedges.Load(), r.stats.HedgeWins.Load()""", """		h0, w0, nr0 := r.stats.Hedges.Load(), r.stats.HedgeWins.Load(), df98NoRun.Load()""")
rep("""r.stats.HedgeWins.Load()-w0)""", """r.stats.HedgeWins.Load()-w0, df98NoRun.Load()-nr0)""")
rep('DF98T %d %d %d %d %d %d %d %d\\n"', 'DF98T %d %d %d %d %d %d %d %d %d\\n"')
s += "\ntype df98SemWaitKey struct{}\n\nvar df98NoRun atomic.Int64\n"
open(sys.argv[2], "w").write(s)
# Second DF98 trace: how long a fill's disk-cache phase keeps its pages unsent
# ("DF98D us pages" when over 20 ms).
s2 = open(sys.argv[2]).read()
for a, b in (("""		// Pages the disk cache holds intact are published without a request.
		kept := owned[:0]""", """		// Pages the disk cache holds intact are published without a request.
		td, nd := time.Now(), len(owned)
		kept := owned[:0]"""), ("""		owned = kept
	}""", """		owned = kept
		if d := time.Since(td); d > 20*time.Millisecond {
			fmt.Fprintf(os.Stderr, "DF98D %d %d\\n", d.Microseconds(), nd)
		}
	}""")):
    assert s2.count(a) == 1, a[:50]
    s2 = s2.replace(a, b)
open(sys.argv[2], "w").write(s2)
