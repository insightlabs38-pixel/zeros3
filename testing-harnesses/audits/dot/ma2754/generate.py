from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x='''	sealed  bool
	live    int64    // bytes of frames that decide their content'''
y='''	sealed  bool
	hasTomb bool     // a live-looking group can still hold discardable tombstones
	live    int64    // bytes of frames that decide their content
	frameBytes int64 // accumulated data/tomb frame bytes, not seal metadata'''
assert s.count(x)==1
s=s.replace(x,y)
x='''	for _, e := range ents {
		if prev, ok := x.win[e.sha]; ok {'''
y='''	for _, e := range ents {
		g.frameBytes += e.loc.n
		g.hasTomb = g.hasTomb || e.loc.kind == agTombFrame
		if prev, ok := x.win[e.sha]; ok {'''
assert s.count(x)==1
s=s.replace(x,y)
x='''		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {'''
y='''		if g.sealed && agCompactLive <= 1 && !g.hasTomb && g.frameBytes > 0 &&
			g.live == g.frameBytes && g.frameBytes >= agTargetBytes-agHeaderLen {
			// Full of deciding record frames. Rewriting it just
			// recreates the seal that depressed the utilization.
			// Keep the explicit forced-compaction mode above 100%.
			continue
		}
		if g.sealed && float64(g.live) < agCompactLive*float64(g.end-agHeaderLen) {'''
assert s.count(x)==1
Path(sys.argv[2]).write_text(s.replace(x,y))
