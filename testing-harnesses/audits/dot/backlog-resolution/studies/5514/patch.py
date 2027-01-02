import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a='// Expand calls fn for each of the vertices, in the order of their numbers,'
assert s.count(a)==1
v='''// Degrees returns a degree for each requested vertex, in the original order.
// Like Degree, nil labels means all, and an empty non-nil list means none.
// It reuses the monotonically advancing per-run cursors across sorted vertices
// and decodes no neighbors of a base list. No auxiliary run index is needed.
func (x *AdjReader) Degrees(in bool, vertices []uint64, labels []uint32) ([]int64,error) {
 out:=make([]int64,len(vertices))
 if len(vertices)==0||labels!=nil&&len(labels)==0{return out,nil}
 if len(vertices)==1 {n,e:=x.Degree(in,vertices[0],labels);if e!=nil{return nil,e};out[0]=n;return out,nil}
 defer x.s.beginRead()()
 order:=make([]int,len(vertices))
 for i:=range order{order[i]=i}
 if !slices.IsSorted(vertices){slices.SortStableFunc(order,func(a,b int)int{return cmp.Compare(vertices[a],vertices[b])})}
 for _,r:=range x.runs {
  for j:=0;j==0||j<len(labels);j++{
   label:=uint32(0);if labels!=nil{label=labels[j]}
   c:=x.cursor(r,b2i(in))
   started:=false
   for p:=0;p<len(order);{
    v:=vertices[order[p]]
    end:=p+1
    for end<len(order)&&vertices[order[end]]==v{end++}
    if !started||c.ok&&(c.a<v||c.a==v&&c.label<label){c.seek(adjEnt{a:v,label:label},false);started=true}
    var n int64
    for c.ok&&c.a==v&&(labels==nil||c.label==label){
     if c.p.ops==nil{n+=int64(c.left)+1;c.list(c.li+1);continue}
     switch c.op(){case adjAdded:n++;case adjGone:n--};c.next()
    }
    if c.err!=nil{return nil,c.err}
    for i:=p;i<end;i++{out[order[i]]+=n}
    p=end
   }
  }
 }
 return out,nil
}

'''
p.write_text(s.replace(a,v+a,1))
