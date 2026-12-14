from pathlib import Path
import subprocess
import sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3299"/"generate.py"),str(a),str(b)],check=True)
s=b.read_text()
old='''if ma3299SkipEmpty.Load(){
        ep.uploads=s.captureMultipartEpochRoots()
    }else{
        ep.uploads=s.snapshotUploadsLocked()
    }'''
assert s.count(old)==1 and s.count("var ma3299SkipEmpty atomic.Bool")==1
s=s.replace(old,"ep.uploads = s.captureMultipartEpochRoots()").replace("var ma3299SkipEmpty atomic.Bool\n","")
assert 'ma3299' not in s
b.write_text(s)
