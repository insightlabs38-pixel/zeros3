from pathlib import Path
import subprocess,sys
a,b,variant=Path(sys.argv[1]),Path(sys.argv[2]),sys.argv[3]
root=Path(__file__).resolve().parent.parent
if variant=="stock":
    s=a.read_text()
    i=s.index("func (s *Store) ingestPipelinedTo(")
    j=s.index("{",i)+1
    s=s[:j]+"\n    ma3320PipeStarts.Add(1)\n"+s[j:]
    s+="\nvar ma3320Mode,ma3320PipeStarts,ma3320Selected atomic.Int64\n"
else:
    assert variant=="direct"
    subprocess.run([sys.executable,str(root/"ma3320/generate.py"),str(a),str(b),str(root/"lr900/skip.go")],check=True)
    s=b.read_text()
    q="cut:=cdcCut"
    assert s.count(q)==1
    s=s.replace(q,"special:=false")
    assert s.count("cut=ma3320Cut")==1
    s=s.replace("cut=ma3320Cut","special=true")
    q="if n, scan, hash = cut(d, scan, hash); n == 0 {"
    assert s.count(q)==1
    s=s.replace(q,"""if special { n,scan,hash=ma3320Cut(d,scan,hash) } else { n,scan,hash=cdcCut(d,scan,hash) }
            if n==0 {""")
b.write_text(s)
