from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4866-signed-size-clean-") as d:
    f=Path(d)/"trial.go"
    prior=Path(__file__).resolve().parent.parent/"ma4854/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="writeSyncJSONKnownMA4854(w, http.StatusOK, syncNegotiateResponse{Missing: missing}, knownBufferedMA4854.Load())"
assert s.count(q)==1
s=s.replace(q,"writeSyncJSON(w, http.StatusOK, syncNegotiateResponse{Missing: missing})")
q="}, knownBufferedMA4854.Load())"
assert s.count(q)==1
s=s.replace(q,"}, true)")
q="\nvar knownBufferedMA4854 atomic.Bool\n"
assert s.count(q)==1
s=s.replace(q,"").replace("writeSyncJSONKnownMA4854","writeSyncJSONWithLength")
q="len(data)>=8192"
assert s.count(q)==1
s=s.replace(q,"len(data)>=64<<10")
b.write_text(s)
