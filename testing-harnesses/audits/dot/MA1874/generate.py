"""Test-only whole-object work ordering; findings stay in UUID order."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old="verifyDeflate bool"
if old not in s: old="verifyDeflate  bool"
assert s.count(old)==1,old
s=s.replace(old,old+"\n ma1874Measure bool")
a=s.index("func (h *packHandles) open(")
z=s.index("// readPackedH",a)
v=s[a:z]
old="f, err := openPack(st.packs[pack].path)"
assert v.count(old)==1
v=v.replace(old,"if h.ma1874Measure{ma1874Opens.Add(1)}\n "+old)
s=s[:a]+v+s[z:]
a=s.index("func (s *Store) verifyWholeObjects(")
z=s.index("\nfunc ",a+1)
v=s[a:z]
old="found := make([][]VerifyIssue, len(uuids))"
assert v.count(old)==1
v=v.replace(old,old+'''
 var order []int
 if ma1874Sorted{
  st:=s.packSnap()
  keys:=make([]uint32,len(uuids))
  order=make([]int,len(uuids))
  for i,id:=range uuids{
   order[i]=i
   m:=rr.manifests[id]
   if len(m.sums)>=32{
    if loc,ok:=st.lookup([32]byte(m.sums[:32]));ok{keys[i]=uint32(loc.pack)+1}
   }
  }
  slices.SortFunc(order,func(a,b int)int{return cmp.Or(cmp.Compare(keys[a],keys[b]),cmp.Compare(a,b))})
 }
''')
old="&packHandles{verifyScratch: new([]byte), verifyDeflate: true}"
assert v.count(old)==1
v=v.replace(old,"&packHandles{verifyScratch:new([]byte),verifyDeflate:true,ma1874Measure:true}")
old="func(h *packHandles, k int) {\n\t\t\tid := uuids[k]"
assert v.count(old)==1
v=v.replace(old,"func(h *packHandles, k int) {\n if order!=nil{k=order[k]}\n id:=uuids[k]")
p.write_text(s[:a]+"var ma1874Sorted bool\n\n"+v+s[z:])
