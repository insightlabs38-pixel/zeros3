from pathlib import Path
import re,sys
s=Path('studies/5186/reference.go').read_text();a=s.index('func (e *enc) next()');b=s.index('func wire(',a)
x=s[:a]+'''func (e *enc) next() (c cell) {
 for len(e.h)>0 && e.h[0].next==e.i {
  x:=e.h[0];c.add(1,x.x,x.h);x.next=jump(e.k,x.x,x.next,x.seq,e.cap);x.seq++
  if x.next<e.cap{e.h[0]=x}else{n:=len(e.h)-1;e.h[0]=e.h[n];e.h=e.h[:n]}
  for at:=0;at<len(e.h);{
   child:=2*at+1;if child>=len(e.h){break};if child+1<len(e.h)&&e.h[child+1].next<e.h[child].next{child++};if e.h[at].next<=e.h[child].next{break};e.h[at],e.h[child]=e.h[child],e.h[at];at=child
  }
 }
 e.i++;return
}
'''+s[b:]
words=['tuple','cell','h64','check','isqrt','jump','mappings','item','items','enc','newEnc','wire','unwire','header','receipt','must','load','nativeExact','result','reconcile']
def make(t,p):
 t=t[:t.index('func main()')].replace('"fmt"','')
 pattern=r'("(?:\\.|[^"\\])*"|`[^`]*`)|\b('+'|'.join(words)+r')\b'
 return re.sub(pattern,lambda m:m.group(0) if m.group(1) else p+m.group(2),t)
out=Path(sys.argv[1]);out.mkdir(exist_ok=True,parents=True)
(out/'stock.go').write_text(make(s,'stock'));(out/'reuse.go').write_text(make(x,'reuse'))
c=Path('studies/5190/compare.go').read_text();assert c.count('reusenewKeyedHash(k[:])')==1;c=c.replace('reusenewKeyedHash(k[:])','k[:]');(out/'compare.go').write_text(c)
