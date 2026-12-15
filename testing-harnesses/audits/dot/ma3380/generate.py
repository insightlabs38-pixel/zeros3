from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'ma3376/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
o=a.read_text()
start='func (g *nsGen) decodeHistory('
end='\n// skipRef'
i,j=s.index(start),s.index(end,s.index(start))
oi,oj=o.index(start),o.index(end,o.index(start))
selected=s[:i]+o[oi:oj]+s[j:]
assert selected[selected.index(start):selected.index(end,selected.index(start))]==o[oi:oj], 'untouched ordinary history decoder'
b.write_text(selected)
