import subprocess,sys,os,shutil
from concurrent.futures import ThreadPoolExecutor
R='/home/user/z178/'; src=open(R+'zeros3.go').read()
M=[
("digest of a joined chunk not checked",'	return j.n == c.n && sha256.Sum256(j.b) == c.sum','	return j.n == c.n'),
("digest of a whole chunk not checked",'return int64(n) == c.n && sha256.Sum256(j.b) == c.sum','return int64(n) == c.n'),
("names that shared an inode stay one file",'uint64(st.Nlink) == names[st.Ino] && !taken[st.Ino]','true'),
("a file's bytes count without comparison",'					ok = bytes.Equal(b, data[at:at+int64(len(b))])','					ok = true'),
("holes of a host file not looked at",'k < len(b) || !volIsZero(b) {','k < len(b) {'),
("ranges believed although others could prove them",'			if !t.covered(c, j) {','			if !t.covered(c, j) || true {'),
("directories listed in their own order",'				name += "/"\n			}\n			if typ != ftLink','				name += "/"\n				name = name[:len(name)-1]\n			}\n			if typ != ftLink'),
("an ETag for all generations",'"%x/%d", r.commit, ino)','"%x/%d", r.Tree, ino)'),
("extra files go without -delete",'	if err == nil && n > 0 {\n		err = fmt.Errorf("%w: %d, as','	if err == nil && n > 1<<30 {\n		err = fmt.Errorf("%w: %d, as'),
("peer map not checked, chunk digests ignored in extents",'	return r, r.Check()\n','	return r, nil\n'),
("hold not taken for the restored generation",'if t.r, err = cfg.Source.load(cfg.Tree, cfg.Gen, true)','if t.r, err = cfg.Source.load(cfg.Tree, cfg.Gen, false)'),
("group not checked before it is published",'		if err := cfg.Check(t.stage); err != nil {','		if err := cfg.Check(t.stage); err != nil && false {'),
]
def one(i):
    n,a,b=M[i]
    if src.count(a)!=1: return f"{n}: pattern {src.count(a)}x"
    d=f'/home/user/lab/mut/{i}'; shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
    for f in os.listdir(R):
        if f.endswith('.go') and f!='zeros3.go' or f in('go.mod','testdata','scripts'): os.symlink(R+f,f'{d}/{f}')
    open(d+'/zeros3.go','w').write(src.replace(a,b))
    c=subprocess.run(['go','test','-c','-vet=off','-o','m.test','.'],cwd=d,capture_output=True,text=True)
    if c.returncode: return f"{n}: build {c.stderr[:300]}"
    p=subprocess.run(['./m.test','-test.run','^TestDF178','-test.timeout','100s'],cwd=d,capture_output=True,text=True)
    os.remove(d+'/m.test'); f=[l.split()[2] for l in p.stdout.splitlines() if l.startswith('--- FAIL')]
    return f"{n}: {'caught by '+', '.join(f) if f else 'MISSED' if p.returncode==0 else 'crash '+p.stderr[:200]}"
ids=list(map(int,sys.argv[1:])) or range(len(M))
with ThreadPoolExecutor(2) as x:
    for r in x.map(one,ids): print(r,flush=True)
