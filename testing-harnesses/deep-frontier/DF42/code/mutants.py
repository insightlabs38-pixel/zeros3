#!/usr/bin/env python3
"""DF42 source mutants: each must make `go test -run TestDF42` fail. Run from the repository root; restores zeros3.go."""
import subprocess
good = open('zeros3.go').read()
M = {
 'M1 key omits pieces': ('h.Write(binary.AppendUvarint(b[:0], uint64(len(rec.Pieces))))\n\tfor _, p := range rec.Pieces {', 'h.Write(binary.AppendUvarint(b[:0], uint64(len(rec.Pieces))))\n\tfor _, p := range rec.Pieces[:0] {'),
 'M2 search off by one': ('return p.rel[i] > lo }) - 1\n', 'return p.rel[i] >= lo }) - 1\n\ti = max(i, 0)\n'),
 'M3 uncapped alias': ('b := p.data[d : int64(d)+n : int64(d)+n]', 'b := p.data[d : int64(d)+n]'),
 'M4 admit first sighting': ('if _, seen := c.ghost[k]; !seen && !scan {', 'if _, seen := c.ghost[k]; false && !seen && !scan {'),
 'M5 share leader failure': ('\t\tif fl.p != nil {\n\t\t\treturn fl.p, nil', '\t\tif fl.p != nil || true {\n\t\t\treturn fl.p, nil'),
 'M6 residual dropped': ('\t\t\t} else {\n\t\t\t\to.res = b', '\t\t\t} else {\n\t\t\t\to.res = nil'),
 'M7 no purge': ('\ts.xdprogs.purge()\n', ''),
 'M8 compile skips literal length': ('\t\t\tif int64(len(o.lit)) != o.n {\n\t\t\t\treturn nil\n\t\t\t}\n', ''),
 'M9 scan never detected': ('return ok && start > 0 && last == start', 'return false'),
 'M10 purge keeps scan history': ('\tc.next, c.ni = map[[32]byte]int64{}, 0\n', ''),
}
try:
    for name, (a, b) in M.items():
        assert good.count(a) == 1, name
        open('zeros3.go', 'w').write(good.replace(a, b))
        r = subprocess.run(['go', 'test', '-count=1', '-run', 'TestDF42', '.'], capture_output=True, text=True)
        print(name, 'KILLED' if r.returncode != 0 else 'SURVIVED')
finally:
    open('zeros3.go', 'w').write(good)
