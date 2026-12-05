"""Independent exact MA66 experiments; every patch starts at pinned DF39."""
from pathlib import Path
import sys
source,out,mode=sys.argv[1:]
s=Path(source).read_text()
modes={
 "stock":(),"inline":("inline",),"inline-copy":("inline-copy",),"rolling":("rolling",),
 "scatter":("scatter",),"pack48":("pack48",),"groups":("groups",),"range":("range",),
 "rank-heap":("rank-heap",),"coverage":("coverage",),"inline-roll":("inline","rolling"),
 "groups-dir":("groups","dir-shrink"),"scatter-groups":("scatter","compact-split"),
 "share-fast":("share-fast",),"coverage-share":("coverage","coverage-share"),
 "rank-core":("rank-heap","share-fast","coverage","coverage-share"),
 "inline-copy-roll":("inline-copy","rolling"),
 "scatter-bounded":("scatter","scatter-bounded"), "scatter-groups-bounded":("scatter","scatter-bounded","compact-split"),
 "region-core":("inline-copy","rolling","scatter","scatter-bounded","compact-split","rank-heap","share-fast","coverage","coverage-share"),
 "feature-rank":("feature-rank",),
 
}
def ed(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
def between(a,b,x,y):
 global s
 i=s.index(a);j=s.index(b,i+len(a));q=s[i:j]
 assert q.count(x)==1,(a,x,q.count(x))
 s=s[:i]+q.replace(x,y,1)+s[j:]
for v in modes[mode]:
 if v in ("inline","inline-copy"):
  extra='if len(f)==0 {return nil,lvl}'
  if v=="inline-copy":extra+='\n f=slices.Concat(f)'
  ed('''	parts := (n + slice - 1) / slice
	outs := make([][]rsFeat, parts)''','''	parts := (n + slice - 1) / slice
 if parts==1 {
  lvl:=lvl0
  f:=rsScan(nil,b,0,n,0,&lvl,2*p.MaxFeat+64)
  '''+extra+'''
  return rsNorm(f,lvl),lvl
 }
	outs := make([][]rsFeat, parts)''')
 elif v=="rolling":
  ed('func rsScan(out []rsFeat', '''var rsBzOut=func()(t [256]uint64){
 for k,v:=range dwDcore_bzT{t[k]=bits.RotateLeft64(v,rsWindow)}
 return
}()

func rsScan(out []rsFeat''')
  between('func rsScan(', 'func rsNorm(', '''	h := dwDcore_rollInit(b[a : a+rsWindow])
	for i := a; ; i++ {
		if z := bits.LeadingZeros64(h * rsSampleK); z >= int(*lvl) {
			out = append(out, rsFeat{dwDcore_mix64(h), uint32(min((base+int64(i))>>rsPosShift, math.MaxUint32)), uint8(z)})
			if len(out) > limit {
				*lvl++
				out = slices.DeleteFunc(out, func(f rsFeat) bool { return f.lvl < *lvl })
			}
		}
		if i+1 >= e {
			return out
		}
		h = dwDcore_rollNext(h, b[i], b[i+rsWindow], rsWindow)
	}
''','''	h := dwDcore_rollInit(b[a : a+rsWindow])
 mask := ^uint64(0) << (64-min(*lvl,64))
 if *lvl>64 {return out}
 for i:=a;;i++{
  y:=h*rsSampleK
  if y&mask==0 {
   z:=uint8(bits.LeadingZeros64(y))
   out=append(out,rsFeat{dwDcore_mix64(h),uint32(min((base+int64(i))>>rsPosShift,math.MaxUint32)),z})
   if len(out)>limit {
    *lvl++
    out=slices.DeleteFunc(out,func(f rsFeat)bool{return f.lvl < *lvl})
    if *lvl>64 {return out}
    mask=^uint64(0) << (64-min(*lvl,64))
   }
  }
  if i+1>=e{return out}
  h=bits.RotateLeft64(h,1)^rsBzOut[b[i]]^dwDcore_bzT[b[i+rsWindow]]
 }
''')
 elif v=="scatter":
  ed('''	post := make([]rsPost, n)
	next := slices.Clone(x.dir[:len(x.dir)-1])
	for v, fs := range feats {
		for _, f := range fs {
			k := f.h >> x.shift
			post[next[k]] = rsPost{f.h, int32(v)}
			next[k]++
		}
	}
	for k := range len(x.dir) - 1 {
		if bucket := post[x.dir[k]:x.dir[k+1]]; len(bucket) > 1 {
			slices.SortFunc(bucket, func(a, b rsPost) int { return cmp.Or(cmp.Compare(a.h, b.h), cmp.Compare(a.node, b.node)) })
		}
	}
	for k, q := range post {
		x.hs[k], x.nodes[k] = q.h, q.node
	}
''','''	next := slices.Clone(x.dir[:len(x.dir)-1])
	for v, fs := range feats {
		for _, f := range fs {
			k := f.h >> x.shift
   j:=next[k]
   x.hs[j],x.nodes[j]=f.h,int32(v)
			next[k]++
		}
	}
	for k := range len(x.dir) - 1 {
  l,r:=x.dir[k],x.dir[k+1]
  h,id:=x.hs[l:r],x.nodes[l:r]
  if len(h)<=24 {
   // Stable insertion on the hash keeps equal hashes in their scatter order.
   for i:=1;i<len(h);i++ {
    q,u:=h[i],id[i]
    j:=i
    for j>0&&h[j-1]>q {h[j],id[j]=h[j-1],id[j-1];j--}
    h[j],id[j]=q,u
   }
  } else {
   sort.Sort(rsSplitSort{h,id})
  }
	}
''')
  ed("type rsPost struct {",'''type rsSplitSort struct { h []uint64;id []int32 }
func (p rsSplitSort)Len()int{return len(p.h)}
func (p rsSplitSort)Less(i,j int)bool{return p.h[i]<p.h[j]||p.h[i]==p.h[j]&&p.id[i]<p.id[j]}
func (p rsSplitSort)Swap(i,j int){p.h[i],p.h[j]=p.h[j],p.h[i];p.id[i],p.id[j]=p.id[j],p.id[i]}

type rsPost struct {''')
 elif v=="scatter-bounded":
  between("func newRSIndex(","func (x *rsIndex) Bytes(","for k := range len(x.dir) - 1 {\n  l,r:=", "var scratch [512]rsPost\n for k := range len(x.dir) - 1 {\n  l,r:=")
  between("func newRSIndex(","func (x *rsIndex) Bytes(","sort.Sort(rsSplitSort{h,id})","""disordered:=false
   for i:=1;i<len(h);i++{
    if h[i]<h[i-1] {disordered=true;break}
   }
   if !disordered{continue}
   if len(h)<=len(scratch) {
    q:=scratch[:len(h)]
    for k,v:=range h {q[k]=rsPost{v,id[k]}}
    slices.SortFunc(q,func(a,b rsPost)int{return cmp.Or(cmp.Compare(a.h,b.h),cmp.Compare(a.node,b.node))})
    for k,v:=range q{h[k],id[k]=v.h,v.node}
   }else{sort.Sort(rsSplitSort{h,id})}""")
 elif v=="pack48":
  between("type rsIndex struct {","func newRSIndex(", "\ths    []uint64\n","\ths    []uint64\n packed []byte\n")
  between("func newRSIndex(","func (x *rsIndex) Bytes(",'''	for k, q := range post {
		x.hs[k], x.nodes[k] = q.h, q.node
	}
	return x''',''' if x.shift<=48 {x.packed=make([]byte,6*n);x.hs=nil}
 for k,q:=range post {
  if x.packed!=nil {
   j:=k*6
   binary.LittleEndian.PutUint32(x.packed[j:j+4],uint32(q.h))
   binary.LittleEndian.PutUint16(x.packed[j+4:j+6],uint16(q.h>>32))
  }else{x.hs[k]=q.h}
  x.nodes[k]=q.node
 }
 return x''')
  between("func newRSIndex(","func (x *rsIndex) Bytes(","hs: make([]uint64, n),","")
  between("func newRSIndex(","func (x *rsIndex) Bytes(","if x.shift<=48 {x.packed=make([]byte,6*n);x.hs=nil}","if x.shift<=48 {x.packed=make([]byte,6*n)} else {x.hs=make([]uint64,n)}")
  between("func (x *rsIndex) Bytes(","func rsHolds(","return int64(cap(x.hs))*8","return int64(cap(x.packed))+int64(cap(x.hs))*8")
  between("func (x *rsIndex) postings(","func rsHolds(","lo, hi := int(x.dir[h>>x.shift]), int(x.dir[h>>x.shift+1])","""lo, hi := int(x.dir[h>>x.shift]), int(x.dir[h>>x.shift+1])
 if x.packed!=nil {
  target:=h & ((uint64(1)<<48)-1)
  v:=func(i int)uint64{
   q:=x.packed[i*6:i*6+6]
   return uint64(binary.LittleEndian.Uint32(q))+uint64(binary.LittleEndian.Uint16(q[4:]))<<32
  }
  i:=lo+sort.Search(hi-lo,func(k int)bool{return v(lo+k)>=target})
  if i==hi||v(i)!=target {return x.nodes[i:i]}
  if i+1==hi||v(i+1)!=target {return x.nodes[i:i+1]}
  k:=i+2+sort.Search(hi-i-2,func(j int)bool{return v(i+2+j)>target})
  return x.nodes[i:k]
 }""")
 elif v=="groups":
  between("type rsIndex struct {","func newRSIndex(", "\ths    []uint64\n","\ths    []uint64\n cuts []uint32\n")
  between("func newRSIndex(","func (x *rsIndex) Bytes(",'''	for k, q := range post {
		x.hs[k], x.nodes[k] = q.h, q.node
	}
	return x''',''' uniq:=0
 for k,q:=range post {
  if k==0||q.h!=post[k-1].h{uniq++}
 }
 // Only group if extra offsets pay for themselves with margin.
 if n>=1024 && 12*int64(uniq)+4<=7*int64(n) {
  x.hs=make([]uint64,0,uniq)
  x.cuts=make([]uint32,0,uniq+1)
  clear(x.dir)
  for k,q:=range post{
   x.nodes[k]=q.node
   if k==0||q.h!=post[k-1].h{
    x.hs=append(x.hs,q.h)
    x.cuts=append(x.cuts,uint32(k))
    x.dir[q.h>>x.shift+1]++
   }
  }
  x.cuts=append(x.cuts,uint32(n))
  for k:=1;k<len(x.dir);k++{x.dir[k]+=x.dir[k-1]}
 }else{
  x.hs=make([]uint64,n)
  for k,q:=range post{x.hs[k],x.nodes[k]=q.h,q.node}
 }
 return x''')
  between("func newRSIndex(","func (x *rsIndex) Bytes(","hs: make([]uint64, n),","")
  between("func (x *rsIndex) Bytes(","func rsHolds(","return int64(cap(x.hs))*8","return int64(cap(x.cuts))*4+int64(cap(x.hs))*8")
  between("func (x *rsIndex) postings(","func rsHolds(","k := hi // first posting > h:","""if x.cuts!=nil {
  k:=x.cuts[i]
  if i<hi&&x.hs[i]==h {return x.nodes[k:x.cuts[i+1]]}
  return x.nodes[k:k]
 }
 k := hi // first posting > h:""")
 elif v=="dir-shrink":
  between("func newRSIndex(","func (x *rsIndex) Bytes(","clear(x.dir)","b:=min(max(bits.Len(uint(uniq/4)),8),22)\n x.shift=uint8(64-b)\n x.dir=make([]uint32,1<<b+1)")
 elif v=="compact-split":
  between("type rsIndex struct {","func newRSIndex(", "\ths    []uint64\n","\ths    []uint64\n cuts []uint32\n")
  between("func newRSIndex(","func (x *rsIndex) Bytes(", "\n\treturn x\n}", """
 if n>=1024 {
  uniq:=0
  for k,q:=range x.hs {
   if k==0||q!=x.hs[k-1]{uniq++}
  }
  if 12*int64(uniq)+4<=7*int64(n) {
   b:=min(max(bits.Len(uint(uniq/4)),8),22)
   x.shift=uint8(64-b)
   x.dir=make([]uint32,1<<b+1)
   old:=x.hs
   x.hs=make([]uint64,0,uniq)
   x.cuts=make([]uint32,0,uniq+1)
   for k,q:=range old{
    if k==0||q!=old[k-1]{
     x.hs=append(x.hs,q)
     x.cuts=append(x.cuts,uint32(k))
     x.dir[q>>x.shift+1]++
    }
   }
   x.cuts=append(x.cuts,uint32(n))
   for k:=1;k<len(x.dir);k++{x.dir[k]+=x.dir[k-1]}
  }
 }
 return x
}""")
  between("func (x *rsIndex) Bytes(","func rsHolds(","return int64(cap(x.hs))*8","return int64(cap(x.cuts))*4+int64(cap(x.hs))*8")
  between("func (x *rsIndex) postings(","func rsHolds(","k := hi // first posting > h:","""if x.cuts!=nil {
  k:=x.cuts[i]
  if i<hi&&x.hs[i]==h {return x.nodes[k:x.cuts[i+1]]}
  return x.nodes[k:k]
 }
 k := hi // first posting > h:""")
 elif v=="range":
  between("func (x *rsIndex) postings(","func rsHolds(","func (x *rsIndex) postings(h uint64) []int32 {","func (x *rsIndex) postRange(h uint64) (uint32,uint32) {")
  between("func (x *rsIndex) postRange(","func rsHolds(","return x.nodes[i:k]\n}","return uint32(i),uint32(k)\n}\nfunc (x *rsIndex) postings(h uint64)[]int32 {a,b:=x.postRange(h);return x.nodes[a:b]}")
  between("func (x *rsIndex) rank(","func (c *rsCand) weight(","pl := make([][]int32, len(tf))","pl := make([][2]uint32, len(tf))")
  between("func (x *rsIndex) rank(","func (c *rsCand) weight(","ps := x.postings(f.h)\n\t\tpl[i] = ps","a,b:=x.postRange(f.h)\n pl[i]=[2]uint32{a,b}\n ps:=x.nodes[a:b]")
  between("func (x *rsIndex) rank(","func (c *rsCand) weight(","rsHolds(pl[i], u)","rsHolds(x.nodes[pl[i][0]:pl[i][1]], u)")
 elif v=="share-fast":
  between("func (g *rgGraph) rsShare(","func rsMinCover(", """	ends := make([]int64, 0, len(nd.obj.man.Chunks))
	refs := make([]int32, 0, len(nd.obj.man.Chunks))""",""" chunks:=nd.obj.man.Chunks
 if len(chunks)==1 {
  sum,_:=decodeHexSHA256(chunks[0].SHA256)
  ref:=g.chunkRefs[sum]
  size:=chunks[0].Length
  out:=make([]int32,len(tf))
  for i,f:=range tf {if int64(f.pos)<<rsPosShift<size{out[i]=ref}}
  return out
 }
 var endsBuf [8]int64
 var refsBuf [8]int32
 ends,refs:=endsBuf[:0],refsBuf[:0]
 if len(chunks)>len(endsBuf){ends=make([]int64,0,len(chunks));refs=make([]int32,0,len(chunks))}""")
 elif v=="coverage-share":
  between("type rsCand struct {","func (x *rsIndex) rank(","\tshare []int32 //", "\tuniformWeight int64\n uniform bool\n share []int32 //")
  between("func (x *rsIndex) rank(","func (c *rsCand) weight(","\tvar out []rsCand\n\tfor _, u := range short {",""" var out []rsCand
 divisor:=int32(1)
 uniform:=true
 if len(share)>0{
  divisor=max(1,share[0])
  for _,d:=range share[1:] {if max(1,d)!=divisor{uniform=false;break}}
 }
 for _, u := range short {""")
  between("func (x *rsIndex) rank(","func (c *rsCand) weight(","lvl: l, share: share}","lvl: l, share: share, uniform:uniform}")
  between("func (x *rsIndex) rank(","func (c *rsCand) weight(","for i, f := range tf {\n\t\t\tif f.lvl", "if uniform{c.uniformWeight=c.w/int64(divisor)}\n for i, f := range tf {\n\t\t\tif f.lvl")
  between("func (c *rsCand) marginal(","func (c *rsCand) overlap(","if c.share==nil{","if c.share==nil||c.uniform{")
  between("func (c *rsCand) marginal(","func (c *rsCand) overlap(","return int64(n)*c.w","if c.share==nil{return int64(n)*c.w}\n return int64(n)*c.uniformWeight")
 elif v=="feature-rank":
  a=s.index('\tvar out []rsCand\n\tfor _, u := range short {',s.index("func (x *rsIndex) rank("))
  b=s.index('\tslices.SortFunc(out,',a)
  s=s[:a]+""" if len(short)==0{return nil}
 cs:=make([]rsCand,len(short))
 for i,u:=range short{
  lvl:=max(lt,x.lvl[u])
  cs[i]=rsCand{u:u,bits:make([]uint64,(len(tf)+63)/64),w:int64(1)<<lvl,lvl:lvl,share:share}
 }
 for i,f:=range tf {
  ps:=pl[i]
  if len(ps)<=2*len(short){
   // Both orders are canonical. A repeated posting can update only one slot.
   for a,b:=0,0;a<len(short)&&b<len(ps);{
    u,v:=short[a],ps[b]
    if u<v{a++;continue}
    if v<u{b++;continue}
    c:=&cs[a]
    if f.lvl>=c.lvl {c.bits[i/64]|=1<<(i%64);c.cov+=c.weight(i)}
    a++;b++
   }
  }else{
   for j:=range cs{
    c:=&cs[j]
    if f.lvl>=c.lvl&&rsHolds(ps,c.u){c.bits[i/64]|=1<<(i%64);c.cov+=c.weight(i)}
   }
  }
 }
 keep:=0
 for _,c:=range cs{
  c.cov=min(c.cov,size)
  if c.cov>0{cs[keep]=c;keep++}
 }
 if keep==0{return nil}
 clear(cs[keep:])
 out:=cs[:keep]
"""+s[b:]
 elif v=="rank-heap":
  a=s.index('	top := func(m map[int32]int64, k int) []int32 {',s.index("func (x *rsIndex) rank"))
  b=s.index('	short := top',a)
  s=s[:a]+''' top := func(m map[int32]int64, k int) []int32 {
  if len(m)==0{return nil}
  cmpScore:=func(a,b sc)int{return cmp.Or(cmp.Compare(b.s,a.s),cmp.Compare(a.u,b.u))}
  var all []sc
  if k>0&&len(m)/4>k {
   all=make([]sc,0,k)
   for u,v:=range m {
    if !ok(u){continue}
    q:=sc{u,v}
    if len(all)<k {
     j:=len(all);all=append(all,q)
     for j>0 {
      parent:=(j-1)/2
      if cmpScore(all[parent],all[j])>=0{break}
      all[parent],all[j]=all[j],all[parent];j=parent
     }
    }else if cmpScore(q,all[0])<0 {
     all[0]=q
     for i:=0;;{
      j:=2*i+1
      if j>=len(all){break}
      if j+1<len(all)&&cmpScore(all[j+1],all[j])>0 {j++}
      if cmpScore(all[i],all[j])>=0{break}
      all[i],all[j]=all[j],all[i];i=j
     }
    }
   }
  }else{
   for u,v:=range m{if ok(u){all=append(all,sc{u,v})}}
  }
  slices.SortFunc(all,cmpScore)
  var out []int32
  for _,c:=range all[:min(len(all),k)]{out=append(out,c.u)}
  return out
 }
'''+s[b:]
 elif v=="coverage":
  ed('''func (c *rsCand) marginal(covered []uint64) int64 {
	var n int64''','''func (c *rsCand) marginal(covered []uint64) int64 {
 if c.share==nil{
  n:=0
  for i,b:=range c.bits{n+=bits.OnesCount64(b&^covered[i])}
  return int64(n)*c.w
 }
	var n int64''')
  ed("func rsGreedy(cands []rsCand",'''func rsNear(a,b *rsCand)bool {
 both,ac,bc:=0,0,0
 for i,v:=range a.bits {
  w:=b.bits[i]
  both+=bits.OnesCount64(v&w)
  ac+=bits.OnesCount64(v)
  bc+=bits.OnesCount64(w)
 }
 return (ac==0||float64(both)/float64(ac)>=0.98)&&(bc==0||float64(both)/float64(bc)>=0.98)
}

func rsGreedy(cands []rsCand''')
  ed("cands[k].overlap(&cands[j]) >= 0.98 && cands[j].overlap(&cands[k]) >= 0.98","rsNear(&cands[k],&cands[j])")
if any(v in ("pack48","groups","compact-split") for v in modes[mode]):
 ed("g.disc.Features, g.disc.IndexBytes = int64(len(g.rs.hs)), g.rs.Bytes()", "g.disc.Features, g.disc.IndexBytes = int64(len(g.rs.nodes)), g.rs.Bytes()")
Path(out).write_text(s)
