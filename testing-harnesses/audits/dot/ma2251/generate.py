from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2248/generate.py',str(p)],check=True)
s=p.read_text()
at=s.index('func (p rsParams) sketchFeaturesAt(')
z=s.index('\n// rsPost',at)
q=s[at:z]
needle='''		if m == 0 && err != nil {
			return nil, nil, 0, err
		}'''
assert q.count(needle)==1
q=q.replace(needle,needle+'''
        if ma2251Fused.Load(){
            w:=buf[:tail+m]
            fs=ma2251FusedBlock(&sk,fs,w,tail,off-int64(tail),&lvl,2*p.MaxFeat)
            off+=int64(m)
            tail=min(rsWindow-1,len(w))
            copy(buf,w[len(w)-tail:])
            continue
        }''')
q+='''
var ma2251Fused atomic.Bool

// First newly observed 16-byte windows can end before the first 32-byte
// window. Their short prefix is processed separately; the rest have the
// same ending byte but retain their distinct rolling hashes.
func ma2251FusedBlock(sk *authSketch,out []rsFeat,w []byte,tail int,base int64,lvl *uint8,limit int) []rsFeat{
 start16:=max(0,tail-(xdWindow-1))
 if len(w)<rsWindow{
  sk.addFullWindows(w[start16:])
  return out
 }
 sk.addFullWindows(w[start16:rsWindow-1])
 delta:=rsWindow-xdWindow
 h16:=xdWindowHash(w[delta:rsWindow])
 h32:=dwDcore_rollInit(w[:rsWindow])
 for i:=0;;i++{
  sk.add(xdMix(h16))
  if z:=bits.LeadingZeros64(h32*rsSampleK);z>=int(*lvl){
   out=append(out,rsFeat{dwDcore_mix64(h32),uint32(min((base+int64(i))>>rsPosShift,math.MaxUint32)),uint8(z)})
   if len(out)>limit{
    *lvl++
    out=slices.DeleteFunc(out,func(f rsFeat)bool{return f.lvl<*lvl})
   }
  }
  if i+rsWindow>=len(w){return out}
  in:=w[i+rsWindow]
  h16=(h16-(uint64(w[i+delta])+1)*xdPow)*xdP+uint64(in)+1
  h32=dwDcore_rollNext(h32,w[i],in,rsWindow)
 }
}
'''
s=s[:at]+q+s[z:]
p.write_text(s)
