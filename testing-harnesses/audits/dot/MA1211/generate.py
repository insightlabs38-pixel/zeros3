from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
one(a,a+'''
 return parsePackBlocksMode(codec,stored,storedLen,logical,true)
}
func parsePackBlocksMode(codec byte,stored []byte,storedLen int,logical uint32,materialize bool)(packBlocks,error){''')
one('b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)','if materialize {b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)}')
one('b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off','if materialize {b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off}')
a=s.index('func buildRemoteReadIndex(')
b=s.index('\n// parseRemoteReadIndex',a)
pref,f,post=s[:a],s[a:b],s[b:]
for pat,rep in [
    ('var data, buf []byte','''var data,buf []byte
 mode:=ma1211Mode.Load()
 makePayload:=func(n int)[]byte{
  if mode&1==0{return make([]byte,n)}
  start:=len(data)
  data=slices.Grow(data,n)[:start+n]
  return data[start:]
 }
 addPayload:=func(p []byte){if mode&1==0{data=append(data,p...)}}'''),
    ('tbl := make([]byte, packBlockHeader+n*packBlockEntry)','tbl := makePayload(packBlockHeader+n*packBlockEntry)'),
    ('parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical)','parsePackBlocksMode(e.codec,tbl,int(e.stored),e.logical,mode&2==0)'),
    ('data = append(data, tbl...)','addPayload(tbl)'),
    ('rec := make([]byte, e.stored)','rec := makePayload(int(e.stored))'),
    ('data = append(data, rec...)','addPayload(rec)'),
]:
    assert f.count(pat)==1,pat
    f=f.replace(pat,rep,1)
p.write_text(pref+f+post)
