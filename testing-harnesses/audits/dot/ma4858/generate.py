from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4858-qualified-root-hint-") as d:
    f=Path(d)/"trial.go"
    prior=Path(__file__).resolve().parent.parent/"ma4852/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="mode := pagedGrowthMA4852.Load()\n\t"
assert s.count(q)==1
s=s.replace(q,"")
q="mode==2 && i.rows>=4096 && i.rows<=32768"
assert s.count(q)==1
s=s.replace(q,"i.rows>=4096 && i.rows<=32768")
q=" && (mode==1 || (mode==2 && rootMatches))"
assert s.count(q)==1
s=s.replace(q," && rootMatches")
q="\nvar pagedGrowthMA4852 atomic.Int32\n"
assert s.count(q)==1
s=s.replace(q,"").replace("walkMetadataTreeWithRootMA4852","walkMetadataTreeWithRoot")
q="\tvar rootMatches bool"
assert s.count(q)==1
s=s.replace(q,"""	// The root count only controls slice capacity; actual visited rows
	// and their portable identity are still checked below.
	var rootMatches bool""")
b.write_text(s)
