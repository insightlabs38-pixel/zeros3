from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='func (s *Store) carryLivePacksOnce('
i=s.index(a)
j=s.index('func repackStore(',i)
carry=s[i:j]
def add_before(section,anchor,code):
    assert section.count(anchor)==1,anchor
    return section.replace(anchor,code+'\n\t'+anchor,1)
carry=add_before(carry,'read := func(sum [32]byte) ([]byte, error) { return s.casReadExcluding(sum, nil) }',
    'lr491Phase.Store(1)\n\tdefer lr491Phase.Store(0)')
carry=add_before(carry,'var proven map[[32]byte]bool','lr491Phase.Store(2)')
carry=add_before(carry,'needErr := make([]error, len(need))','lr491Phase.Store(3)')
s=s[:i]+carry+s[j:]
a='type packFile struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n\tlr491ID [2]uint64',1)
a='return &packFile{File: os.NewFile(uintptr(fd), path), body: remoteBodyAt(path), cached: cached}, nil'
assert s.count(a)==1
s=s.replace(a,'''f := &packFile{File: os.NewFile(uintptr(fd), path), body: remoteBodyAt(path), cached: cached}
    if lr491Enabled.Load() && f.body==nil {
        var st syscall.Stat_t
        if err:=syscall.Fstat(fd,&st);err==nil {
            f.lr491ID=[2]uint64{uint64(st.Dev),uint64(st.Ino)}
        } else {lr491Missing.Store(true)}
    }
    return f,nil''')
a='func (f *packFile) ReadAt(p []byte, off int64) (int, error) {\n\tif f.body == nil {\n\t\treturn f.File.ReadAt(p, off)'
assert s.count(a)==1
s=s.replace(a,'''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
    if f.body == nil {
        n,e:=f.File.ReadAt(p,off)
        lr491Observe(f,off,n)
        return n,e''')
a='func (f *packFile) Read(p []byte) (int, error) {\n\tif f.body == nil {\n\t\treturn f.File.Read(p)'
assert s.count(a)==1
s=s.replace(a,'''func (f *packFile) Read(p []byte) (int, error) {
    if f.body == nil {
        if lr491Phase.Load() == 0 { return f.File.Read(p) }
        off,e:=f.File.Seek(0,io.SeekCurrent)
        n,err:=f.File.Read(p)
        if e==nil {lr491Observe(f,off,n)} else {lr491Missing.Store(true)}
        return n,err''')
code='var lr491Phase atomic.Int32\nvar lr491Missing atomic.Bool\nvar lr491Enabled atomic.Bool\nvar lr491mu sync.Mutex\ntype lr491Event struct{\n phase int32\n device,inode uint64\n off int64\n n int\n}\nvar lr491Events []lr491Event\n\nfunc lr491Observe(f *packFile,off int64,n int) {\n phase:=lr491Phase.Load()\n if phase==0||n==0{return}\n if f.lr491ID[1]==0{lr491Missing.Store(true);return}\n lr491mu.Lock()\n defer lr491mu.Unlock()\n if len(lr491Events)>=200000{lr491Missing.Store(true);return}\n lr491Events=append(lr491Events,lr491Event{phase,f.lr491ID[0],f.lr491ID[1],off,n})\n}\n\n'
(p/'src/zeros3.go').write_text(s+'\n'+code)
