from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3472/generate.py'),str(a),str(b)],check=True)
s=b.read_text(); target='\t\tbelow := len(body)\n'
assert s.count(target)==1
s=s.replace(target,'''		below := len(body)
		ma3479Frames.Add(1)
		if ma3472Below(below,required)<below { ma3479Tighter.Add(1) }
''')
s=s.replace('var ma3472Bound atomic.Bool','var ma3472Bound atomic.Bool\nvar ma3479Frames, ma3479Tighter atomic.Int64')
b.write_text(s)
