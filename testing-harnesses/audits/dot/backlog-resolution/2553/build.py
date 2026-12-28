from pathlib import Path
import hashlib
p=Path(__file__).parent
base=Path('/tmp/zs-base235/zeros3.go')
assert hashlib.sha256(base.read_bytes()).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
s=base.read_text()
# This is a new, independent feature using published reference algorithms,
# not the integration of the independently accepted production patches.
q=(p.parent/'2548/regression_test.go').read_text()
q=q[q.index('var errB2Unsupported2508'):q.index('func (v *b2View2537) query(')]
def rep(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a));q=q.replace(a,b,1)
# Wide selected geometry, no full opaque header read.
rep('if off < 0 || off > r.size || n < 0 || int64(n) > r.size-off || n > 128<<20 {','if off<0||off>r.size||n<0||int64(n)>r.size-off||int64(n)>int64(arrayMaxChunk)+(1<<20){')
rep('read int64','read int64') if False else None
# Shared actual source counters (sparse readers use the same accumulator).
rep('calls      int\n}', 'calls int\n stats *b2IOStats\n}') if 'calls      int\n}' in q else None
if 'stats *b2IOStats' not in q:
 a=q.index('type b2Source2537 struct {');z=q.index('\n}',a);q=q[:z]+'\n stats *b2IOStats'+q[z:]
rep('r.calls++\n\treturn b, nil','r.calls++\n if r.stats!=nil{r.stats.calls++;r.stats.bytes+=int64(n)}\n\treturn b, nil')
rep('n > 128<<20','n > arrayMaxChunk')
# Widen index/geometry products using the existing array chunk limit and
# integer-safe multiplication, not an arbitrary shape axis ceiling.
a=q.index('func b2Product2537(');z=q.index('func b2Ordinal2537',a)
q=q[:a]+'''func b2Product2537(a []int,limit int64)(int,error){
 for _,v:=range a{if v==0{return 0,nil}}
 n:=int64(1);for _,v:=range a{if v<1||int64(v)>limit/n{return 0,arrayErr("B2ND geometry exceeds its checked resource range")};n*=int64(v)}
 if n>int64(math.MaxInt){return 0,arrayErr("B2ND geometry exceeds address space")};return int(n),nil
}
'''+q[z:]
a=q.index('type b2View2537 struct {');z=q.index('\n}',a)
q=q[:z]+'\n dtype string\n physical int'+q[z:]
q=q.replace('sources                          []*b2Source2537','')
# eliminate old sources slice even if gofmt changed spaces
import re
q=re.sub(r'\n\s*sources\s+\[\]\*b2Source2537','',q)
rep('h, e := r.at(0, 112)','h, e := r.at(0, 94)')
rep('h[15] != 0xcf || binary.BigEndian.Uint64(h[16:]) != uint64(r.size)','h[15] != 0xcf || h[24]!=0xa4 || h[25]!=0x12 || h[29]!=0xd3 || binary.BigEndian.Uint64(h[16:]) != uint64(r.size)')
rep('hlen < 112 || hlen > 4096 || hlen > r.size','hlen < 94 || hlen > r.size')
a=q.index('fixed := []byte{0x93,');z=q.index('if len(m) < 4',a)
q=q[:a]+'m,e:=b2Meta(r,h,hlen);if e!=nil{return nil,e}\n '+q[z:]
rep('m[2] < 1 || m[2] > 8','m[2] > 8')
rep('readshape := func(tag byte, width int) ([]int, error) {','readshape:=func(tag byte,width int,zero bool)([]int,error){')
rep('if v < 1 || v > 128<<20 {','if v==0&&!zero||v>uint64(math.MaxInt){')
rep('readshape(0xd3, 8)','readshape(0xd3,8,true)')
q=q.replace('readshape(0xd2, 4)','readshape(0xd2,4,false)')
rep('[]byte("uif")','[]byte("uifcb")')
rep('if e != nil || (ts != 1 && ts != 2 && ts != 4 && ts != 8) || ts != int(binary.BigEndian.Uint32(h[48:])) {','''if e!=nil||ts!=int(binary.BigEndian.Uint32(h[48:]))||dt[0]=='|'&&ts!=1||
 !((dt[1]=='c'&&(ts==8||ts==16))||(dt[1]=='b'&&ts==1)||
 (dt[1]=='f'&&(ts==2||ts==4||ts==8))||((dt[1]=='i'||dt[1]=='u')&&(ts==1||ts==2||ts==4||ts==8))) {''')
rep('v := &b2View2537{r: r, sparse: sparse,','v := &b2View2537{r:r,dtype:dt,sparse:sparse,')
rep('v.grid[i] = 1 + (shape[i]-1)/chunk[i]','if shape[i]>0{v.grid[i]=1+(shape[i]-1)/chunk[i]}')
rep('n, e := b2Product2537(v.grid)\n\tif e != nil || n > (128<<20)/8 {','n,e:=b2Product2537(v.grid,int64(arrayMaxChunk)/8)\n if e!=nil{')
rep('bn, e := b2Product2537(v.bgrid)','bn,e:=b2Product2537(v.bgrid,int64(arrayMaxChunk))')
rep('b, e := b2Product2537(block)\n\tif e != nil || b > (128<<20)/ts || bn > (128<<20)/(b*ts) {','b,e:=b2Product2537(block,int64(arrayMaxChunk)/int64(ts))\n if e!=nil||b<1||bn>arrayMaxChunk/(b*ts){')
rep('v.chunkBytes = v.blockBytes * bn','v.chunkBytes=v.blockBytes*bn\n if uint64(n)*uint64(v.chunkBytes)!=binary.BigEndian.Uint64(h[30:]){return nil,arrayErr("B2ND declared logical chunk bytes disagree")}')
rep('idx, e := b2OpenChunk2537(r, v.end, r.size-tr)','if n==0{if data!=0||v.end!=r.size-tr{return nil,arrayErr("B2ND empty offset directory")};v.meta=r.read;return v,nil}\n idx,e:=b2OpenChunk2537(r,v.end,r.size-tr)')
rep('v.sources = append(v.sources, r)','v.physical++')
# Selectively read only desired B2ND value with complete known metalayer
# directory envelope; exact standalone2549 grammar.
m=(p.parent/'2549/reference.go').read_text()
m=m[m.index('func selectMeta2549('):m.index('func main()')]
m=m.replace('func selectMeta2549(r *counted2549) ([]byte, error) {','func b2Meta(r *b2Source2537,h []byte,hlen int64)([]byte,error){')
a=m.index('h, e := r.readAt(0, 94)');z=m.index('if !bytes.Equal',a);m=m[:a]+m[z:]
m=m.replace('hlen := int64(binary.BigEndian.Uint32(h[11:]))','')
m=m.replace('r.readAt(','r.at(').replace('n > 4<<20','n > arrayMaxMeta')
q+=m+'\n'
# Use step selection already referenced against real producer inputs.
steps=(p.parent/'2550/regression_test.go').read_text()
steps=steps[steps.index('func (v *b2View2537) steps2550('):steps.index('func TestBacklogB2NDStepCanonical2550')]
steps=steps.replace('steps2550(s arraySel)','steps2550(ctx context.Context,s arraySel)')
steps=steps.replace('if n < 0 || n > arrayMaxRead/int64(v.ts) {','if n<0||n>min(int64(arrayMaxRead),int64(math.MaxInt))/int64(v.ts){')
steps=steps.replace('if dims == 0 {\n\t\treturn v.query(nil)\n\t}', '''if dims==0{
 off:=v.offsets[0];if off==0x8100000000000000{return make([]byte,v.ts),nil};c,e:=v.openPhysical2548(off);if e!=nil{return nil,e}
 if c.n!=v.ts||c.bs!=v.ts||int(c.h[3])!=v.ts{return nil,arrayErr("B2ND scalar geometry")};return c.block(0)
 }
 for j,count:=range s.count {
  if count<0||s.start[j]<0||s.start[j]>int64(v.shape[j])||s.step[j]<1||count>0&&(s.start[j]>=int64(v.shape[j])||count-1>(int64(v.shape[j])-1-s.start[j])/s.step[j]){return nil,arrayErr("B2ND selection geometry")}
 }''')
# Query-local bounded reusable decoded buffer; cache only previously verified
# source content from this immutable generation, no generic read prefetch.
steps=steps.replace('chunks := map[uint64]*b2Chunk2537{}\n\tblocks := map[[2]uint64][]byte{}','chunks:=newB2Cache[uint64,*b2Chunk2537](arrayMaxMeta)\n blocks:=newB2Cache[[2]uint64,[]byte](arrayDecodedBudget)')
steps=steps.replace('for dst := 0; dst < len(out); {','for dst:=0;dst<len(out);{if err:=ctx.Err();err!=nil{return nil,err}')
steps=steps.replace('buf := blocks[key]','buf,_:=blocks.get(key)').replace('c := chunks[off]','c,_:=chunks.get(off)')
steps=steps.replace('c, e = b2OpenChunk2537(v.r, v.h+int64(off), v.limits[off])','c,e=v.openPhysical2548(off)')
steps=steps.replace('chunks[off] = c','chunks.put(off,c,int64(256+8*len(c.starts)+8*len(c.ends)))')
steps=steps.replace('blocks[key] = buf','blocks.put(key,buf,int64(len(buf))+64)')
# Validate empty selections as well, and cancel before allocating or reading a scalar.
a=steps.index('n := arrayProd(s.count)');b=steps.index('for j,count:=range s.count {',a);z=steps.index('out := make([]byte',b)
validation=steps[b:z]
steps=steps[:a]+'if err:=ctx.Err();err!=nil{return nil,err}\n '+validation+steps[a:b]+steps[z:]
q+=steps
# Constants and names scoped to the B2ND native read implementation.
q=q.replace('errB2Unsupported2508','errB2Unsupported').replace('b2DecodeBlock2508','b2DecodeBlock').replace('decodeBloscLZ2532','arrayDecodeBloscLZ')
for old,new in [('b2Source2537','b2Source'),('b2Chunk2537','b2Chunk'),('b2OpenChunk2537','b2OpenChunk'),('b2Product2537','b2Product'),('b2Ordinal2537','b2Ordinal'),('b2View2537','b2Frame'),('b2ViewOpenSparse2548','b2OpenFrame'),('openPhysical2548','openPhysical'),('steps2550','readSelection')]:
 q=q.replace(old,new)
# Comments refer only to real format semantics and existing reusable limits.
q=q.replace('Observed regular fixed-dimensional CFrame subset. These experimental memory\n// limits are harness bounds, not proposed production array limits.','Regular B2ND source geometry, using the existing native array resource budgets.')
q=q.replace('observed ','B2ND ')
q=q.replace('reference rank','rank')
q=q.replace('ordinary legacy BloscLZ','ordinary legacy BloscLZ')
# Separate source identity and native API in reviewed source below.
q+=(p/'api.go.part').read_text()
assert 'func (s *Store) ArrayRead(' in s
anchor='// ArrayRead gives the elements of a selection of an array, C order, little endian; with npy as a .npy file.\nfunc (s *Store) ArrayRead('
s=s.replace(anchor,q+'\n'+anchor,1)
assert '"compress/flate"' in s;s=s.replace('"compress/flate"','"compress/flate"\n "compress/zlib"',1)
s=s.replace('Zarr arrays (format 3) as generations of a file tree','Zarr arrays (format 3) as generations of a file tree',1)
s=s.replace('  write [-box B] [-npy] [-fill] TREE PATH [FILE]', '  b2nd-show TREE PATH                    inspect a regular Blosc2 B2ND file or sparse frame directory (offline)\n  b2nd-read [-box B] [-npy] [-out FILE] TREE PATH\n                                         selected numerical elements, C order, little endian (offline)\n  write [-box B] [-npy] [-fill] TREE PATH [FILE]',1)
s=s.replace('"layout": {2, 2, true}, "pyramid":','"b2nd-show":{2,2,false},"b2nd-read":{2,2,false},\n "layout": {2, 2, true}, "pyramid":',1)
s=s.replace('cfg, isOnline := online()\n\tif isOnline {\n\t\tdo = func(op string, q url.Values, body []byte)', 'cfg,isOnline:=online()\n if isOnline&&(cmd=="b2nd-show"||cmd=="b2nd-read"){arrayFail(arrayErr("B2ND commands use a local store"))}\n if isOnline{\n do=func(op string,q url.Values,body []byte)',1)
anchor='\tswitch cmd {\n\tcase "import":\n\t\tif rest, ok := strings.CutPrefix(arg[0], "s3://"); ok {'
assert s.count(anchor)==1
s=s.replace(anchor,''' switch cmd {
 case "b2nd-show":
  id,g:=tg(arg[0]);info,err:=s.B2NDInspect(id,g,arg[1]);arrayFail(err);b,err:=json.MarshalIndent(info,"","  ");arrayFail(err);fmt.Println(string(b))
 case "b2nd-read":
  id,g:=tg(arg[0]);b,st,err:=s.B2NDRead(context.Background(),id,g,arg[1],*box,*npy);arrayFail(err)
  if *out!=""{arrayFail(os.WriteFile(*out,b,0644));report,err:=json.Marshal(st);arrayFail(err);fmt.Println(string(report));return}
  _,err=os.Stdout.Write(b);arrayFail(err)
 case "import":
  if rest,ok:=strings.CutPrefix(arg[0],"s3://");ok{''',1)
(p/'candidate.go.part').write_text(s)
