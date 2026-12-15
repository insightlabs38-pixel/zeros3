from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repIXNewClassIndex(')
j=s.index('func (c *repIXClassIndex) Collisions',i)
p=s[i:j]
old='func repIXNewClassIndex(handles []int, ids []repIXIdentity, k0 int) *repIXClassIndex {'
assert p.count(old)==1
p=p.replace(old,old+'''
  return repIXBuildClassIndex(handles,ids,k0,false)
}

// repIXBuildClassIndex can take ownership only of private handles and
// identities the caller never touches again. Borrowed calls always copy.
func repIXBuildClassIndex(handles []int, ids []repIXIdentity, k0 int, owned bool) *repIXClassIndex {''')
old='''c.members = append([]int(nil), handles[:len(ids)]...)
			c.pi = repIXNewPrefixIndex(append([]repIXIdentity(nil), ids...), k0)'''
assert p.count(old)==1
p=p.replace(old,'''if owned {
                c.members=handles[:len(ids):len(ids)]
                ids=ids[:len(ids):len(ids)]
            }else{
                c.members=append([]int(nil),handles[:len(ids)]...)
                ids=append([]repIXIdentity(nil),ids...)
            }
            c.pi=repIXNewPrefixIndex(ids,k0)''')
s=s[:i]+p+s[j:]
i=s.index('func (c *repCLCtx) rowIndexEx(')
j=s.index('func (c *repCLCtx) StrIndex',i)
p=s[i:j]
old='ix := c.classIndex(handles, ids)'
assert p.count(old)==1
p=p.replace(old,'''k:=c.K0
    if c.Auto>0{k=repIXAutoK0(len(ids),c.Auto)}
    // These arrays were sized and populated entirely for the cached index.
    ix:=repIXBuildClassIndex(handles,ids,k,true)''')
b.write_text(s[:i]+p+s[j:])
