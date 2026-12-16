from pathlib import Path
import subprocess,sys,tempfile
p,q,trial=map(Path,sys.argv[1:])
s=p.read_text()
with tempfile.TemporaryDirectory(prefix='ma4356-') as d:
    f=Path(d)/'a.go'
    subprocess.run([sys.executable,str(trial),str(p),str(f)],check=True)
    v=f.read_text()
i=v.index('func ma4342DiscoverSyncFiles(');j=v.index('// syncDirectory is M6C',i)
n=v[i:j].replace('func ma4342DiscoverSyncFiles(','func discoverSyncFiles(').replace('\tmode:=ma4342Mode.Load()\n','')
n=n.replace('''		if mode&1!=0 && d.IsDir() {
			return nil
		}
''','')
x='''		if mode&2!=0 {
			if base=="."&&!filepath.IsAbs(path)&&path!=".."&&!strings.HasPrefix(path,".."+string(os.PathSeparator)) {
				rel,ok=path,true
			} else {
				rel,ok=strings.CutPrefix(path,stem)
			}
		}
'''
assert n.count(x)==1 and n.count('mode&1')==0
n=n.replace(x,'''		// WalkDir joins and cleans descendants. Use the exact
		// lexical prefix when it matches, otherwise leave the
		// platform path rules and errors to filepath.Rel.
		if base=="."&&!filepath.IsAbs(path)&&path!=".."&&!strings.HasPrefix(path,".."+string(os.PathSeparator)) {
			rel,ok=path,true
		}else{
			rel,ok=strings.CutPrefix(path,stem)
		}
''')
a=s.index('func discoverSyncFiles(');b=s.index('// syncDirectory is M6C',a)
q.write_text(s[:a]+n+s[b:])
