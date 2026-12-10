from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func xdDecodeFrameWith(');b=s.index('// xdLZRCDecode',a);r=s[a:b]
o='''func xdDecodeFrameWith(h *xdHeader, i int, payload []byte, dict func([]xdDictSeg) ([]byte, error)) ([]xdOp, error) {
'''
assert r.count(o)==1 and r.count('\n\tvar ops []xdOp\n')==1
r=r.replace(o,o+'''return xdDecodeFrameInto(h,i,payload,dict,nil)
}
func xdDecodeFrameInto(h *xdHeader, i int, payload []byte, dict func([]xdDictSeg) ([]byte, error),ops []xdOp) ([]xdOp, error) {
''',1).replace('\n\tvar ops []xdOp\n','\n',1)
s=s[:a]+r+s[b:]
o='''func (w *dwDcoreWRecord) segmentOps(sg dwDcore_seg, fn func(xdOp) error) error {
	if w.coded {
		payload := make([]byte, sg.plen)'''
n='''func (w *dwDcoreWRecord) segmentOps(sg dwDcore_seg, fn func(xdOp) error) error {
 return w.segmentOpsInto(sg,nil,fn)
}
type ma1048Scratch struct {ops []xdOp; payload []byte}
func (w *dwDcoreWRecord) segmentOpsInto(sg dwDcore_seg, z *ma1048Scratch, fn func(xdOp) error) error {
	if w.coded {
        mode:=ma1048Mode.Load()
        var payload []byte
        if z!=nil&&mode&2!=0&&sg.plen<=128<<10 {
          if int64(cap(z.payload))<sg.plen {z.payload=make([]byte,sg.plen)}
          payload=z.payload[:sg.plen]
        } else {payload=make([]byte,sg.plen)}
'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''		ops, err := xdDecodeFrameWith(&h, 0, payload, nil)
		if err != nil {
			return dwDcoreErrWindowFormat
		}
		for _, o := range ops {
			if err := fn(o); err != nil {
				return err
			}
		}
		return nil'''
n='''		var reuse []xdOp
        if z!=nil&&mode&1!=0 {reuse=z.ops[:0]}
		ops, err := xdDecodeFrameInto(&h, 0, payload, nil,reuse)
		if err != nil {
            clear(reuse[:cap(reuse)])
			return dwDcoreErrWindowFormat
		}
        if z!=nil&&mode&1!=0 {
         defer clear(ops)
         if cap(ops)<=2048 {z.ops=ops[:0]}else{z.ops=nil}
        }
		for _, o := range ops {
			if err := fn(o); err != nil {
				return err
			}
		}
		return nil'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''func (w *dwDcoreWRecord) frameOps(i int, fn func(xdOp) error) error {
	f := w.frames[i]'''
n='''func (w *dwDcoreWRecord) frameOps(i int, fn func(xdOp) error) error {
 return w.frameOpsInto(i,nil,fn)
}
func (w *dwDcoreWRecord) frameOpsInto(i int,z *ma1048Scratch, fn func(xdOp) error) error {
	f := w.frames[i]'''
assert s.count(o)==1
s=s.replace(o,n,1).replace('if err := w.segmentOps(sg, fn); err != nil {','if err := w.segmentOpsInto(sg,z,fn); err != nil {',1)
o='''type dwDcore_pageView struct {
	r     io.ReaderAt'''
n='''type dwDcore_pageView struct {
 scratch ma1048Scratch
	r     io.ReaderAt'''
assert s.count(o)==1
s=s.replace(o,n,1)
o='''	if err := w.frameOps(i, func(o xdOp) error {
		dst := out'''
n='''    var z *ma1048Scratch
    if ma1048Mode.Load()!=0 {z=&base.scratch}
	if err := w.frameOpsInto(i,z, func(o xdOp) error {
		dst := out'''
assert s.count(o)==1
s=s.replace(o,n,1)
(p/'src'/'zeros3.go').write_text(s)
