from pathlib import Path
import sys
w=Path(sys.argv[1]);w.mkdir(parents=True,exist_ok=True)
s=Path('studies/5216/range.go').read_text().replace('"slices"','"slices"\n "sort"',1)
a=s.index('func rangeBuild5216(');b=s.index('func rangeEncode5216(',a)
s=s[:a]+'''type interval5217 struct{ Lo,Hi string }
type normalized5217 struct{ raw,hex []interval5217 }
func normalize5217(in []interval5217,maxRanges int)(normalized5217,error){
 if maxRanges<0||len(in)>maxRanges{return normalized5217{},fmt.Errorf("range-count budget")}
 a:=slices.Clone(in)
 for _,q:=range a{if _,_,e:=rangeBounds5216(q.Lo,q.Hi);e!=nil{return normalized5217{},e}}
 a=slices.DeleteFunc(a,func(q interval5217)bool{return q.Hi!=""&&q.Lo==q.Hi})
 slices.SortFunc(a,func(x,y interval5217)int{return strings.Compare(x.Lo,y.Lo)})
 out:=normalized5217{}
 for _,q:=range a{
  k:=len(out.raw)-1
  if k>=0&&(out.raw[k].Hi==""||q.Lo<=out.raw[k].Hi){
   if out.raw[k].Hi!=""&&(q.Hi==""||q.Hi>out.raw[k].Hi){out.raw[k].Hi=q.Hi};continue
  };out.raw=append(out.raw,q)
 }
 for _,q:=range out.raw{lo,hi,_:=rangeBounds5216(q.Lo,q.Hi);out.hex=append(out.hex,interval5217{lo,hi})}
 return out,nil
}
func (q normalized5217) contains(k string)bool{
 i:=sort.Search(len(q.raw),func(i int)bool{return q.raw[i].Hi==""||q.raw[i].Hi>k});return i<len(q.raw)&&q.raw[i].Lo<=k
}
func (q normalized5217) overlap(prefix string)bool{
 i:=sort.Search(len(q.hex),func(i int)bool{return q.hex[i].Hi==""||q.hex[i].Hi>prefix})
 return i<len(q.hex)&&rangeOverlap5216(prefix,q.hex[i].Lo,q.hex[i].Hi)
}
func multiBuild5217(s *sidecar, ranges []interval5217,maxRanges int)(rangeProof5216,error){
 q,e:=normalize5217(ranges,maxRanges);if e!=nil{return rangeProof5216{},e}
 var p rangeProof5216;if s.root==nil{return p,nil};p.Root=s.root.hash
 var walk func(*node);walk=func(n *node){p.Nodes=append(p.Nodes,slices.Clone(n.wire))
  if n.key!=""||!q.overlap(n.prefix){return}
  for _,c:=range n.kids{if q.overlap(n.prefix+string(rangeHex5216[c.edge])){walk(c.node)}}}
 walk(s.root);return p,nil
}
func rangeBuild5216(s *sidecar,lo,hi string)(rangeProof5216,error){return multiBuild5217(s,[]interval5217{{lo,hi}},1)}
'''+s[b:]
a=s.index('func rangeVerify5216(');b=s.index('\tbad :=',a)
s=s[:a]+'''func rangeVerify5216(wire []byte,root digest,lo,hi string,maxBytes,maxNodes int)([]rangeRow5216,error){
 return multiVerify5217(wire,root,[]interval5217{{lo,hi}},1,maxBytes,maxNodes)
}
func multiVerify5217(wire []byte,root digest,ranges []interval5217,maxRanges,maxBytes,maxNodes int)([]rangeRow5216,error){
 q,e:=normalize5217(ranges,maxRanges);if e!=nil{return nil,e}
'''+s[b:]
for a,b in [('key >= lo && (hi == "" || key < hi)','q.contains(key)'),('!rangeOverlap5216(prefix, l, h) || lo == hi && hi != ""','!q.overlap(prefix)'),('!rangeOverlap5216(childPrefix, l, h)','!q.overlap(childPrefix)')]:
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
(w/'range.go').write_text(s)
(w/'range_old.go').write_text(Path('studies/5216/range.go').read_text().replace('5216','Old5216'))
