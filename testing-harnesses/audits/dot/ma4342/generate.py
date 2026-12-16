from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index('func discoverSyncFiles(');j=s.index('// syncDirectory is M6C',a)
f=s[a:j]
f=f.replace('func discoverSyncFiles(', 'func ma4342DiscoverSyncFiles(')
x='\terr = filepath.WalkDir(root,'
assert f.count(x)==1
f=f.replace(x,'''	mode:=ma4342Mode.Load()
	base:=filepath.Clean(root)
	stem:=base
	if !strings.HasSuffix(stem,string(os.PathSeparator)){stem+=string(os.PathSeparator)}
'''+x)
x='''		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
'''
assert f.count(x)==1
f=f.replace(x,'''		if mode&1!=0 && d.IsDir() {
			return nil
		}
		var rel string
		var ok bool
		if mode&2!=0 {
			if base=="."&&!filepath.IsAbs(path)&&path!=".."&&!strings.HasPrefix(path,".."+string(os.PathSeparator)) {
				rel,ok=path,true
			} else {
				rel,ok=strings.CutPrefix(path,stem)
			}
		}
		if !ok {
			var relErr error
			rel,relErr=filepath.Rel(root,path)
			if relErr!=nil{return relErr}
		}
''')
q.write_text(s[:j]+f+s[j:])
