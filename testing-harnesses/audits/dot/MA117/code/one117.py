"""Bound the encoder's reuse experiment to one canonical row directory."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index("rowByTables map[uint64]*repIXClassIndex")
j=s.index("\n",i)
s=s[:j]+"\n\tencodeSingleRow bool"+s[j:]
i=s.index("func (c *repCLCtx) rowIndexEx")
j=s.index("\n}\n",i)
sub=s[i:j]
k=sub.index("\n\thandles := make")
sub=sub[:k]+'''
	if c.encodeSingleRow { clear(c.rowByTables) }'''+sub[k:]
s=s[:i]+sub+s[j:]
i=s.index("func repCLEncodeAt(")
j=s.index("c.Auto = cfg.Auto",i)+len("c.Auto = cfg.Auto")
s=s[:j]+"\n\tc.encodeSingleRow = true"+s[j:]
i=s.index("func repCLEncodeAt(")
pre=s[:i];s=s[i:]
old='''		if key != lastKey {
			clearIndexes()
			lastKey = key
		}'''
assert s.count(old)==1
s=s.replace(old,'''		if key != lastKey {
			if s.Sp != repCLSpRow {clear(c.rowByTables)}
			clearIndexes()
			lastKey = key
		}''',1)
old='''	clearIndexes()
	if emitErr != nil'''
if old in s:
    s=s.replace(old,'''	clear(c.rowByTables)
	clearIndexes()
	if emitErr != nil''',1)
else:
    p=s.rindex('clearIndexes()')
    s=s[:p]+'clear(c.rowByTables)\n\t'+s[p:]
b.write_text(pre+s)
