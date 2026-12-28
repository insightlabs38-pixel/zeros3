from pathlib import Path
import subprocess,sys
base=Path(sys.argv[1]); out=Path(sys.argv[2]); out.mkdir(parents=True,exist_ok=True)
p=out/'zeros3.go';p.write_bytes(base.read_bytes())
subprocess.run(['patch','--fuzz=0','-p1','-i',str(Path('studies/2710/out/candidate.patch').resolve())],cwd=out,check=True)
s=p.read_text();a='if scan == nil && graphPreferEarlyRebuild(g, c) {';assert s.count(a)==1
s=s.replace(a,'if testEarlyGraph2720 && scan == nil && graphPreferEarlyRebuild(g, c) {')
p.write_text(s)
