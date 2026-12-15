from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3344/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
q="lazy:=ma3344Mode.Load()==2"
assert s.count(q)==1
s=s.replace(q,"""mode:=ma3344Mode.Load()
    lazy:=mode==2 || mode==4 && d.c.pc==nil && d.c.fp==nil""")
q="        ma3344Reads.Add(1)\n        if _,err:=d.blob.ReadAt"
assert s.count(q)==1
s=s.replace(q,"""        ma3344Reads.Add(1)
        if ma3357FirstPayload!=nil {ma3357FirstPayload()}
        if _,err:=d.blob.ReadAt""")
s+='\nvar ma3357FirstPayload func()\n'
b.write_text(s)
