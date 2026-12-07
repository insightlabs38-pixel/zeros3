#!/usr/bin/env python3
"""Shift zeros3.go's Source map entries after inserting the F24-001 block.
usage: tocshift.py zeros3.go   (run once, after applying the logic-only patch)"""
import re, sys
p = sys.argv[1]
L = open(p).read().split('\n')
ins = next(i + 1 for i, l in enumerate(L) if 'ZeroS3 keeps native history but not the S3 Versioning API (section 7c):' in l)
added = 16
start = next(i for i, l in enumerate(L) if re.match(r'^//\s*Source map\s*$', l))
n = 0
for i in range(start, len(L)):
    if L[i].startswith('package '):
        break
    m = re.match(r'^(//\s+)(\d+)(\s+\S.*)$', L[i])
    if m and int(m.group(2)) > ins:
        old, new = m.group(2), str(int(m.group(2)) + added)
        pre = m.group(1)
        if len(new) > len(old) and pre.endswith(' ' * (len(new) - len(old) + 1)):
            pre = pre[:len(pre) - (len(new) - len(old))]
        L[i] = pre + new + m.group(3)
        n += 1
open(p, 'w').write('\n'.join(L))
print(f'block at line {ins}: shifted {n} Source map entries by {added}')
