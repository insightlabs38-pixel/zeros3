from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='ccdb3835d9f42aae611dfa615ffc2780602a20efdb2ee78041417eca52baf339';s=b.decode();a=s.index('func (e *rskEncoder) next()');z=s.index('func rskWire(',a)
x=s[:a]+'''// Every mapping advances strictly or retires at cap, so replacing the
// minimum requires at most one downward sift. Equal-event order is immaterial
// to the coded symbol: addition and XOR commute.
func (e *rskEncoder) next() (c rskCell) {
 for len(e.h)>0 && e.h[0].next==e.i {
  x:=e.h[0];c.add(1,x.x,x.h);x.next=rskJump(e.k,x.x,x.next,x.seq,e.cap);x.seq++
  if x.next<e.cap{e.h[0]=x}else{n:=len(e.h)-1;e.h[0]=e.h[n];e.h=e.h[:n]}
  for at:=0;at<len(e.h);{
   child:=2*at+1;if child>=len(e.h){break};if child+1<len(e.h)&&e.h[child+1].next<e.h[child].next{child++};if e.h[at].next<=e.h[child].next{break};e.h[at],e.h[child]=e.h[child],e.h[at];at=child
  }
 }
 e.i++;return
}
'''+s[z:];Path(sys.argv[2]).write_text(x)
