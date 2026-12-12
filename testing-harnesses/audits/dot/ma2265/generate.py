from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2262/generate.py',str(p)],check=True)
s=p.read_text()
old='''func (a *authSketch) addFullWindows(w []byte){
 if !ma2257Enabled.Load()||len(w)<ma2257Tile+xdWindow-1{'''
assert s.count(old)==1
s=s.replace(old,'''var ma2265Tile atomic.Int32

func (a *authSketch) addFullWindows(w []byte){
 tile:=int(ma2265Tile.Load())
 if tile<=0 {tile=ma2257Tile}
 if !ma2257Enabled.Load()||len(w)<tile+xdWindow-1{''')
old='for start:=0;start<n;start+=ma2257Tile{\n  count:=min(ma2257Tile,n-start)'
assert s.count(old)==1
p.write_text(s.replace(old,'for start:=0;start<n;start+=tile{\n  count:=min(tile,n-start)'))
