#!/usr/bin/env python3
"""Exact source controls: release logical source references, and fixed windows."""
from argparse import ArgumentParser
from pathlib import Path

ap=ArgumentParser()
ap.add_argument("source",type=Path)
ap.add_argument("out",type=Path)
ap.add_argument("variant",choices=("logical","recycle","both"))
args=ap.parse_args()
s=args.source.read_text()
lo=s.index("type stagedRecord struct {")
hi=s.index("\n// publishPack verifies",lo)
part=s[lo:hi]
def rep(a,b):
    global part
    assert part.count(a)==1,(a,part.count(a))
    part=part.replace(a,b,1)
if args.variant in ("logical","both"):
    rep("data, payload []byte","payload []byte\n\tlogical int")
    rep("r.data, r.err = read(batch[lo+k].sum)\n\t\t\tif r.err != nil",
        """data, err := read(batch[lo+k].sum)
			r.logical, r.err = len(data), err
			if r.err != nil""")
    rep("comp.encode(r.data)","comp.encode(data)")
    rep("int64(len(record.data))","int64(record.logical)")
    rep("len(r.data), r.payload","r.logical, r.payload")
if args.variant in ("recycle","both"):
    rep("""prepare := func(lo, hi int) []stagedRecord {
		out := make([]stagedRecord, hi-lo)""","""prepare := func(lo int, out []stagedRecord) {
		hi := lo + len(out)""")
    rep("\n\t\treturn out\n\t}\n\ttype window", "\n\t}\n\ttype window")
    rep("""start := func(lo int) <-chan window {
		ch := make(chan window, 1)
		hi := windowEnd(lo)
		go func() { ch <- window{lo, prepare(lo, hi)} }()
		return ch
	}
	var pending <-chan window
	if len(batch) > 0 {
		pending = start(0)
	}
	for pending != nil {
		w := <-pending
		pending = nil""","""if len(batch) == 0 {
		return nil
	}
	// Each outstanding window owns one of two row arrays. The consumer
	// clears its array before it can be reused; payloads never cross windows.
	var windows [2][stageWindowRecords]stagedRecord
	ch := make(chan window, 1)
	start := func(lo, slot int) {
		hi := windowEnd(lo)
		out := windows[slot][:hi-lo]
		go func() {
			prepare(lo, out)
			ch <- window{lo, out}
		}()
	}
	pending, slot := true, 0
	start(0, slot)
	for pending {
		w := <-ch
		pending = false""")
    rep("pending = start(next)","slot ^= 1\n\t\t\tstart(next, slot)\n\t\t\tpending = true")
    assert part.count("if pending != nil {")==2
    part=part.replace("if pending != nil {","if pending {").replace("<-pending","<-ch")
    rep("\n\t\t}\n\t}\n\treturn nil\n}", "\n\t\t}\n\t\tclear(w.recs)\n\t}\n\treturn nil\n}")
args.out.write_text(s[:lo]+part+s[hi:])
