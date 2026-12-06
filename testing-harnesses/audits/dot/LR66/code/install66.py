from pathlib import Path
import sys
source,out=map(Path,sys.argv[1:])
s=source.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
sub('type xdProg struct {','type xdProg struct {\n\tlr66Alt lr65Plan // experiment only; nil in stock and in non-serving paths')
sub('func (p *xdProg) size() int64 { return int64(len(p.rel))*17 + int64(cap(p.data)) + 160 }','''func (p *xdProg) size() int64 {
	if p.lr66Alt != nil {
		return 176 + p.lr66Alt.resident() // includes the experimental outer wrapper charge
	}
	return int64(len(p.rel))*17 + int64(cap(p.data)) + 160
}''')
sub('func xdExecShared(x *authExecState, pr *xdProg, bases []authBody, q []byte, off int64) (int, error) {','''func xdExecShared(x *authExecState, pr *xdProg, bases []authBody, q []byte, off int64) (int, error) {
	if pr.lr66Alt != nil {
		return pr.lr66Alt.exec(x, bases, q, off)
	}''')
sub('pr := xdCompile(d.hdr.frames[i], ops)','pr := lr66Compile(d.c.pc, d.hdr.frames[i], ops)')
sub('func (b *authPinBody) ReadAt(p []byte, off int64) (int, error) {','''func (b *authPinBody) ReadAt(p []byte, off int64) (int, error) {
	if lr66BasisOn {
		lr66NoteBasis(b.rec.SHA, off, len(p))
	}''')
sub("func (d *authDeltaBody) decodeFrame(i int) ([]xdOp, error) {", "func (d *authDeltaBody) decodeFrame(i int) ([]xdOp, error) {\n\tdefer lr66DecodeStart()()")
out.write_text(s)
