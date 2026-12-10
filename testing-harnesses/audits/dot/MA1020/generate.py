from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1014/src/zeros3.go').read_text()
anchor='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}
'''
assert s.count(anchor)==1
s=s.replace(anchor,'''func (f *packFile) ReadAt(p []byte,off int64)(int,error){
 if f.body==nil{
  n,e:=f.File.ReadAt(p,off)
  ma1020PackCalls.Add(1)
  ma1020PackBytes.Add(int64(n))
  return n,e
 }
''')
size='bitPatchFrameSize                = 32 << 10'
assert s.count(size)==1
(p/'src32'/'zeros3.go').write_text(s)
(p/'src16'/'zeros3.go').write_text(s.replace(size,'bitPatchFrameSize                = 16 << 10'))
