import subprocess,os,shutil,sys
S,R=sys.argv[1:3] # scratch directory, repository
src=open(R+'/zeros3.go').read()
M={
 'found object believed by its size':('if err := readBack(); err == nil {\n\t\t\to.reused','if err := prove(); err == nil {\n\t\t\to.reused'),
 'bundle returned to unread':('if hex.EncodeToString(back.h.Sum(nil)) != want {','if held == nil && hex.EncodeToString(back.h.Sum(nil)) != want {'),
 'local packs not proven':('if !p.ok() {\n\t\t\t\treturn fmt.Errorf("remote: pack','if !p.ok() \u0026\u0026 i < 0 {\n\t\t\t\treturn fmt.Errorf("remote: pack'),
 'fence not read before stubs':('if err := fence(); err != nil {\n\t\treturn err\n\t}\n\tif o.online','if o.online'),
 'listed part taken without its MD5':('strings.Trim(p.ETag, `"`) == hex.EncodeToString(sum[:])','len(sum) > 0'),
 'unlisted upload never restarted':('if err == nil || sent > 0 || ctx.Err() != nil {','if err != nil || sent >= 0 {'),
 'read goes on from the wrong byte':('hdr["Range"] = fmt.Sprintf("bytes=%d-%d", got, size-1)','hdr["Range"] = fmt.Sprintf("bytes=%d-%d", got-1, size-1)'),
 'read restarts at zero':('hdr["Range"] = fmt.Sprintf("bytes=%d-%d", got, size-1)','_ = 0'),
 'recall not proven':('if !proof.ok() {\n\t\treturn at0','if false {\n\t\treturn at0'),
 'torn stage never dropped':('if reused && errors.Is(err, errRecallProof) {','if reused && err == nil {'),
 'bundle with a missing pack kept':('if m.Offset != at {','if false {'),
 'returning packs not held':('if opt.online && s.holdReturning(','if false && s.holdReturning('),
 'staging of a crash left':('tierTmpDir(s.root, tierCold), "stub-*.tmp"','tierTmpDir(s.root, tierCold), "none-*.tmp"'),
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
        r=subprocess.run(['timeout','60','./t','-test.run','TestDF167','-test.failfast'],cwd=d,capture_output=True,text=True,env={**os.environ,'ZEROS3_G1_RETIRE_ALL':env})
        if r.returncode:
            out=[l for l in r.stdout.splitlines() if l.startswith('--- FAIL') or 'panic:' in l][:1]; break
    shutil.rmtree(d); return f'{name}: '+('caught '+out[0] if out else 'NOT CAUGHT')
from concurrent.futures import ThreadPoolExecutor
if len(sys.argv)>3: M={k:v for k,v in M.items() if any(x in k for x in sys.argv[3:])}
with ThreadPoolExecutor(3) as p:
    for r in p.map(lambda x: one(*x), enumerate(M)): print(r,flush=True)
