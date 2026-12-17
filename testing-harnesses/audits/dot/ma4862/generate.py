from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4862-selective-decode-") as d:
    f=Path(d)/"prior.go"
    prior=Path(__file__).resolve().parent.parent/"ma4856/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="&decodedCatalogPagesMA4850{enabled:m==2}"
assert s.count(q)==1
s=s.replace(q,"&decodedCatalogPagesMA4850{enabled:m!=1, probe:m==3}")
q="    enabled bool"
assert s.count(q)==1
s=s.replace(q,"""    enabled,probe bool
    probes,repeats int""")
q="""	pc.used[slot]=true
	pc.seen[slot]=sum
	if repeat {"""
assert s.count(q)==1
s=s.replace(q,"""	pc.used[slot]=true
	pc.seen[slot]=sum
	if pc.probe {
		pc.probes++
		if repeat { pc.repeats++ }
		if pc.repeats >= 8 {
			pc.probe=false
		} else {
			if pc.probes >= 128 { pc.enabled=false }
			return level,rows,nil
		}
	}
	if repeat {""")
b.write_text(s)
