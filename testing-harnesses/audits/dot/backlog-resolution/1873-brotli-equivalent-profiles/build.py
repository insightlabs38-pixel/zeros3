from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a=s.index('func hcBrotliz3Derive(');b=s.index('\nfunc hcBrotliz3_lgBlockCandidates(',a);old=s[a:b]
needle='for _, lb := range hcBrotliz3_lgBlockCandidates(q, tr.LgWin, stage) {'
assert old.count(needle)==1
new=old.replace(needle,needle+'''
       // On a stream shorter than the smallest input block, with the
       // same ring geometry, an other explicit block cannot change any
       // natural boundary. Stage 1 already tried this exact profile.
       if stage == 1 && len(body)<1<<16 && lb <= tr.LgWin {continue}
''')
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
Path(sys.argv[3]).write_text('package main\nimport "slices"\n'+old.replace('func hcBrotliz3Derive(', 'func stockBrotliDerive1873('))
