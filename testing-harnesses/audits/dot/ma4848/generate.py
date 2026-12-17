from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4848-clean-show-") as d:
    f=Path(d)/"trial.go"
    prior=Path(__file__).resolve().parent.parent/"ma4836/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="""	var checkedRows []byte
	var optionalRows *[]byte
	if serveCanonicalRowsMA4836 {
		optionalRows = &checkedRows
	}
	d, _, _, err := srv.store.readSnapshotFrameStatMA4836(id, optionalRows)"""
assert s.count(q)==1
s=s.replace(q,"""	var checkedRows []byte
	d, _, _, err := srv.store.readSnapshotFrameStatMA4836(id, &checkedRows)""")
q="\nvar serveCanonicalRowsMA4836 bool\n"
assert s.count(q)==1
s=s.replace(q,"").replace("readSnapshotFrameStatMA4836","readSnapshotFrameStatWithRows").replace("canonicalShowRowsMA4836","canonicalSnapshotShowRows")
b.write_text(s)
