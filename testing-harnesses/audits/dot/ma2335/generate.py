from pathlib import Path
import subprocess,sys
d=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2332'/'generate.py'),str(d)],check=True)
p=d/'zeros3.go';s=p.read_text()
old='type remoteReadIndex struct {'
assert s.count(old)==1
s=s.replace(old,'var ma2335Charge atomic.Bool\n\n'+old)
old='ri.starts[nrows]=uint64(at)'
assert s.count(old)==1
s=s.replace(old,old+'''
 if ma2335Charge.Load(){ri.bytes+=int64(len(directory))*8}''')
p.write_text(s)
