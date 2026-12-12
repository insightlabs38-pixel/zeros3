"""Test-only: use proven order and size of the sealed header stream."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func checkPackRecords(")
z=s.index("\nconst (",a)
v=s[a:z]
def sub(old,new):
 global v
 assert v.count(old)==1,old
 v=v.replace(old,new)
sub("_, entries, err := loadPackFile(path)","info, entries, err := loadPackFile(path)")
sub("""order := make([]int32, len(entries))
	for i := range order {
		order[i] = int32(i)
	}
	slices.SortFunc(order, func(a, b int32) int { return cmp.Compare(entries[a].off, entries[b].off) })""","""var order []int32
 if ma1866Mode&1==0{
  order=make([]int32,len(entries))
  for i:=range order{order[i]=int32(i)}
  slices.SortFunc(order,func(a,b int32)int{return cmp.Compare(entries[a].off,entries[b].off)})
 }""")
sub("for k, oi := range order {","""for k:=range entries{
  oi:=int32(k)
  if order!=nil{oi=order[k]}""")
sub("""if k+1 < len(order) {
				next = int64(entries[order[k+1]].off) - entries[order[k+1]].recHdr()
			}""","""if k+1<len(entries){
    ni:=int32(k+1)
    if order!=nil{ni=order[k+1]}
    next=int64(entries[ni].off)-entries[ni].recHdr()
   }""")
sub("win = make([]byte, window)","""n:=window
     if ma1866Mode&2!=0 {n=int(min(int64(window),info.size))}
     win=make([]byte,n)""")
p.write_text(s[:a]+"var ma1866Mode int\n\n"+v+s[z:])
