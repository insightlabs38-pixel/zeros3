from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3432/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='var ma3432SmallRank atomic.Bool\n\n';y='if ma3432SmallRank.Load() && len(score)>=16'
assert s.count(x)==s.count(y)==1
s=s.replace(x,'').replace(y,'''// For a small requested set, keep the same total ranking without
    // allocating and sorting every eligible result.
    if len(score)>=16''')
assert 'ma3432' not in s
b.write_text(s)
