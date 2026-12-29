import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
# Reuse the exact callback parser refactoring from independently drafted 3819,
# not its group mechanism or its native engine. Input stays exact 3775.
outer=(p.parent/'3775/outer.go.txt').read_text()
a=outer.index('func planXZStreams(');b=outer.index('func DecodeXZConcatenated(')
s=outer[a:b]
s=s.replace('func planXZStreams(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxStreams int)([]XZStreamExtent,error)','func walkXZStreamsReverse(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxStreams int,emit func(XZStreamExtent)error)error')
s=s.replace('var rev []XZStreamExtent','count:=0').replace('len(rev)','count')
x='rev=append(rev,XZStreamExtent{Offset:start,Wire:end-start,Raw:raw,Blocks:blocks,Padding:pad,Flags:f[9]});total+=raw;end=start'
y='if e:=emit(XZStreamExtent{Offset:start,Wire:end-start,Raw:raw,Blocks:blocks,Padding:pad,Flags:f[9]});e!=nil{return e};count++;total+=raw;end=start'
assert s.count(x)==1;s=s.replace(x,y)
assert s.count('slices.Reverse(rev);return rev,nil')==1;s=s.replace('slices.Reverse(rev);return rev,nil','return nil').replace('return nil,','return ')
wrapper='''
func planXZStreams(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxStreams int)([]XZStreamExtent,error){
 var rev []XZStreamExtent
 if e:=walkXZStreamsReverse(ctx,r,size,want,maxIndex,maxStreams,func(x XZStreamExtent) error{rev=append(rev,x);return nil});e!=nil{return nil,e}
 slices.Reverse(rev);return rev,nil
}
const xzCompactInline=128
// The offsets of adjacent stream members follow their wire lengths and
// padding, so a compact private descriptor encodes four unsigned fields and
// check ID rather than a redundant full offset and Go alignment.
func appendXZCompact(p []byte,x XZStreamExtent)([]byte,error){
 at:=len(p)
 p=binary.AppendUvarint(p,uint64(x.Wire));p=binary.AppendUvarint(p,uint64(x.Raw))
 p=binary.AppendUvarint(p,uint64(x.Blocks));p=binary.AppendUvarint(p,uint64(x.Padding));p=append(p,x.Flags)
 n:=len(p)-at;if n>41{return nil,fmt.Errorf("XZ compact descriptor size")};return append(p,byte(n)),nil
}
func planXZCompact(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxStreams int)(small []XZStreamExtent,packed []byte,count int,err error){
 e:=walkXZStreamsReverse(ctx,r,size,want,maxIndex,maxStreams,func(x XZStreamExtent)error{
  count++
  if count<=xzCompactInline{small=append(small,x);return nil}
  if small!=nil{
   for _,q:=range small{var e error;packed,e=appendXZCompact(packed,q);if e!=nil{return e}}
   small=nil
  }
  var e error;packed,e=appendXZCompact(packed,x);return e
 })
 if e!=nil{return nil,nil,0,e}
 if len(small)>0{slices.Reverse(small)}
 return small,packed,count,nil
}
func visitXZCompact(small []XZStreamExtent,p []byte,size int64,count int,emit func(XZStreamExtent)error)error{
 if len(small)>0{for _,x:=range small{if e:=emit(x);e!=nil{return e}};return nil}
 var at int64;seen:=0
 for len(p)>0{
  n:=int(p[len(p)-1]);p=p[:len(p)-1]
  if n<5||n>41||n>len(p){return fmt.Errorf("XZ compact descriptor length")}
  q:=p[len(p)-n:];p=p[:len(p)-n]
  var v [4]int64
  for i:=range v{x,k:=binary.Uvarint(q);if k<=0||x>math.MaxInt64{return fmt.Errorf("XZ compact descriptor integer")};v[i]=int64(x);q=q[k:]}
  if len(q)!=1||at>size||v[0]>size-at||v[3]>size-at-v[0]{return fmt.Errorf("XZ compact descriptor extent")}
  if e:=emit(XZStreamExtent{Offset:at,Wire:v[0],Raw:v[1],Blocks:v[2],Padding:v[3],Flags:q[0]});e!=nil{return e}
  at+=v[0]+v[3];seen++
 }
 if at!=size||seen!=count{return fmt.Errorf("XZ compact descriptor total")}
 return nil
}
'''
dec=outer[b:]
dec=dec.replace('plan,e:=planXZStreams(ctx,r,size,want,maxIndex,maxStreams);if e!=nil{return res,e}','small,packed,count,e:=planXZCompact(ctx,r,size,want,maxIndex,maxStreams);if e!=nil{return res,e}')
dec=dec.replace('for _,p:=range plan{q,e:=decodeXZSingleMember','e=visitXZCompact(small,packed,size,count,func(p XZStreamExtent)error{q,e:=decodeXZSingleMember')
dec=dec.replace('out,true);if e!=nil{return res,e};if q.Decoded','out,true);if e!=nil{return e};if q.Decoded')
dec=dec.replace('return res,fmt.Errorf("XZ planned stream differs")','return fmt.Errorf("XZ planned stream differs")')
dec=dec.replace('res.MaxWindow=max(res.MaxWindow,q.MaxWindow)\n }','res.MaxWindow=max(res.MaxWindow,q.MaxWindow);return nil\n });if e!=nil{return res,e}')
assert 'for _,p:=range plan' not in dec and 'visitXZCompact' in dec
newouter=outer[:a]+s+wrapper+dec
p.joinpath('outer.go.txt').write_text(newouter)
marker='type XZStreamExtent struct';assert old.count(marker)==1
new=old[:old.index(marker)]+newouter
new=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=new.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
