import subprocess,os,shutil,sys
S,R=sys.argv[1:3] # and, if given, words of the names to run; scratch directory, repository: plants one defect at a time and runs the DF197 tests in both storage modes, one build at a time (each needs 5 GB)
src=open(R+'/zeros3.go').read()
M={
 'an operation that fails is passed over':('if err := t.Apply(op); err != nil {\n			return fmt.Errorf("operation %d: %w", n, err)','if err := t.Apply(op); err != nil && n < 0 {\n			return fmt.Errorf("operation %d: %w", n, err)'),
 'a chunk that is not there is mapped':('if !t.st.s.knownPresent(sum, int(p.Length)) {','if false {'),
 'the server reads files of its host':('case err == nil && op.File != "":','case err == nil && op.File == "\\x00":'),
 'expect not looked at':('if opt.Expect != 0 && (head.Gen != opt.Expect ||','if opt.Expect > 1<<60 && (head.Gen != opt.Expect ||'),
 'commitment not looked at':('opt.Commitment != ([32]byte{}) && head.commit != opt.Commitment','false'),
 'create over a tree that exists':('_, err = s.FileTreeRootAt(id, 0); !errors.Is(err, errNoSuchFileTree) {','_, err = s.FileTreeRootAt(id, 0); false {'),
 'staged bytes over a mapped chunk stay':('return !slices.ContainsFunc(f.segs, func(g ftSeg) bool { return g.off < e.end && g.end() > e.start() })','return true'),
 'mapped chunks unknown to a collection':('t.capSums = append(t.capSums, sums...)','_ = sums'),
 'a new hole over old bytes not sent':('return len(w.old) > 0 && (i == len(w.old) || w.old[i].start() >= off+p.Length)','return true'),
 'the kept map is believed':('len(b) == int(ref.n) && sha256.Sum256(b) == ref.sum','len(b) == int(ref.n)'),
 'a lost answer is final':('return !errors.As(err, &no) || errors.Is(err, errVolumeConflict) && cfg.Expect == 0, err','return errors.As(err, &no) && errors.Is(err, errVolumeConflict) && cfg.Expect == 0, err'),
 'a conflict is final':('|| errors.Is(err, errVolumeConflict) && cfg.Expect == 0, err','|| false, err'),
 'a mount is waited for':('|| s.treeMounted(tree) ||','||'),
 'attributes outlive their file':('	if t.meta {\n		xs, err := t.st.view.xattrs(ino)','	if false {\n		xs, err := t.st.view.xattrs(ino)'),
 'a clone loses attributes':('t.st.view.delta.set(ftXattrKey(to, x.Name), append([]byte{1}, x.Value...))','_ = x'),
 'the feature is not recorded':('	if r.meta {\n		if err := s.ensureFeature','	if false {\n		if err := s.ensureFeature'),
 'attributes under an older root pass':('if it.key[8] == ftKindXattr {\n			if !r.root.meta {','if it.key[8] == ftKindXattr {\n			if false {'),
 'privileged attributes are lost silently':('		if !may(x.Name) {\n			l.left.Add(1)','		if !may(x.Name) {\n			l.left.Add(0)'),
 'a reused file keeps foreign attributes':('t.l.reuse = true','t.l.reuse = false'),
 'raw names go as text':('		if !utf8.ValidString(*x.s) {\n			*x.raw','		if false {\n			*x.raw'),
 'a mount shows ACLs':('return !strings.HasPrefix(name, "system.")','return name != ""'),
 'a device keeps its old number':('if old != nil && old.Device != dev {','if false {'),
 'archives forget attributes':('		for _, x := range xs {\n			l.Xattrs = append','		for _, x := range xs[:0] {\n			l.Xattrs = append'),
 'sparse members before 1970':('sec < 0 && nsec > 0 {','false {'),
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
        r=subprocess.run(['timeout','60','./t','-test.run','TestDF197','-test.failfast'],cwd=d,capture_output=True,text=True,errors='replace',env={**os.environ,'ZEROS3_G1_RETIRE_ALL':env})
        if r.returncode:
            out=[l for l in r.stdout.splitlines() if l.startswith('--- FAIL') or 'panic:' in l][:1] or ['timeout']; break
    shutil.rmtree(d,ignore_errors=True); return f'{name}: '+('caught '+out[0] if out else 'NOT CAUGHT')
from concurrent.futures import ThreadPoolExecutor
with ThreadPoolExecutor(1) as p:
    for r in p.map(lambda x: one(*x), enumerate(k for k in M if len(sys.argv)<4 or any(w in k for w in sys.argv[3:]))): print(r,flush=True)
