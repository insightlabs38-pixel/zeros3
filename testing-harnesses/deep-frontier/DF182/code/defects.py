# About 4 GB of memory for each of two builds. Planted defects: each edits one place of a copy of the engine and expects a TestDF182* to fail. defects.py REPO WORK [index...]
import subprocess,sys,os,shutil
from concurrent.futures import ThreadPoolExecutor
R,W=sys.argv[1]+'/',sys.argv[2]+'/'; src=open(R+'zeros3.go').read()
M=[
("a changed key is not logged",'	if len(s.snapScopes.by) > 0 {\n','	if len(s.snapScopes.by) > 0 && e != nil {\n'),
("a key is logged for its innermost scope only",'		sc := t.by[ck[:i+1]]\n		if sc == nil || sc.over {\n','		sc := t.by[ck[:i+1]]\n		if sc == nil || sc.over || strings.IndexByte(ck[i+1:], 47) >= 0 {\n'),
("a log that lost keys is used",'sc.over, sc.keys = true, nil','sc.keys = map[string]struct{}{}'),
("the log starts after the view, not with it",'	if !sc.over {\n		base, keys = sc.base, sc.keys\n	}','	if !sc.over {\n		base, keys = sc.base, sc.keys\n		for k := range keys {\n			delete(keys, k)\n			break\n		}\n	}'),
("a deleted base is not noticed",'	if c, err := s.snapCatalogAt(base.id); err != nil || c == nil || c.commit != base.commit {\n		s.snapBaseMu','	if false {\n		s.snapBaseMu'),
("a deletion does not wait for a snapshot made of it",'	s.snapBaseMu.Lock()\n	defer s.snapBaseMu.Unlock()\n',''),
("counts of the root not checked by a scan",'if err == nil && (got.objects != cat.objects || got.bytes != cat.bytes) {','if false {'),
("counts of the root not checked by a reader",'	if objects != c.objects || size != c.bytes {','	if false {'),
("a leaf counts for every snapshot in a rebuilt graph",'			if n := seen[ref.sum]; n != nil && !each {','			if n := seen[ref.sum]; n != nil && !each && ref.level > 0 {'),
("manifests of a leaf not taken back",'man(m, sign)\n','if sign > 0 {\n						man(m, sign)\n					}\n'),
("a root may come back under a counted ID",'	s.vols.removed[volKey(id, snapCatGen)] = true\n',''),
("the marker is not required",'	if !slices.Contains(s.formatSnapshot().Features, snapCatFeature) {\n		return nil, fmt','	if false {\n		return nil, fmt'),
("a file name is not compared with the root",'id != "" && c.id != id','false'),
("an import does not compare rows with manifests",'m.TotalLength != r.size || m.ETag != r.etag || m.ContentType != r.ctype {\n			return o, fmt.Errorf("%w: manifest %s','false && r.size == m.TotalLength {\n			return o, fmt.Errorf("%w: manifest %s'),
("an import does not ask for manifests",'		if m == nil && len(o.Refs) < 48*snapWantRefs {','		if m == nil && false {'),
("an import does not check the tree's counts",'	if err := s.snapRows(c, func(string, *snapRow) error { return nil }); err != nil {','	if err := error(nil); err != nil {'),
("a given descriptor may be written otherwise",'err != nil || !bytes.Equal(again, frame) {\n			return frame, nil, nil','err != nil && len(again) > 0 {\n			return frame, nil, nil'),
("tracked graphs count leaves",'o.graph.g.leaves = !each','o.graph.g.leaves = true'),
("nodes not live",'	s.captureSnapCatalogs(c, known, removed)\n',''),
]
def one(i):
    n,a,b=M[i]
    if src.count(a)!=1: return f"{n}: pattern {src.count(a)}x"
    d=f'{W}{i}'; shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
    for f in os.listdir(R):
        if f.endswith('.go') and f!='zeros3.go' or f in('go.mod','testdata','scripts'): os.symlink(R+f,f'{d}/{f}')
    open(d+'/zeros3.go','w').write(src.replace(a,b))
    c=subprocess.run(['go','test','-c','-vet=off','-o','m.test','.'],cwd=d,capture_output=True,text=True)
    if c.returncode: return f"{n}: build {c.stderr[:300]}"
    p=subprocess.run(['./m.test','-test.run','^TestDF182','-test.timeout','100s'],cwd=d,capture_output=True,text=True)
    f=[l.split()[2] for l in p.stdout.splitlines() if l.startswith('--- FAIL')]
    shutil.rmtree(d)
    return f"{n}: {'caught by '+', '.join(f) if f else 'MISSED' if p.returncode==0 else 'caught by a crash '+p.stderr[:160]!r}"
with ThreadPoolExecutor(2) as x:
    for r in x.map(one,list(map(int,sys.argv[3:])) or range(len(M))): print(r,flush=True)
