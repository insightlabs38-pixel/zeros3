from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2237/generate.py',str(p)],check=True)
s=p.read_text()
old='buffered:=mode!=0 && size<=remotePartBytes && (len(g)==1 && size<=2<<20 || mode>=2 && len(g)>1 && len(g)<=16 && size<=4<<20)'
assert s.count(old)==1
s=s.replace(old,'''singleMax:=int64(2<<20)
 if mode==3 {singleMax=4<<20}
 buffered:=mode!=0 && size<=remotePartBytes && (len(g)==1 && size<=singleMax || mode>=2 && len(g)>1 && len(g)<=16 && size<=4<<20)''')
p.write_text(s)
