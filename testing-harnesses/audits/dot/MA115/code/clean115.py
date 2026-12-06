from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
methods=('func (c *repCLCtx) strCol(', 'func (c *repCLCtx) blobCol(', 'func (c *repCLCtx) refKey(', 'func (c *repCLCtx) codedKey(', 'func (c *repCLCtx) simpleKey(', 'func repCLu32(')
marker='// Port source: zeros3-z3/clrz3/ident.go'
for sym in methods:
 i=s.index(sym)
 lo=s.rfind(marker,0,i)
 hi=s.index(marker,i)
 assert lo>=0 and i-lo<=190
 s=s[:lo]+s[hi:]
assert not any(x in s for x in ('c.strCol(', 'c.blobCol(', 'c.refKey(', 'c.codedKey(', 'c.simpleKey(', 'repCLu32('))
old=marker+'\n// key is the semantic identity definition of each table.\ntype repCLKeyPart'
assert s.count(old)==1
s=s.replace(old,'type repCLKeyPart')
s=s.replace('func (c *repCLCtx) key(',marker+'\n// key is the semantic identity definition of each table.\nfunc (c *repCLCtx) key(',1)
b.write_text(s)
