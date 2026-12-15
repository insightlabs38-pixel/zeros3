from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3614/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func writeVersionsBounded(');j=s.index('// runVersions implements ',i)
v=s[i:j]
v=v.replace('writeVersionsBounded(out io.Writer,entries []*historyVersionEntry,cur *objectEntry,asJSON bool)','writeVersionsTextBounded(out io.Writer,entries []*historyVersionEntry,cur *objectEntry)',1)
a=v.index('\tif asJSON {')
b0=v.index('\n\tif n==0 {\n\t\tif e:=write("zeros3:',a)
v=v[:a]+v[b0:]
assert 'asJSON' not in v and 'writeVersionsTextBounded' in v
helper=(r/'ma3640/helpers.inc').read_text().replace('ma3640DirectVersionJSON','writeDirectVersionJSON')
s=s[:i]+v+helper+'\n'+s[j:]
p='''		if err := writeVersionsBounded(os.Stdout, entries, cur, *asJSON); err != nil {
			log.Fatalf("zeros3: %v", err)
		}'''
assert s.count(p)==1
s=s.replace(p,'''		var err error
		if *asJSON {err=writeDirectVersionJSON(os.Stdout,entries,cur)} else {err=writeVersionsTextBounded(os.Stdout,entries,cur)}
		if err!=nil { log.Fatalf("zeros3: %v",err) }''',1)
b.write_text(s)
