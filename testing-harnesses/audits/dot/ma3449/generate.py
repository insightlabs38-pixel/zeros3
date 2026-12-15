from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3440/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='var ma3440ScoreReserve atomic.Int32\n\n'
assert s.count(x)==1;s=s.replace(x,'')
i=s.index('    mode:=ma3440ScoreReserve.Load()')
j=s.index('\n    score:=make(map[int]int,hint)',i)
s=s[:i]+'''    // Reserve a bounded lower-bound hint, not the sum of overlapping
    // postings. It affects allocation only, never the number of candidates.
    hint:=len(sameKey)
    for _,f:=range sk{hint=max(hint,len(m.index[f]))}
    hint=min(hint,1024)'''+s[j:]
assert 'ma3440' not in s
b.write_text(s)
