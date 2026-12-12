from pathlib import Path
import subprocess,sys
p,stream,inline=sys.argv[1:]
subprocess.run([sys.executable,'ma2267/generate.py',p,stream,inline],check=True)
p=Path(p)
s=p.read_text()
mark='func (a *authSketch) addFullWindows(w []byte){'
if mark not in s:
    mark='func (a *authSketch) addFullWindows(w []byte) {'
assert s.count(mark)==1
s=s.replace(mark,'''const authSketchZeroStarts = 256

var authSketchZeroTile [authSketchZeroStarts+xdWindow-1]byte
var authSketchZeroFeature = xdMix(xdWindowHash(authSketchZeroTile[:xdWindow]))

func authSketchZeroRich(w []byte) bool {
 // Small bridges and short reads use the ordinary exact window loop.
 if len(w)<16<<10{return false}
 span:=len(authSketchZeroTile)
 end:=len(w)-span
 hits:=0
 for i:=1;i<=8;i++{
  at:=int(int64(end)*int64(i)/9)
  if bytes.Equal(w[at:at+span],authSketchZeroTile[:]){
   hits++
   if hits==2{return true}
  }
 }
 return false
}

func (a *authSketch) addFullWindows(w []byte){
 if !authSketchZeroRich(w){
  a.addContiguousWindows(w)
  return
 }
 // The sample only chooses the loop. Every elided window must still
 // belong to a tile proved entirely zero, including the lookahead.
 n:=len(w)-(xdWindow-1)
 for start:=0;start<n;start+=authSketchZeroStarts{
  count:=min(authSketchZeroStarts,n-start)
  part:=w[start:start+count+xdWindow-1]
  if count==authSketchZeroStarts && bytes.Equal(part,authSketchZeroTile[:]){
   a.add(authSketchZeroFeature)
  }else{
   a.addContiguousWindows(part)
  }
 }
}

func (a *authSketch) addContiguousWindows(w []byte){''')
p.write_text(s)
