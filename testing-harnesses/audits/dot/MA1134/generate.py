from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df67/src/zeros3.go').read_text()
o='offs []int64 // cumulative start offsets, derived on demand'
assert s.count(o)==1
s=s.replace(o,o+'\n ma1134Points []int64\n ma1134Stride int',1)
o='''if d.offs == nil { // computed once, before the descriptor is shared
			d.offs = d.computeOffsets()
		}'''
assert s.count(o)==1
s=s.replace(o,'''if d.offs==nil&&d.ma1134Points==nil{
   stride:=int(ma1134Mode.Load())
   if stride>1&&len(d.Refs)>=64{
     d.ma1134Points=make([]int64,0,(len(d.Refs)+stride-1)/stride)
     d.ma1134Stride=stride
     var p int64
     for i,r:=range d.Refs{
      if i%stride==0{d.ma1134Points=append(d.ma1134Points,p)}
      p+=int64(r.Len)
     }
   }else{d.offs=d.computeOffsets()}
  }''',1)
loc=s.index('func (d *repDesc) offsets()')
s=s[:loc]+'''
// ma1134Seek seeks an eligible descriptor without materializing a dense array.
func (d *repDesc) ma1134Seek(off int64)(int,int64){
 if d.ma1134Points==nil{
  offs:=d.offsets()
  i:=sort.Search(len(d.Refs),func(k int)bool{return offs[k+1]>off})
  return i,offs[i]
 }
 pts:=d.ma1134Points
 j:=sort.Search(len(pts),func(k int)bool{return pts[k]>off})-1
 i,pos:=j*d.ma1134Stride,pts[j]
 for i<len(d.Refs){
  end:=pos+int64(d.Refs[i].Len)
  if end>off{return i,pos}
  i++;pos=end
 }
 return i,pos
}

'''+s[loc:]
o='''offs := d.offsets()
	i := sort.Search(len(d.Refs), func(k int) bool { return offs[k+1] > off })'''
assert s.count(o)==1
s=s.replace(o,'i,pos:=d.ma1134Seek(off)',1)
a=s.index('i,pos:=d.ma1134Seek(off)')
b=s.index('\n}',a)+2
q=s[a:b]
o='''for k := i; k < len(d.Refs) && k < i+packRunMaxRecords && offs[k] < off+int64(n)+span; k++ {
				sums, lens = append(sums, d.Refs[k].SHA), append(lens, int64(d.Refs[k].Len))
			}'''
assert q.count(o)==1
q=q.replace(o,'''for k,at:=i,pos;k<len(d.Refs)&&k<i+packRunMaxRecords&&at<off+int64(n)+span;k++{
    r:=d.Refs[k]
    sums,lens=append(sums,r.SHA),append(lens,int64(r.Len))
    at+=int64(r.Len)
   }''',1)
assert q.count('offs[i]')==2
q=q.replace('offs[i]','pos').replace('n += copy(p[n:], data[from:])','n += copy(p[n:], data[from:])\n pos+=int64(ref.Len)',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
