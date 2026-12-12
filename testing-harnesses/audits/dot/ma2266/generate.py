from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2265/generate.py',str(p)],check=True)
s=p.read_text()
old='''func (a *authSketch) addFullWindows(w []byte){
 tile:=int(ma2265Tile.Load())'''
assert s.count(old)==1
s=s.replace(old,'''var ma2266Adaptive atomic.Bool
var ma2266ReadsProbed,ma2266ReadsSelected atomic.Int64

// A miss only chooses the exact original implementation for this buffer.
// Each candidate zero tile must still be confirmed byte for byte.
func ma2266Probe(w []byte,tile int)bool{
 if len(w)<16<<10{return false}
 ma2266ReadsProbed.Add(1)
 span:=tile+xdWindow-1
 available:=len(w)-span
 hits:=0
 for i:=1;i<=8;i++{
  at:=int(int64(available)*int64(i)/9)
  if bytes.Equal(w[at:at+span],ma2257Zero[:span]){
   hits++
   if hits==2{ma2266ReadsSelected.Add(1);return true}
  }
 }
 return false
}

func (a *authSketch) addFullWindows(w []byte){
 tile:=int(ma2265Tile.Load())''')
old='''if !ma2257Enabled.Load()||len(w)<tile+xdWindow-1{'''
assert s.count(old)==1
s=s.replace(old,'''if !ma2257Enabled.Load()||len(w)<tile+xdWindow-1||ma2266Adaptive.Load()&&!ma2266Probe(w,tile){''')
p.write_text(s)
