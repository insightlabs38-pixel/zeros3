"""Exact raw 3775 parser refactor, automatic bounded groups on large member count."""
import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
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
// A large concatenation retains only byte boundaries, raw output size and
// count per 256 members; independent later group scans are still verified.
type xzStreamGroup struct{lo,hi,raw int64;count int}
const xzGroupMembers=256
const xzInlineMembers=1024
func planXZStreamBatches(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxStreams int)(small []XZStreamExtent,groups []xzStreamGroup,err error){
 g:=xzStreamGroup{hi:size};count:=0
 e:=walkXZStreamsReverse(ctx,r,size,want,maxIndex,maxStreams,func(x XZStreamExtent)error{
  count++
  if count<=xzInlineMembers{small=append(small,x)}else if small!=nil{small=nil}
  g.lo=x.Offset;g.raw+=x.Raw;g.count++
  if g.count==xzGroupMembers{groups=append(groups,g);g=xzStreamGroup{hi:x.Offset}}
  return nil
 })
 if e!=nil{return nil,nil,e}
 if count<=xzInlineMembers{slices.Reverse(small);return small,nil,nil}
 if g.count!=0{groups=append(groups,g)}
 return nil,groups,nil
}
func visitXZStreamBatches(ctx context.Context,r io.ReaderAt,small []XZStreamExtent,groups []xzStreamGroup,maxIndex int64,emit func(XZStreamExtent)error)error{
 if len(groups)==0{for _,x:=range small{if e:=emit(x);e!=nil{return e}};return nil}
 for i:=len(groups)-1;i>=0;i--{
  g:=groups[i]
  rows,e:=planXZStreams(ctx,io.NewSectionReader(r,g.lo,g.hi-g.lo),g.hi-g.lo,g.raw,maxIndex,g.count)
  if e!=nil{return e}
  if len(rows)!=g.count{return fmt.Errorf("XZ group member count")}
  for _,x:=range rows{x.Offset+=g.lo;if e=emit(x);e!=nil{return e}}
 }
 return nil
}
'''
dec=outer[b:]
dec=dec.replace('plan,e:=planXZStreams(ctx,r,size,want,maxIndex,maxStreams);if e!=nil{return res,e}','small,groups,e:=planXZStreamBatches(ctx,r,size,want,maxIndex,maxStreams);if e!=nil{return res,e}')
dec=dec.replace('for _,p:=range plan{q,e:=decodeXZSingleMember','e=visitXZStreamBatches(ctx,r,small,groups,maxIndex,func(p XZStreamExtent)error{q,e:=decodeXZSingleMember')
dec=dec.replace('out,true);if e!=nil{return res,e};if q.Decoded','out,true);if e!=nil{return e};if q.Decoded')
dec=dec.replace('return res,fmt.Errorf("XZ planned stream differs")','return fmt.Errorf("XZ planned stream differs")')
dec=dec.replace('res.MaxWindow=max(res.MaxWindow,q.MaxWindow)\n }','res.MaxWindow=max(res.MaxWindow,q.MaxWindow);return nil\n });if e!=nil{return res,e}')
assert 'for _,p:=range plan' not in dec and 'visitXZStreamBatches' in dec
newouter=outer[:a]+s+wrapper+dec
p.joinpath('outer.go.txt').write_text(newouter)
marker='type XZStreamExtent struct'
assert old.count(marker)==1
new=old[:old.index(marker)]+newouter
new=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=new.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
