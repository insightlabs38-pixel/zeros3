import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();a=old.index('func scanJournalGroups(');b=old.index('\nfunc ',a+1)
f=old[a:b];needle='group = make([]byte, 0, size)'
assert f.count(needle)==1
g=f.replace(needle,'group = make([]byte, 0, max(size, min(maxJournalGroup, cap(group)+cap(group)/2)))')
new=old[:a]+g+old[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
# Preserve exact pre-change scanner independently for native measurement.
header=pathlib.Path(p.parent/'3765/stock_oracle_test.go').read_text().split('func ',1)[0]
p.joinpath('stock_oracle_test.go').write_text(header+f.replace('func scanJournalGroups(','func scanJournalGroupsStock3802(',1)+'\n')
