from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''type hcBrotliz3_bitReader struct {
	b    []byte'''
assert s.count(o)==1
s=s.replace(o,'''type hcBrotliz3_bitReader struct {
 fast bool
	b    []byte''',1)
o='''func (r *hcBrotliz3_bitReader) fill() {
	for r.nacc <= 56 && r.pos < len(r.b) {'''
n='''func (r *hcBrotliz3_bitReader) fill() {
 if r.fast && r.nacc<=56 && len(r.b)-r.pos>=8 {
  n:=(64-r.nacc)&^7
  v:=binary.LittleEndian.Uint64(r.b[r.pos:])
  r.acc|=(v & (^uint64(0)>>(64-n)))<<r.nacc
  r.nacc+=n;r.pos+=int(n>>3)
  return
 }
	for r.nacc <= 56 && r.pos < len(r.b) {'''
assert s.count(o)==1
s=s.replace(o,n,1)
a=s.index('func hcBrotliz3Decode(');b=s.index('\nvar (\n\thcBrotliz3ErrUnsupported',a)
r=s[a:b]
o='''func hcBrotliz3Decode(src []byte, maxOut int) ([]byte, error) {
	out, _, err := hcBrotliz3DecodeTrace(src, maxOut)'''
n='''func hcBrotliz3Decode(src []byte, maxOut int) ([]byte, error) {
 if ma1070Mode.Load()&4!=0 {return hcBrotliz3_decode(src,maxOut,nil)}
	out, _, err := hcBrotliz3DecodeTrace(src, maxOut)'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''	r := &hcBrotliz3_bitReader{b: src}'''
assert r.count(o)==1
r=r.replace(o,'''    mode:=ma1070Mode.Load()
	r := &hcBrotliz3_bitReader{b: src,fast:mode&1!=0}''',1)
for o in ['tr.LgWin = int(wbits)','tr.EmptyLast = true','tr.Markers = append(tr.Markers, len(out))','tr.Blocks = append(tr.Blocks, hcBrotliz3TraceBlock{bstart, len(out), true, false})','tr.Blocks = append(tr.Blocks, hcBrotliz3TraceBlock{bstart, len(out), false, last})']:
 assert r.count(o)==1
 r=r.replace(o,'if tr!=nil {'+o+'}',1)
o='''				for i := 0; i < cp; i++ {
					out = append(out, out[len(out)-dist])
				}'''
n='''                if mode&2!=0 && dist>0 && cp>=8 {
                 start:=len(out)
                 take:=min(cp,dist)
                 out=append(out,out[start-dist:start-dist+take]...)
                 for have:=take;have<cp;{
                  k:=min(have,cp-have)
                  out=append(out,out[start:start+k]...);have+=k
                 }
                } else {
                  for i:=0;i<cp;i++{out=append(out,out[len(out)-dist])}
                }'''
assert r.count(o)==1
r=r.replace(o,n,1)
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
