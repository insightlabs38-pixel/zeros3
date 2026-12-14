from pathlib import Path
import subprocess
import sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3300"/"generate.py"),str(a),str(b)],check=True)
s=b.read_text()
old='''if rs:=activeRemoteStore(s.root);rs!=nil{
            rs.fills.settle()
        }'''
assert s.count(old)==1
s=s.replace(old,'''if remoteBodyCount.Load() > 0 {
            if rs:=activeRemoteStore(s.root);rs!=nil{
                rs.fills.settle()
            }
        }''')
b.write_text(s)
