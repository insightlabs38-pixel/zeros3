"""Keep a failed shared read from becoming a durable negative pair result."""
import sys
from pathlib import Path
src, dst = map(Path, sys.argv[1:])
s = src.read_text()
start, end = s.index('func (g *rgGraph) memOptsPar('), s.index('// memOpts encodes')
a = s[start:end]
for old,new in [
    ('// A failed target read leaves every job without trials (their empty option lists are cached, as serially).',
     '// A failed target read leaves all uncached jobs without evidence; do not cache those empty results.'),
    ('var target []byte\n\tif len(run)', 'var target []byte\n\ttargetFailed := false\n\tif len(run)'),
    ('if err != nil {\n\t\t\trun = nil', 'if err != nil {\n\t\t\ttargetFailed = true\n\t\t\trun = nil'),
    ('if j.cache && j.gaps == 0 {', 'if j.cache && j.gaps == 0 && !targetFailed {'),
]:
    assert a.count(old)==1, old
    a = a.replace(old,new,1)
s = s[:start]+a+s[end:]
start, end = s.index('func (g *rgGraph) sparseOpts('), s.index('// rgPairJob is')
a = s[start:end]
old = 'if terr != nil {\n\t\t\t\treturn nil\n\t\t\t}'
assert a.count(old) == 1
a = a.replace(old, 'if terr != nil {\n\t\t\t\treturn errRGIncompletePair\n\t\t\t}')
a = a.replace('// pairOpts adds', '// errRGIncompletePair says a pair has no conclusion, not proof of no options.\nvar errRGIncompletePair = errors.New("optimizer: incomplete pair read")\n\n// pairOpts adds')
old = '}); err != nil {\n\t\treturn err\n\t}'
assert a.count(old) == 1
a = a.replace(old, '}); err != nil {\n\t\tif err == errRGIncompletePair {\n\t\t\treturn nil\n\t\t}\n\t\treturn err\n\t}')
dst.write_text(s[:start]+a+s[end:])

