from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3263/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
for old,new in (
    ("!ma3263Share.Load() || len(pend)>5","len(pend)>5"),
    ("\n        ma3263Joined.Add(1)",""),
    ("\nvar ma3263Share atomic.Bool\nvar ma3263Joined atomic.Int64\n","\n"),
):
    assert s.count(old)==1,old
    s=s.replace(old,new)
for old,new in (("ma3263HedgeKey","remoteHedgeKey"),("ma3263HedgeFlight","remoteHedgeFlight"),("ma3263FireHedge","fireHedge")):
    s=s.replace(old,new)
assert "ma3263" not in s
b.write_text(s)
