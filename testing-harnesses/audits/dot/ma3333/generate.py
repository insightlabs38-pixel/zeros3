from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3327/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
assert s.count('if ma3327Stream.Load()&&opt.Key==""{')==1
s=s.replace('if ma3327Stream.Load()&&opt.Key==""{','if opt.Key==""{')
assert s.count('var ma3327Stream atomic.Bool\nvar ma3327Cut atomic.Pointer[func()]\n')==1
s=s.replace('var ma3327Stream atomic.Bool\nvar ma3327Cut atomic.Pointer[func()]\n','')
assert s.count('    if h:=ma3327Cut.Load();h!=nil{(*h)()}\n')==1
s=s.replace('    if h:=ma3327Cut.Load();h!=nil{(*h)()}\n','')
s=s.replace("ma3327PruneRows","planPruneHistoryPrefix")
b.write_text(s)
