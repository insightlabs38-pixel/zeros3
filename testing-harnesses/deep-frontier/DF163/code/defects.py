import subprocess,os,shutil,sys
S,R=sys.argv[1:] # scratch directory, repository
src=open(R+'/zeros3.go').read()
M={
 'range end not checked in known':('x.in == nil || x.in.chunk == nil || off < x.at || off+n > x.at+x.n','x.in == nil || x.in.chunk == nil || off < x.at'),
 'partial tree extent taken whole':('ext[i].off != 0 || ext[i].n != n || ext[i].clen != n','false'),
 'result digest unchecked':("req.SHA256 != \"\" && ing.objSHA256 != want",'false \u0026\u0026 ing.objSHA256 != want'),
 'commitment unchecked':('want != "" && !strings.EqualFold(want, hex.EncodeToString(have[:]))','false'),
 'operation without its recipe':('"compose\\x00"+string(recipe[:])','"compose"+string(recipe[:0])'),
 'generation not held at the source':('if token := q.q.Get("hold"); token != ""','if token := q.q.Get("hold"); token == "?"'),
 'nodes made from objects':('missing(chunkSum{be.base.sum, int64(be.base.n)}, true)','_ = be'),
 'corrupt node ignored':('if perr != nil && err == nil {\n\t\t\t\t\terr = fmt','if false {\n\t\t\t\t\terr = fmt'),
 'chunks in another form sent':('if !node && s.authMay() {','if false {'),
 'an open writer ignored':('s.vols.writers[id] != nil || s.vols.trees[id] != nil','false'),
}
def one(i,name):
    a,b=M[name]; assert src.count(a)==1,(name,src.count(a))
    d=f'{S}/m{i}'; shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
    for f in os.listdir(R):
        if f.endswith('_test.go') or f=='go.mod': os.symlink(f'{R}/{f}',f'{d}/{f}')
    os.symlink(R+'/testdata',d+'/testdata')
    open(d+'/zeros3.go','w').write(src.replace(a,b))
    r=subprocess.run(['go','test','-c','-o','t','.'],cwd=d,capture_output=True,text=True)
    if r.returncode: return f'{name}: does not build: {r.stderr[:200]}'
    out=[]
    for env in ('','1'):
        r=subprocess.run(['timeout','60','./t','-test.run','TestDF163','-test.failfast'],cwd=d,capture_output=True,text=True,env={**os.environ,'ZEROS3_G1_RETIRE_ALL':env})
        if r.returncode:
            out=[l for l in r.stdout.splitlines() if l.startswith('--- FAIL') or 'panic:' in l][:1]; break
    shutil.rmtree(d); return f'{name}: '+('caught '+out[0] if out else 'NOT CAUGHT')
from concurrent.futures import ThreadPoolExecutor
with ThreadPoolExecutor(3) as p:
    for r in p.map(lambda x: one(*x), enumerate(M)): print(r,flush=True)
