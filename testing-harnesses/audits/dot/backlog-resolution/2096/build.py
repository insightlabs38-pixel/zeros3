from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
def r(x,y):
 global s
 assert s.count(x)==1,(s.count(x),x[:140]);s=s.replace(x,y,1)
r('''// expDerive finds the identities of a member's files for its role. ck opens them as a checkpoint group.
func expDerive(files *ckFiles, role ExperimentRole, ck func() (*CheckpointReader, error)) (*expDerived, error) {''','''// expVerifiedFileSum always reads and proves the complete file.
func expVerifiedFileSum(files *ckFiles, name string) (sum [32]byte, err error) {
	f,err:=files.open(name)
	if err!=nil {return sum,err}
	sum,err=expSum(f,0,files.size[name])
	return sum,errors.Join(err,f.Close())
}

// expDigestMemo shares only whole-file digests already verified during
// this request, keyed by exact immutable file geometry. This is not a
// derivation of body SHA-256 from independent chunk digests.
type expDigestMemo struct {
	mu sync.Mutex
	byGeometry map[[32]byte][32]byte
	limit int
}
const expDigestMemoEntries = 1<<16

func (m *expDigestMemo) file(rd *FileTreeReader, files *ckFiles, ino uint64, name string) ([32]byte,error) {
	if m.limit<=0 {return expVerifiedFileSum(files,name)}
	h:=sha256.New()
	var frame [16]byte
	binary.LittleEndian.PutUint64(frame[:8],uint64(files.size[name]))
	h.Write(frame[:8])
	done:=rd.st.s.beginRead()
	ext,err:=rd.st.view.extents(ino,0,files.size[name])
	done()
	if err!=nil {return [32]byte{},err}
	for _,e:=range ext {
		b:=e.encode()
		binary.LittleEndian.PutUint64(frame[:8],uint64(e.end))
		binary.LittleEndian.PutUint64(frame[8:],uint64(len(b)))
		h.Write(frame[:]);h.Write(b)
	}
	var key [32]byte;h.Sum(key[:0])
	m.mu.Lock();sum,ok:=m.byGeometry[key];m.mu.Unlock()
	if ok {return sum,nil}
	sum,err=expVerifiedFileSum(files,name)
	if err!=nil {return sum,err}
	m.mu.Lock()
	if len(m.byGeometry)<m.limit {
		if m.byGeometry==nil {m.byGeometry=make(map[[32]byte][32]byte)}
		m.byGeometry[key]=sum
	}
	m.mu.Unlock()
	return sum,nil
}

// expDerive finds the identities of a member's files for its role. ck opens them as a checkpoint group.
// A capture-local memo is optional; ordinary independent verification never uses it.
func expDerive(files *ckFiles, role ExperimentRole, ck func() (*CheckpointReader, error), memo ...func(string)([32]byte,error)) (*expDerived, error) {''')
r('''				f, err := files.open(name)
				if err == nil {
					list[i].sum, err = expSum(f, 0, list[i].size)
					err = errors.Join(err, f.Close())
				}
				if err != nil {''','''				var err error
				if len(memo)>0 && memo[0]!=nil {
					list[i].sum,err=memo[0](name)
				} else {
					list[i].sum,err=expVerifiedFileSum(files,name)
				}
				if err != nil {''')
r('''	for _, role := range req.Roles {
		m := &rec.Members[slices.IndexFunc''','''	var memo *expDigestMemo
	if len(req.Roles)>1 {memo=&expDigestMemo{limit:expDigestMemoEntries}}
	for _, role := range req.Roles {
		m := &rec.Members[slices.IndexFunc''')
r('''			files, _, ferr := ckTreeFiles(rd)
			if err = ferr; err == nil {
				d, err = expDerive(files, role, func() (*CheckpointReader, error) { return ckFilesReader(files) })
			}''','''			files, inos, ferr := ckTreeFiles(rd)
			if err = ferr; err == nil {
				var sum func(string)([32]byte,error)
				if memo!=nil {sum=func(name string)([32]byte,error){return memo.file(rd,files,inos[name],name)}}
				d, err = expDerive(files, role, func() (*CheckpointReader, error) { return ckFilesReader(files) },sum)
			}''')
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(s);subprocess.run(['gofmt','-w',str(q)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
