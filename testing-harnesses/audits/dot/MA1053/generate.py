from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''			b.pv = dwDcore_newPageView(b.base, b.wr.BaseSize, b.wp.PageSize, b.wp.CachePages)'''
n='''            psz,cap:=b.wp.PageSize,b.wp.CachePages
            if width:=int(ma1053Mode.Load());width>0 {
             psz=width<<10
             cap=b.wp.PageSize*b.wp.CachePages/psz
            }
            ma1053Views.Add(1)
			b.pv = dwDcore_newPageView(b.base, b.wr.BaseSize, psz,cap)'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''func (w *dwDcoreWRecord) decodeFrame(i int, base *dwDcore_pageView, out []byte) error {
'''
assert s.count(o)==1
s=s.replace(o,o+''' before:=base.Reads
 defer func(){ma1053Logical.Add(base.Reads-before);ma1053Frames.Add(1)}()
''',1)
o='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}'''
assert s.count(o)==1
s=s.replace(o,'''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
        n,e:=f.File.ReadAt(p,off)
        ma1053PackCalls.Add(1);ma1053PackBytes.Add(int64(n))
        return n,e
	}''',1)
(p/'src'/'zeros3.go').write_text(s)
