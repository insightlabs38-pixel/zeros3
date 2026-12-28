import pathlib,hashlib,difflib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-base235/zeros3.go');s=base.read_text()
assert hashlib.sha256(base.read_bytes()).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
a='''if err := protFileSound(path, pf); err != nil && protExists(path) {
			bad = append(bad, path+": "+err.Error())
		} else {
			ok = append(ok, pf)
		}'''
b='''if err := protFileSound(path,pf);err!=nil {
   // A disappearing file is not a damaged file still present (a live sync may
   // have moved it), but it is never a verified source for a repair.
   if protExists(path){bad=append(bad,path+": "+err.Error())}
   continue
  }
  ok=append(ok,pf)'''
# Exact targeted occurrence in ps.sound only.
start=s.index('func (ps *protSet) sound(');end=s.index('// rewrite encodes',start)
x=s[start:end];assert x.count(a)==1;s=s[:start]+x.replace(a,b)+s[end:]
(p/'candidate.go.part').write_text(s)
