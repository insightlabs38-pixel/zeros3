import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
once('type lmdb09Item struct{key,value []byte;flags uint16;child uint64}','type lmdb09Item struct{key,value []byte;flags uint16;child,overflow,logical uint64;receipt int}')
# Reuse the same bounded reader for overflow continuation pages.
a='d:=&LMDB09Directory{SourceSHA:expected,SourceBytes:size};read:=func(off,n int64)([]byte,error){if e:=ctx.Err();e!=nil{return nil,e};if off<0||n<0||off>size||n>size-off||n>maxPhysical-d.PhysicalBytes||n>int64(math.MaxInt){return nil,fmt.Errorf("LMDB snapshot: physical budget")};p:=make([]byte,n);k,e:=r.ReadAt(p,off);if e!=nil&&e!=io.EOF{return nil,e};if k!=len(p){return nil,io.ErrUnexpectedEOF};d.PhysicalBytes+=n;return p,nil}'
b='''d:=&LMDB09Directory{SourceSHA:expected,SourceBytes:size};readInto:=func(off int64,p []byte)error{if e:=ctx.Err();e!=nil{return e};n:=int64(len(p));if off<0||off>size||n>size-off||n>maxPhysical-d.PhysicalBytes{return fmt.Errorf("LMDB snapshot: physical budget")};k,e:=r.ReadAt(p,off);if e!=nil&&e!=io.EOF{return e};if k!=len(p){return io.ErrUnexpectedEOF};d.PhysicalBytes+=n;return nil};read:=func(off,n int64)([]byte,error){if n<0||n>int64(math.MaxInt)||off<0||off>size||n>size-off||n>maxPhysical-d.PhysicalBytes{return nil,fmt.Errorf("LMDB snapshot: physical budget")};p:=make([]byte,n);if e:=readInto(off,p);e!=nil{return nil,e};return p,nil}'''
once(a,b)
start='pg:=o.Uint64(p[n:]);n+=8;first,e:=page(pg);'
end='d.Pages=append(d.Pages,LMDB09Page{Page:pg,Kind:"overflow",Span:num,Logical:sz,SHA:sha256.Sum256(raw)})'
i=s.index(start);j=s.index(end,i)+len(end)
s=s[:i]+'item.overflow=o.Uint64(p[n:]);item.logical=sz;n+=8'+s[j:]
once('type emitFunc func([]byte,[]byte,uint16)error','''// The physical extent hash always includes padding. Logical digest consumers
 // receive the ordered value bytes without retaining the complete overflow extent.
 overflowStream:=func(it lmdb09Item,emit func([]byte)error)error{
  pg,sz:=it.overflow,it.logical;first,e:=page(pg);if e!=nil{return e};if o.Uint16(first[10:])!=4{return fmt.Errorf("LMDB snapshot: overflow type")};num:=uint64(o.Uint32(first[12:]));if num==0||num-1>current.Last-pg||num>math.MaxInt64/ps||sz>num*ps-16||num*ps>uint64(math.MaxInt){return fmt.Errorf("LMDB snapshot: overflow extent")};h:=sha256.New();h.Write(first);left:=sz;n:=min(left,ps-16);if e=emit(first[16:16+n]);e!=nil{return e};left-=n
  if num>1{scratch:=make([]byte,int(ps));for j:=uint64(1);j<num;j++{if reached[pg+j]{return fmt.Errorf("LMDB snapshot: repeated overflow page")};if e=readInto(int64((pg+j)*ps),scratch);e!=nil{return e};reached[pg+j]=true;h.Write(scratch);n=min(left,ps);if n>0{if e=emit(scratch[:n]);e!=nil{return e};left-=n}}}
  if left!=0{return fmt.Errorf("LMDB snapshot: overflow logical extent")};var digest [32]byte;copy(digest[:],h.Sum(nil));if it.receipt<0||it.receipt>=len(d.Pages){return fmt.Errorf("LMDB snapshot: overflow receipt index")};d.Pages[it.receipt]=LMDB09Page{Page:pg,Kind:"overflow",Span:num,Logical:sz,SHA:digest};return nil
 }
 type emitFunc func([]byte,[]byte,uint16)error
 type emitOverflowFunc func(lmdb09Item)error''')
once('var walk func(LMDB09DB,string,int,emitFunc)error','var walk func(LMDB09DB,string,int,emitFunc,emitOverflowFunc)error')
once('walk=func(desc LMDB09DB,mode string,nesting int,emit emitFunc)error','walk=func(desc LMDB09DB,mode string,nesting int,emit emitFunc,emitOverflow emitOverflowFunc)error')
once('d.Pages=append(d.Pages,LMDB09Page{Page:pg,Kind:kind,Items:len(items),SHA:sha256.Sum256(p)})','leafReceipt:=LMDB09Page{Page:pg,Kind:kind,Items:len(items),SHA:sha256.Sum256(p)};if flag&1!=0{d.Pages=append(d.Pages,leafReceipt)}')
once('for _,x:=range items{if x.flags&6==6','''// Reserve overflow receipt slots in original encounter order before the leaf
   // and any nested duplicate directories. Payloads stream in logical order.
   for j:=range items{if items[j].flags&1!=0{items[j].receipt=len(d.Pages);d.Pages=append(d.Pages,LMDB09Page{})}}
   d.Pages=append(d.Pages,leafReceipt)
   for _,x:=range items{if x.flags&1!=0{
     if x.flags!=1{return bad()};if emitOverflow!=nil{if logicalCount>=maxRecords{return bad()};logicalCount++;count++;if e=emitOverflow(x);e!=nil{return e}}else{v:=[]byte{};if e=overflowStream(x,func(p []byte)error{v=append(v,p...);return nil});e!=nil{return e};if e=output(x.key,v,x.flags);e!=nil{return e}}
    }else if x.flags&6==6''')
once('func(k,v []byte,f uint16)error{return output(x.key,k,0)});','func(k,v []byte,f uint16)error{return output(x.key,k,0)},nil);')
once('v.LogicalBytes+=uint64(len(k))+uint64(len(p));return nil});copy(v.SHA[:],h.Sum(nil));','''v.LogicalBytes+=uint64(len(k))+uint64(len(p));return nil},func(it lmdb09Item)error{
 var lengths [16]byte;o.PutUint64(lengths[:],uint64(len(it.key)));o.PutUint64(lengths[8:],it.logical);h.Write(lengths[:]);h.Write(it.key);if e:=overflowStream(it,func(p []byte)error{h.Write(p);return nil});e!=nil{return e};v.Count++;v.LogicalBytes+=uint64(len(it.key))+it.logical;return nil
 });copy(v.SHA[:],h.Sum(nil));''')
once('freePages[pg]=true;prev=pg};return nil});if e!=nil','freePages[pg]=true;prev=pg};return nil},nil);if e!=nil')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
