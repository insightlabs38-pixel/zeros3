from pathlib import Path
import subprocess,sys,tempfile
p,q,plain,url=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4344-') as t:
 a,b=Path(t)/"a.go",Path(t)/"b.go"
 subprocess.run([sys.executable,str(plain),str(p),str(a)],check=True)
 subprocess.run([sys.executable,str(url),str(p),str(b)],check=True)
 s=a.read_text();z=b.read_text()
i=s.index('func xmlAppendListKey(');j=s.index('// =============================================================================',i)
f=s[i:j]
x='!ma4330Enable.Load()||len(key)<64'
assert f.count(x)==1
f=f.replace(x,'ma4344Threshold.Load()==0||len(key)<int(ma4344Threshold.Load())')
x='\tb = sigv4AppendEncoded(b, key)'
assert f.count(x)==1
f=f.replace(x,'''	if min:=int(ma4344Threshold.Load());min!=0&&len(key)>=min{
		b=xmlAppendListURLEncodedRuns(b,key)
	}else{
'''+x+'''
	}''')
k=z.index('// xmlAppendListURLEncodedRuns copies');l=z.index('// =============================================================================',k)
q.write_text(s[:i]+f+z[k:l]+s[j:])
