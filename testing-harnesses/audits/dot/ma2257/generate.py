from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2248/generate.py',str(p)],check=True)
s=p.read_text()
needle='func (a *authSketch) addFullWindows(w []byte){'
assert s.count(needle)==1
s=s.replace(needle,'''const ma2257Tile=4096
var ma2257Zero [ma2257Tile+xdWindow-1]byte
var ma2257Enabled atomic.Bool
var ma2257Elided atomic.Int64

func (a *authSketch) addFullWindows(w []byte){
 if !ma2257Enabled.Load()||len(w)<ma2257Tile+xdWindow-1{
  a.ma2257Contiguous(w)
  return
 }
 n:=len(w)-(xdWindow-1)
 for start:=0;start<n;start+=ma2257Tile{
  count:=min(ma2257Tile,n-start)
  part:=w[start:start+count+xdWindow-1]
  if count>=256 && bytes.Equal(part,ma2257Zero[:len(part)]){
   a.add(xdMix(xdWindowHash(part[:xdWindow])))
   ma2257Elided.Add(int64(count-1))
  }else{
   a.ma2257Contiguous(part)
  }
 }
}

func (a *authSketch) ma2257Contiguous(w []byte){''')
p.write_text(s)
