from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''func (w *dwDcoreWRecord) decodeFrame(i int, base *dwDcore_pageView, out []byte) error {
'''
n=o+''' before:=base.Reads
 defer func(){ma1051Logical.Add(base.Reads-before);ma1051Frames.Add(1)}()
 mode:=ma1051Mode.Load()
 if mode!=0&&w.coded&&w.BaseSize>int64(base.cap)*base.psz {
  return ma1051Decode(w,i,base,out,mode)
 }
'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''	err   error
}

func dwDcore_newPageView'''
n='''	err   error
 ma1051Queue []ma1051Copy
}

func dwDcore_newPageView'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}'''
assert s.count(o)==1
s=s.replace(o,'''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
        n,e:=f.File.ReadAt(p,off)
        ma1051PackCalls.Add(1);ma1051PackBytes.Add(int64(n))
        return n,e
	}''',1)
(p/'src'/'zeros3.go').write_text(s)
