from pathlib import Path
import subprocess, sys, tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4846-catalog-clean-") as d:
    f=Path(d)/"trial.go"
    prior=Path(__file__).resolve().parent.parent/"ma4840/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="""	var scratch []byte
	var useScratch *[]byte
	if reuseSnapshotScratchMA4840 {
		useScratch = &scratch
	}"""
assert s.count(q)==1
s=s.replace(q,"""	// Shared only within this scan. A list may contain many large
	// or tiny descriptors; reuse the hashing scratch without sharing
	// any verification result across separate requests.
	var scratch []byte""").replace("notePage, checked, useScratch)","notePage, checked, &scratch)")
q="\nvar reuseSnapshotScratchMA4840 bool\n"
assert s.count(q)==1
s=s.replace(q,"").replace("hashBoundedFileScratchMA4840","hashBoundedFileScratch")
b.write_text(s)
