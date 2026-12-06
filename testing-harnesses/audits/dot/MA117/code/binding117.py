"""Bind the current valid encoder reference directory once per exact group."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (c *repCLCtx) Put(")
j=s.index("\n}\n",i)+3
old=s[i:j]
head='func (c *repCLCtx) Put(dst []byte, s *repCLSlot, allBlobs bool) ([]byte, error) {'
assert old.startswith(head)
v=old.replace(head,head+'''
	return c.putRefGroup(dst, s, allBlobs, nil)
}

func (c *repCLCtx) putRefGroup(dst []byte, s *repCLSlot, allBlobs bool, group **repIXClassIndex) ([]byte, error) {''',1)
v=v.replace('switch s.Sp {','''var bound *repIXClassIndex
	if group != nil {
		bound = *group
	}
	switch s.Sp {''',1)
for x in ("StrIndex()","GuidIndex()","USIndex()","BlobIndex(allBlobs)"):
    oldcall="ix := c."+x
    assert v.count(oldcall)==1
    v=v.replace(oldcall,'''ix := bound
		if ix == nil {
			ix = c.'''+x+'''
			if group != nil && c.err == nil { *group = ix }
		}''',1)
oldrow='''		ix, err := c.rowIndexEx(s.Set, int(s.Self))
		if err != nil {
			return dst, err
		}'''
newrow='''		ix := bound
		if ix == nil {
			var err error
			ix, err = c.rowIndexEx(s.Set, int(s.Self))
			if err != nil {
				return dst, err
			}
			if group != nil { *group = ix }
		}'''
assert v.count(oldrow)==1
v=v.replace(oldrow,newrow,1)
s=s[:i]+v+s[j:]
i=s.index("func repCLEncodeAt(")
z=s[i:]
oldkey='lastKey := ^uint64(0)'
assert z.count(oldkey)==1
z=z.replace(oldkey,oldkey+'\n\tvar indexInGroup *repIXClassIndex',1)
oldkey='clearIndexes()\n\t\t\tlastKey = key'
assert z.count(oldkey)==1
z=z.replace(oldkey,'clearIndexes()\n\t\t\tindexInGroup = nil\n\t\t\tlastKey = key',1)
oldcall='c.Put(refScratch[:0], s, s.Stream >= repCLStG1)'
assert z.count(oldcall)==1
z=z.replace(oldcall,'c.putRefGroup(refScratch[:0], s, s.Stream >= repCLStG1, &indexInGroup)',1)
b.write_text(s[:i]+z)
