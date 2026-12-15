func (f *reconFamily) ma3872Layout(mode int, cluster int64) ([][32]byte,bool) {
 type key struct { hdr bool; cluster int64; depth int; anchor int64 }
 id:=make(map[[32]byte]int,len(f.order))
 keys:=make([]key,len(f.order))
 seen:=make([]bool,len(f.order))
 ord:=make([]int,len(f.order))
 for i,sum:=range f.order{
    if _,ok:=id[sum];ok{return nil,false}
    id[sum]=i;ord[i]=i
 }
 count:=0
 for _,r:=range f.recs{
  last:=int64(0)
  for _,p:=range r.Pieces{
   i,ok:=id[p.SHA];if !ok{return nil,false}
   if seen[i]{continue}
   seen[i]=true;count++
   rp:=f.pieces[p.SHA]
   a:=rp.anchorOf()
   if a<0 {a=last}
   last=a
   c:=a/cluster
   if mode==reconPinsApart&&rp.coord<0{c+=1<<40}
   keys[i]=key{f.isHeader(p.SHA),c,rp.depth,a}
  }
 }
 if count!=len(ord){return nil,false}
 slices.SortFunc(ord,func(i,j int)int{
  a,b:=keys[i],keys[j]
  if a.hdr!=b.hdr{if a.hdr{return -1};return 1}
  if a.hdr{return cmp.Or(cmp.Compare(a.depth,b.depth),cmp.Compare(i,j))}
  return cmp.Or(cmp.Compare(a.cluster,b.cluster),cmp.Compare(a.depth,b.depth),cmp.Compare(a.anchor,b.anchor),cmp.Compare(i,j))
 })
 out:=make([][32]byte,len(ord))
 for i,j:=range ord{out[i]=f.order[j]}
 return out,true
}

func (f *reconFamily) ma3872Cross()(n,d int) {
 var coords []int64
 for _,got:=range f.probes{
   coords=coords[:0]
   for _,sha:=range got{if p:=f.pieces[sha];p!=nil&&p.coord>=0{coords=append(coords,p.coord)}}
   if len(coords)==0{continue}
   slices.Sort(coords)
   mid:=coords[len(coords)/2]/reconCluster
   for _,c:=range coords{d++;if c/reconCluster!=mid{n++}}
 }
 return
}

