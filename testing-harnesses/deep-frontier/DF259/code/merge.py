#!/usr/bin/env python3
"""Merges zeros3.go of two branches of this group: each new section (16zz18-16zz21) for itself, then all the rest.
usage: merge.py BASE OURS THEIRS OUT   (git revisions; OUT a file). Conflicts stay marked; their number is the exit status."""
import re, subprocess, sys, tempfile
def show(r): return subprocess.run(['git', 'show', r + ':zeros3.go'], check=True, capture_output=True, text=True).stdout
BAR = '// ' + '=' * 77
def lift(s):
    out = {}
    for n in ('18', '19', '20', '21'):
        m = re.search(r'^// =+\n// 16zz' + n + r'\. ', s, re.M)
        if not m: continue
        end = re.compile(r'^// =+\n// (16zz\d+|\d+[a-z0-9]*)\. ', re.M).search(s, m.end())
        out[n] = s[m.start():end.start()]
        s = s[:m.start()] + s[end.start():]
    return s, out
def three(a, b, c):
    if a == b or b == c: return c if a == b else b
    if a == c: return b
    f = []
    for x in (b, a, c):
        t = tempfile.NamedTemporaryFile('w', suffix='.go', delete=False); t.write(x); t.close(); f.append(t.name)
    r = subprocess.run(['git', 'merge-file', '-p', '-L', 'ours', '-L', 'base', '-L', 'theirs', *f], capture_output=True, text=True)
    return r.stdout
v = [lift(show(r)) for r in sys.argv[1:4]]
rest = three(*(x[0] for x in v))
secs = ''
for n in ('18', '19', '20', '21'):
    l = [x[1].get(n, '') for x in v]
    secs += three(*l)
at = re.compile(r'^// =+\n// 17\. ', re.M).search(rest) or re.compile(r'^// =+\n// \d+\. CLI', re.M).search(rest)
i = at.start()
text = rest[:i] + secs + rest[i:]
open(sys.argv[4], 'w').write(text)
n = text.count('\n<<<<<<< ')
print(n, 'conflicts'); sys.exit(min(n, 99))
