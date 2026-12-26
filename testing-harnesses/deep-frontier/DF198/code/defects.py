import subprocess,os,shutil,sys
S,R=sys.argv[1:3] # and, if given, words of the names to run; scratch directory, repository: plants one defect at a time and runs the DF198 tests in both storage modes
src=open(R+'/zeros3.go').read()
M={
 'server: file not compared with its SHA-256':('	if [32]byte(sum.Sum(nil)) != f.sum {\n		return nil, bad','	if false {\n		return nil, bad'),
 'server: inline file not compared':('		if sha256.Sum256(f.data) != f.sum {\n			return nil, bad','		if false {\n			return nil, bad'),
 'server: name may claim another digest':('!ok || claims && sum != f.sum ||','!ok || claims && sum != f.sum && false ||'),
 'server: commit from any generation':('if head.Gen != set.gen || head.commit != set.commit {','if false {'),
 'server: hold ignored':('			if err = s.holdRoot(root, token); err != nil {\n				break\n			}\n		}\n		var m *ociSet','			_, _ = token, root\n		}\n		var m *ociSet'),
 'client: rebuilt blob not compared':('	if [32]byte(p.h.Sum(nil)) != sum {','	if false {'),
 'client: last bytes not held back':('	const hold = 32 << 10','	const hold = 0'),
 'client: recipe used without a rebuild':('err != nil || [32]byte(got.Sum(nil)) != sum {\n		return out, nil','err != nil || false {\n		return out, nil'),
 'client: cached chunk believed':('int64(len(data)) != x.n || sha256.Sum256(data) != x.sum','int64(len(data)) != x.n'),
 'client: trailer of a member invented':('m.header, m.trailer, m.skel = get(), r.take(8), get()','m.header, m.trailer, m.skel = get(), append([]byte{0}, r.take(8)[1:]...), get()'),
 'superseded blob goes without a recipe':('if had.files[i].how != ociAbsent && had.files[i+1].how != ociAbsent {','if had.files[i].how != ociAbsent {'),
 'conversion drops the newest blob':('if err == nil && !newest[digest] {','if err == nil || !newest[digest] {'),
 'conversion keeps a superseded blob':('if err == nil && !newest[digest] {','if err == nil && !newest[digest] && false {'),
 'layer shared by two blobs is dropped':('			if !stay[l] {','			if true {'),
 'removal of one tag takes the other':('(ref == digest || x.tag() == ref)\n		})\n		if ix.count','true\n		})\n		if ix.count'),
 'derived manifest while layers wait':('d.unsettled() && had.files[2*i].how == ociAbsent && had.files[2*i+1].how == ociAbsent','d.unsettled() && had.files[2*i].how == ociAbsent && false'),
 'derived index of a waiting image':('if err != nil || !settled {','if err != nil || !settled && false {'),
 'DiffID answered where blobs are pushed':('	if diff && set.files[1].how != ociAbsent {','	if set.files[1].how != ociAbsent {'),
 'manifest without its blobs':('			case !b.foreign():\n				return','			case false:\n				return'),
 'no mark on a blob without recipe':('			set.files = append(set.files, ociFile{path: kept, how: ociInline, sum: sha256.Sum256(nil)})\n',''),
 'missing chunks not sent again':('if err := c.send(ctx, src, again, false); err != nil {','if err := error(nil); err != nil {'),
 'pieces of a layer out of order':('slices.SortFunc(order, func(a, b int) int { return cmp.Compare(c.at[a], c.at[b]) })',''),
 'upload goes on at any place':('err != nil || a != u.n {','err != nil || a != u.n && false {'),
 'upload under a wrong digest':('if !ok || [32]byte(u.h.Sum(nil)) != sum {\n		end','if !ok {\n		end'),
 'whiteout ignored':('				delete(out, gone)\n				below(gone)\n',''),
 'deleted generation is an error':('	for try := 0; try < 50; try++ {\n		if err = f();','	for try := 0; try < 1; try++ {\n		if err = f();'),
 'commit from a deleted generation is an error':('if err := edit(ix, set); errors.Is(err, errOCIGone) {','if err := edit(ix, set); false {'),
 'links followed without end':('if hops++; hops > 40 {','if hops++; hops > 40 && len(todo) > 1<<20 {'),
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
        r=subprocess.run(['timeout','60','./t','-test.run','TestDF198','-test.failfast'],cwd=d,capture_output=True,text=True,errors='replace',env={**os.environ,'ZEROS3_G1_RETIRE_ALL':env})
        if r.returncode:
            out=[l for l in r.stdout.splitlines() if l.startswith('--- FAIL') or 'panic:' in l][:1] or ['timeout']; break
    shutil.rmtree(d,ignore_errors=True); return f'{name}: '+('caught '+out[0] if out else 'NOT CAUGHT')
from concurrent.futures import ThreadPoolExecutor
with ThreadPoolExecutor(2) as p:
    for r in p.map(lambda x: one(*x), enumerate(k for k in M if len(sys.argv)<4 or any(w in k for w in sys.argv[3:]))): print(r,flush=True)
