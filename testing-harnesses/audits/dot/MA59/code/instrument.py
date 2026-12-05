"""Build the phase-counter variant, not a proposed production patch."""
import sys
from pathlib import Path
src, dst = map(Path, sys.argv[1:])
s = src.read_text()
def once(old, new):
    global s
    if s.count(old) != 1:
        raise RuntimeError((s.count(old), old))
    s = s.replace(old, new, 1)
once('x, err := dwDcoreBuildIndex([][]byte{b}, p)\n\t\tc.mu.Lock()',
     't59 := time.Now()\n\t\tx, err := dwDcoreBuildIndex([][]byte{b}, p)\n\t\tma59Observe(\'s\', [][32]byte{sha}, int64(len(b)), time.Since(t59), ma59MemTable(x))\n\t\tc.mu.Lock()')
once('} else {\n\t\t\tj.x, err = dwDcoreBuildIndex(xs, prm)\n\t\t}',
     '''} else {
			t59 := time.Now()
			j.x, err = dwDcoreBuildIndex(xs, prm)
			ma59Multi(j.srcs, time.Since(t59), j.x)
		}''')
start = s.index('func (g *rgGraph) memOpts(')
tail = s[s.index('// wparams',start):]
prior, s = s[:start], s[start:s.index('// wparams',start)]
once('x, err := dwDcoreBuildIndex(xs, prm)\n\t\t\tif err != nil',
     't59 := time.Now()\n\t\t\tx, err := dwDcoreBuildIndex(xs, prm)\n\t\t\tma59Multi(srcs, time.Since(t59), x)\n\t\t\tif err != nil')
s = prior+s+tail
once('idx, err := dwDcoreBuildWIndex(base, un.size, wp.Anchor, wp.Workers, &un.sha)\n\t\t\tif err != nil',
     '''t59 := time.Now()
			idx, err := dwDcoreBuildWIndex(base, un.size, wp.Anchor, wp.Workers, &un.sha)
			var bytes59 int64
			if idx != nil { bytes59 = int64(len(idx.table))*8 }
			ma59Observe('w', [][32]byte{un.sha}, un.size, time.Since(t59), bytes59)
			if err != nil''')
dst.write_text(s)
