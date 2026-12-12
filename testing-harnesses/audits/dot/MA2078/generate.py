from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def patch(a,b,old,new):
 global s
 i=s.index(a);j=s.index(b,i);r=s[i:j]
 assert r.count(old)==1,(a,old,r.count(old))
 s=s[:i]+r.replace(old,new,1)+s[j:]
D='func xdDecodeFrameWith('
L='// xdLZRCDecode'
sig='func xdDecodeFrameWith(h *xdHeader, i int, payload []byte, dict func([]xdDictSeg) ([]byte, error)) ([]xdOp, error) {'
patch(D,L,sig,sig+'''
 return xdDecodeFrameCharged(h,i,payload,dict,nil)
}

// xdDecodeFrameCharged reports the reachable byte-slice and operation
// backing capacities when these operations are retained by a body.
func xdDecodeFrameCharged(h *xdHeader,i int,payload []byte,dict func([]xdDictSeg)([]byte,error),charge *int64)([]xdOp,error){''')
patch(D,L,'prog := payload','prog := payload\n var retainedPrefix int64')
patch(D,L,'prog, err = xdLZRCDecode(payload, d, limit)','prog, err = xdLZRCDecode(payload, d, limit)\n retainedPrefix=int64(len(d))')
patch(D,L,'return ops, nil','''if charge!=nil{
  *charge=int64(cap(ops))*80
  for _,op:=range ops{
   if len(op.lit)>0||len(op.res)>0{
    *charge+=int64(cap(prog))+retainedPrefix
    break
   }
  }
 }
 return ops,nil''')
A='type authDeltaBody struct'
B='const authServedFrameBytes'
p0=s.index(A)
s=s[:p0]+'''type xdLocalFrame struct{
 ops []xdOp
 charge int64
}

'''+s[p0:]
patch(A,B,'frames map[int][]xdOp','frames map[int]xdLocalFrame')
A='func (d *authDeltaBody) decodeFrame('
B='// xdOpScratch'
patch(A,B,'func (d *authDeltaBody) decodeFrame(i int) ([]xdOp, error) {','''func (d *authDeltaBody) decodeFrame(i int) ([]xdOp,error){
 return d.decodeFrameCharged(i,nil)
}

func (d *authDeltaBody) decodeFrameCharged(i int,charge *int64) ([]xdOp, error) {''')
patch(A,B,'return xdDecodeFrameWith(&d.hdr, i, buf, d.dict)','return xdDecodeFrameCharged(&d.hdr,i,buf,d.dict,charge)')
A='func (d *authDeltaBody) sharedFrame('
B='func (c *authCtx) newDelta'
patch(A,B,'ops, ok := d.frames[i]','frame, ok := d.frames[i]\n ops,charge := frame.ops,frame.charge')
patch(A,B,'if ops, err = d.decodeFrame(i); err != nil {','if ops, err = d.decodeFrameCharged(i,&charge); err != nil {')
patch(A,B,'d.retainFrame(i, ops)','d.retainFrame(i, ops,charge)')
A='func (c *authCtx) newDelta'
B='func (d *authDeltaBody) Size'
patch(A,B,'frames: map[int][]xdOp{}','frames: map[int]xdLocalFrame{}')
A='func (d *authDeltaBody) loadFrame('
B='// keepFrame'
patch(A,B,'if ops, ok := d.frames[i]; ok {\n\t\treturn ops, nil','if entry,ok := d.frames[i];ok{\n return entry.ops,nil')
patch(A,B,'ops, err := xdDecodeFrameWith(&d.hdr, i, buf, d.dict)','var charge int64\n ops,err:=xdDecodeFrameCharged(&d.hdr,i,buf,d.dict,&charge)')
patch(A,B,'d.keepFrame(i, ops)','d.keepFrame(i, ops,charge)')
A='func (d *authDeltaBody) keepFrame('
B='// prefetchFrames'
patch(A,B,'keepFrame(i int, ops []xdOp)','keepFrame(i int, ops []xdOp, charge int64)')
patch(A,B,'d.retainFrame(i, ops)','d.retainFrame(i, ops,charge)')
patch(A,B,'retainFrame(i int, ops []xdOp) {\n\tf := d.hdr.frames[i]','retainFrame(i int, ops []xdOp, charge int64) {')
patch(A,B,'n := xdFrameBytes(f, ops)','n := charge')
patch(A,B,'d.held -= xdFrameBytes(d.hdr.frames[old], d.frames[old])','d.held -= d.frames[old].charge')
patch(A,B,'d.frames[i] = ops','d.frames[i] = xdLocalFrame{ops,charge}')
A='func (d *authDeltaBody) prefetchFrames('
B='// dict rebuilds'
patch(A,B,'err error','err error\n charge int64')
patch(A,B,'j.ops, j.err = xdDecodeFrameWith(&d.hdr, j.i, j.buf, nil)','j.ops, j.err = xdDecodeFrameCharged(&d.hdr,j.i,j.buf,nil,&j.charge)')
patch(A,B,'d.keepFrame(j.i, j.ops)','d.keepFrame(j.i,j.ops,j.charge)')
p.write_text(s)
