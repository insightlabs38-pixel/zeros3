from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repIXNewPrefixIndex(')
j=s.index('func (p *repIXPrefixIndex) Collisions',i)
p=s[i:j]
x='''	slices.SortFunc(p.order, func(a, b uint32) int { return repIXCompareID(&ids[a], &ids[b]) })
	p.keys = make([]uint64, len(ids))'''
assert p.count(x)==1
p=p.replace(x,'''	slices.SortFunc(p.order, func(a, b uint32) int { return repIXCompareID(&ids[a], &ids[b]) })
    return ma4048PrefixFromOrder(p)
}

func ma4048PrefixFromOrder(p *repIXPrefixIndex) *repIXPrefixIndex {
    ids,k0:=p.ids,p.k0
	p.keys = make([]uint64, len(ids))''')
s=s[:i]+p+s[j:]
i=s.index('func repIXNewClassIndex(')
j=s.index('func (c *repIXClassIndex) Collisions',i)
p=s[i:j]
x='func repIXNewClassIndex(handles []int, ids []repIXIdentity, k0 int) *repIXClassIndex {'
assert p.count(x)==1
p=p.replace(x,x+'''
  return ma4048ClassIndex(handles,ids,k0,false)
}

func ma4048ClassIndex(handles []int, ids []repIXIdentity,k0 int,own bool)*repIXClassIndex{''')
x='''	if unique == len(ids) {'''
assert p.count(x)==1
p=p.replace(x,'''    adopt:=func(){
      if own{
        c.members=handles[:len(ids):len(ids)]
        ids=ids[:len(ids):len(ids)]
      }else{
        c.members=append([]int(nil),handles[:len(ids)]...)
        ids=append([]repIXIdentity(nil),ids...)
      }
    }
    if unique==len(ids)&&ma4048Mode&1!=0{
      byHandle:=make([]uint32,len(ids))
      for i:=range byHandle{byHandle[i]=uint32(i)}
      slices.SortFunc(byHandle,func(a,b uint32)int{return cmp.Compare(handles[a],handles[b])})
      distinct:=true
      for i:=1;i<len(byHandle);i++{
        if handles[byHandle[i-1]]==handles[byHandle[i]]{distinct=false;break}
      }
      if distinct{
        c.unique=true
        c.handleOrder=byHandle
        adopt()
        c.pi=ma4048PrefixFromOrder(&repIXPrefixIndex{k0:k0,ids:ids,order:order,widths:make([]uint8,len(ids))})
        return c
      }
    }
	if unique == len(ids)&&ma4048Mode&1==0 {''')
x='''			c.members = append([]int(nil), handles[:len(ids)]...)
			c.pi = repIXNewPrefixIndex(append([]repIXIdentity(nil), ids...), k0)'''
assert p.count(x)==1
p=p.replace(x,'''			adopt()
			c.pi = repIXNewPrefixIndex(ids, k0)''')
s=s[:i]+p+s[j:]
i=s.index('func (c *repCLCtx) rowIndexEx(')
j=s.index('func (c *repCLCtx) StrIndex',i)
p=s[i:j]
x='ix := c.classIndex(handles, ids)'
assert p.count(x)==1
# Use the same K0 rule, but transfer arrays allocated above this call.
p=p.replace(x,'''k:=c.K0
    if c.Auto>0 {k=repIXAutoK0(len(ids),c.Auto)}
    ix:=ma4048ClassIndex(handles,ids,k,ma4048Mode&2!=0)''')
b.write_text(s[:i]+p+s[j:])
