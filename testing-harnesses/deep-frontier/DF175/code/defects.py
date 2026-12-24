import subprocess,os,shutil,sys
S,R=sys.argv[1:3] # and, if given, words of the names to run; scratch directory, repository: plants one defect at a time and runs the DF175 tests in both storage modes
src=open(R+'/zeros3.go').read()
M={
 'output not compared with its ID at the commit':('	if [32]byte(sum.Sum(nil)) != o.id {\n		return nil, bad','	if false {\n		return nil, bad'),
 'inline output not compared':('		if sha256.Sum256(o.data) != o.id {\n			return nil, bad','		if false {\n			return nil, bad'),
 'action offered without its output':('return out, at, ok && have && a == id && o.size == size','return out, at, ok && (true || have && a == id && o.size == size)'),
 'earlier result replaces a later one':('(out == o.id || at >= a.time)','(out == o.id || at < 0)'),
 'trim ignores outputs still in use':('if !keepOut[id] && b.outputs[id].used < cutoff','if b.outputs[id].used < cutoff'),
 'trim ignores actions of this build':('		if keepAct[id] {\n			continue','		if false {\n			continue'),
 'time of use not kept':('now.Unix()-f.used < int64(buildTouchEvery/time.Second)','true'),
 'generation not held':('			if err = s.holdRoot(root, token); err != nil {\n				break\n			}\n		}\n		var set','			_ = token\n		}\n		var set'),
 'lost output not asked for':('o.how == buildNamed && (!ok || f.size != o.size)','o.how == buildNamed && ok && f.size < 0'),
 'a second writer refused at once':('!errors.Is(err, errVolumeBusy) || time.Now().After(end)','!end.IsZero()'),
 'client believes the chunk list':('l.err == nil && !(len(ps) == 1','false && !(len(ps) == 1'),
 'client believes inline bytes':('if l.err = errBuildSet; sha256.Sum256(o.data) == o.id','if l.err = errBuildSet; true'),
 'pinned build sees other results':('	if c.cfg.Gen != 0 {\n		return a, "", false','	if false {\n		return a, "", false'),
 'interrupted build publishes':('stats, _ = c.close(false)\n			if rerr == io.EOF','stats, _ = c.close(true)\n			if rerr == io.EOF'),
 'arriving records decoded and stored raw':('ok && record.codec == packCodecDeflate','ok && false'),
 'another order is a new generation':('ok && slices.Equal(buildPrefixes(have), buildPrefixes(order))','ok && bytes.Equal(have, order)'),
}
def one(i,name):
    a,b=M[name]; assert src.count(a)==1,(name,src.count(a))
    d=f'{S}/m{i}'; shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
    for f in os.listdir(R):
        if f.endswith('_test.go') or f=='go.mod': os.symlink(f'{R}/{f}',f'{d}/{f}')
    os.symlink(R+'/testdata',d+'/testdata')
    open(d+'/zeros3.go','w').write(src.replace(a,b))
    r=subprocess.run(['go','test','-c','-vet=off','-o','t','.'],cwd=d,capture_output=True,text=True)
    if r.returncode: return f'{name}: does not build: {r.stderr[:200]}'
    out=[]
    for env in ('','1'):
        r=subprocess.run(['timeout','60','./t','-test.run','TestDF175','-test.failfast'],cwd=d,capture_output=True,text=True,env={**os.environ,'ZEROS3_G1_RETIRE_ALL':env})
        if r.returncode:
            out=[l for l in r.stdout.splitlines() if l.startswith('--- FAIL') or 'panic:' in l][:1] or ['timeout']; break
    shutil.rmtree(d,ignore_errors=True); return f'{name}: '+('caught '+out[0] if out else 'NOT CAUGHT')
from concurrent.futures import ThreadPoolExecutor
with ThreadPoolExecutor(2) as p:
    for r in p.map(lambda x: one(*x), enumerate(k for k in M if len(sys.argv)<4 or any(w in k for w in sys.argv[3:]))): print(r,flush=True)
