from pathlib import Path
import re
import sys
def receipt(name):
 text=Path(name).read_text()
 assert '\nPASS\n' in text,name
 rows=re.findall(r'\b(?:NATIVE,\d+(?:,\d+){7}|CONTROL,\d+,[0-9a-f]{64})',text)
 assert len(rows)==24, (name,len(rows))
 assert sum(r.startswith('CONTROL,') for r in rows)==12
 return rows
a,b=map(receipt,sys.argv[1:])
assert a==b,[(x,y) for x,y in zip(a,b) if x!=y]
print('12 commit-body SHA-256s and 12 complete native accounting vectors match')
print(*a,sep='\n')
