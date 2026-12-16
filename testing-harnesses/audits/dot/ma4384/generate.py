from pathlib import Path
import subprocess,sys,tempfile
src,dst,cold,view=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4384-') as t:
 a=Path(t)/'a.go';subprocess.run([sys.executable,str(cold),str(src),str(a),str(view)],check=True);s=a.read_text()
i=s.index('func (s *Store) repOpenEnvReader(');j=s.index('\n// openObjectReader',i);f=s[i:j]
x='''		if wc := s.win.Load(); winCached(wc, call, rng.end-rng.start+1) {
			produce = winRangeReader(wc, call, rng.start, rng.end-rng.start+1) // B9: decoded-window cache
		}'''
assert f.count(x)==1
f=f.replace(x,x[:-1]+''' } else if call.Rep.Kind==repKindSQLite && len(call.Rep.Members)>=128 && rng.end-rng.start+1<=4096 {
			// This call is owned by one root response and is not a
			// cache-window, nested seek or repeated plaintext reader.
			produce=func(w io.Writer)error{
				ma4384OneShot.Add(1)
				return sqliteColdRosterRange(call,rng.start,rng.end-rng.start+1,w)
			}
		}''')
dst.write_text(s[:i]+f+s[j:])
