"""Extract unchanged authority fixture code for isolated native checks.

Usage: extract-authority-fixture.py STOCK_TEST_DIR OUTPUT_TEST_GO
Pair with extract-signed-fixture.py and the stock engine under test.
Full upstream checks, race runs, and release qualification are separate.
"""
from pathlib import Path
import re,sys
root=Path(sys.argv[1]);dst=Path(sys.argv[2])
names={
 'zeros3_authority_test.go':('authLab','newAuthLab','open','close','offline','put','man','read','exact','migrate','verifyOK','reclaim','authCompactOpts','g1CDCSpecific'),
 'zeros3_b5_test.go':('b5Text','b5Mutate','b5Family','b5Live','b5Repack'),
 'zeros3_rep_test.go':('repReadAll','repCollectReader','repManifestOf'),
}
parts=['package main','import("bytes";"io";"math/rand/v2";"slices";"sync/atomic";"testing")']
decl='^(?:func(?: \\(l \\*authLab\\))?|type)'
for f,syms in names.items():
 s=(root/f).read_text()
 for sym in syms:
  m=re.search(decl+' '+sym+r'\b.*?^}',s,re.M|re.S)
  if not m:raise ValueError(f"missing stock fixture {f}:{sym}")
  parts.append(m.group(0))
s=(root/'zeros3_authority_test.go').read_text()
parts.append(re.search(r'^var g1Exempt atomic\.Bool$',s,re.M).group(0))
dst.write_text('\n\n'.join(parts)+'\n')
