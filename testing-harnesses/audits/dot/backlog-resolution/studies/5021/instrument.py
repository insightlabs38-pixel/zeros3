import pathlib,sys,hashlib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes()
assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='14902a341cc24b7f53ca8765b4508069afb3ceff'
s=b.decode();a=s.index('func (h *FileTreeFile) finish(want string, a FileTreeAttr) error {');z=s.index('\n}\n',a)+2
f=s[a:z].replace('finish(want string, a FileTreeAttr)','finishScratch5021(want string, a FileTreeAttr, scratch []byte)')
needle='make([]byte, 1<<20)'
assert f.count(needle)==1
f=f.replace(needle,'scratch')
# Caller supplies its exact nonempty already-owned body buffer, which is no
# longer needed after current input digest on a verified mapped hit.
s=s[:z]+'\n\n'+f+s[z:]
needle='if err==nil{err=f.finish(want,h.attr())}'
if s.count(needle)!=1:
 needle='if err == nil {\n\t\t\t\t\t\terr = f.finish(want, h.attr())\n\t\t\t\t\t}'
assert s.count(needle)==1
s=s.replace(needle,'if err==nil{if deriveTarScratch5021 {err=f.finishScratch5021(want,h.attr(),b)}else{err=f.finish(want,h.attr())}}')
s=s.replace('var deriveTarReuse4977 bool','var deriveTarReuse4977 bool\nvar deriveTarScratch5021 bool',1)
pathlib.Path(sys.argv[2]).write_text(s)
