from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3197/build-test.py'),str(a),str(b),str(c)],check=True)
s=c.read_text()
a=''' for round:=0;round<4;round++{
  ord:=[]int{0,1};if round%2!=0{ord=[]int{1,0}}
  for _,arm:=range ord{'''
b=''' for round,ord:=range [][]int{{0,1,2},{2,0,1},{1,2,0},{0,2,1},{1,0,2},{2,1,0}} {
  for _,arm:=range ord{'''
assert s.count(a)==1
s=s.replace(a,b).replace('TestMA3197PackedTinyWarmGraphs','TestMA3198PackedTinyWarmGraphs').replace('MA3197_RESULT','MA3198_RESULT').replace('MA3197 exact shadow graphs=24','MA3198 exact shadow graphs=54')
c.write_text(s)
