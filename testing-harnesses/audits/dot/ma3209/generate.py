from pathlib import Path
import re,subprocess,sys
a,b=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3205/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
start=s.index("    if ma3205Sized.Load(){")
end=s.index("\n\tfor _, c := range chunks {",start)
s=s[:start]+'''    if _,merr:=a.markSized(sha,take,map[[32]byte]bool{},1,&man.TotalLength);merr!=nil{return true,merr}'''+s[end:]
s=s.replace('s.authReachContext(&res,!ma3204Point.Load())','s.authReachContext(&res,false)')
s=re.sub(r'(?m)^var ma320[45]\w*[^\n]*\n','',s)
s=re.sub(r'(?m)^\s*ma320[45]\w*\.Add\([^\n]*\)\n','\n',s)
s=s.replace('func (s *Store) authReachContext(res *reachabilityResult, inventory bool)', '''// Whole-store scans need inventory and diagnostics; a point proof
// follows only the requested root and validates that exact closure.
func (s *Store) authReachContext(res *reachabilityResult, inventory bool)''')
assert 'ma3204' not in s and 'ma3205' not in s
b.write_text(s)
