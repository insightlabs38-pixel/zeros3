import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
once('Items int;SHA [32]byte}', 'Items int;SHA [32]byte;PageSHA [][32]byte}')
once('d.Pages=append(d.Pages,LMDB09Page{Page:pg,Kind:"overflow",Span:num,Logical:sz,SHA:sha256.Sum256(raw)})','parts:=make([][32]byte,num);for j:=uint64(0);j<num;j++{parts[j]=sha256.Sum256(raw[j*ps:(j+1)*ps])};d.Pages=append(d.Pages,LMDB09Page{Page:pg,Kind:"overflow",Span:num,Logical:sz,SHA:sha256.Sum256(raw),PageSHA:parts})')
once('func(v *LMDB09LookupView)ReadPoint(ctx context.Context,name string,key []byte,maxPhysical,maxOutput int64,maxValues,maxDepth int)(LMDB09PointReceipt,error){','''func(v *LMDB09LookupView)ReadPoint(ctx context.Context,name string,key []byte,maxPhysical,maxOutput int64,maxValues,maxDepth int)(LMDB09PointReceipt,error){
 return v.lmdb09ReadSelected(ctx,name,key,maxPhysical,maxOutput,maxValues,maxDepth,false,0,0)
}
// ReadValueRange verifies only the touched physical pages of a single ordinary
// value, against the immutable exact source directory. Duplicate groups use
// ReadPoint, not this single-value interface. Range receipt hashes the output.
func(v *LMDB09LookupView)ReadValueRange(ctx context.Context,name string,key []byte,off,n,maxPhysical,maxOutput int64,maxDepth int)(LMDB09PointReceipt,error){
 if off<0||n<0{return LMDB09PointReceipt{},fmt.Errorf("LMDB range: negative extent")}
 return v.lmdb09ReadSelected(ctx,name,key,maxPhysical,maxOutput,1,maxDepth,true,off,n)
}
func(v *LMDB09LookupView)lmdb09ReadSelected(ctx context.Context,name string,key []byte,maxPhysical,maxOutput int64,maxValues,maxDepth int,rangeOnly bool,off,n int64)(LMDB09PointReceipt,error){''')
once('result.Found=true\n   if a.flags&6==6','''result.Found=true
   if rangeOnly{
    if a.flags&6!=0||desc.Flags&4!=0{return bad("range requires ordinary value")};if uint64(off)>a.valueLen||uint64(n)>a.valueLen-uint64(off)||n>maxOutput||n>int64(math.MaxInt){return bad("range extent or budget")}
    if a.flags&1==0{if e=add(a.value[off:off+n]);e!=nil{return LMDB09PointReceipt{},e}}else{
     x,ok:=v.pages[a.overflow];if !ok||x.Kind!="overflow"||x.Logical!=a.valueLen||uint64(len(x.PageSHA))!=x.Span{return bad("range page receipt")};if n==0{if e=add(nil);e!=nil{return LMDB09PointReceipt{},e}}else{
      start,end:=off+16,off+16+n;first,last:=start/ps,(end-1)/ps;if uint64(last)>=x.Span||a.overflow>uint64(math.MaxInt64/ps)-uint64(last){return bad("range physical extent")}
      out:=make([]byte,int(n));for j:=first;j<=last;j++{if ps>maxPhysical-result.PhysicalBytes{return bad("range physical budget")};if e=ctx.Err();e!=nil{return LMDB09PointReceipt{},e};b:=make([]byte,int(ps));k,err:=v.r.ReadAt(b,int64(a.overflow+uint64(j))*ps);if err!=nil&&err!=io.EOF{return LMDB09PointReceipt{},err};result.PhysicalBytes+=int64(k);if k!=len(b)||sha256.Sum256(b)!=x.PageSHA[j]{return bad("range source page changed")};lo,hi:=max(start,j*ps),min(end,(j+1)*ps);copy(out[lo-start:hi-start],b[lo-j*ps:hi-j*ps])}
      if e=add(out);e!=nil{return LMDB09PointReceipt{},e}
     }
    };break
   }
   if a.flags&6==6''')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
