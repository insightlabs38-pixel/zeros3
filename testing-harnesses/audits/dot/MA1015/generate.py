from pathlib import Path
p=Path(__file__).resolve().parent
src=p.parent/'ma1009/src'
s=(src/'zeros3.go').read_text()
a=s.index('func gf2FrameProgram(');b=s.index('func bitPatchApplyFrame(',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('''	emitLiteral(len(target))
	if len(out) >= 1+len(target) {''','''
 if ma1015Mode.Load()&1!=0{
  tail:=len(target)-lit
  if tail>0{
   encoded:=tail+max(1,(bits.Len64(uint64(tail)<<1)+6)/7)
   if len(out)+encoded>=1+len(target){return append([]byte{0},target...),gf2FrameStats{}}
  }
 }
 emitLiteral(len(target))
 if len(out)>=1+len(target){''')
edit('''	var out gf2NativePatch
	rep := repObject{Kind: repKindBitPatch, Size: int64(len(target)), Members: slices.Clone(sources)}
	rep.Recipe = binary.AppendUvarint(nil, uint64(len(sources)))''','''
 var out gf2NativePatch
 rep:=repObject{Kind:repKindBitPatch,Size:int64(len(target))}
 var recipe []byte
 if ma1015Mode.Load()&2!=0&&len(target)<=bitPatchMaxObject&&len(sources)<=bitPatchMaxSourceRecords{
  frames:=(len(target)+bitPatchFrameSize-1)/bitPatchFrameSize
  rep.Members=make([]repMember,len(sources),len(sources)+frames)
  copy(rep.Members,sources)
  out.programs=make([][]byte,0,frames)
  recipe=make([]byte,0,binary.MaxVarintLen64+frames*sha256.Size)
 }else{rep.Members=slices.Clone(sources)}
 rep.Recipe=binary.AppendUvarint(recipe,uint64(len(sources)))''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
t=(p.parent/'ma1008/src'/'ma1008_test.go').read_text().replace('MA1008','MA1015').replace('ma1008','ma1015')
t=t.replace('[]int64{0, 1, 2, 4, 8, 15, 16}','[]int64{0, 1, 2, 3, 16}')
assert '[]int64{0, 1, 2, 3, 16}' in t
t=t.replace('func TestMA1015NativeBitPlanner(t *testing.T) {','func TestMA1015NativeBitPlanner(t *testing.T) {\n ma1009Mode.Store(2)\n defer ma1009Mode.Store(0)')
assert 'ma1009Mode.Store(2)' in t
(p/'src'/'ma1015_test.go').write_text(t)
(p/'src'/'ma1009_test.go').write_text((src/'ma1009_test.go').read_text())
