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
    'lr493Phase.Store(1)\n\tdefer lr493Phase.Store(0)')
carry=add_before(carry,'var proven map[[32]byte]bool','lr493Phase.Store(2)')
carry=add_before(carry,'needErr := make([]error, len(need))','lr493Phase.Store(3)')
s=s[:i]+carry+s[j:]
a='type packFile struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n\tlr493ID [2]uint64',1)
a='return &packFile{File: os.NewFile(uintptr(fd), path), body: remoteBodyAt(path), cached: cached}, nil'
assert s.count(a)==1
s=s.replace(a,'''f := &packFile{File: os.NewFile(uintptr(fd), path), body: remoteBodyAt(path), cached: cached}
    if lr493Enabled.Load() && f.body==nil {
        var st syscall.Stat_t
        if err:=syscall.Fstat(fd,&st);err==nil {
            f.lr493ID=[2]uint64{uint64(st.Dev),uint64(st.Ino)}
        } else {lr493Missing.Store(true)}
    }
    return f,nil''')
a='func (f *packFile) ReadAt(p []byte, off int64) (int, error) {\n\tif f.body == nil {\n\t\treturn f.File.ReadAt(p, off)'
assert s.count(a)==1
s=s.replace(a,'''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
    if f.body == nil {
        n,e:=f.File.ReadAt(p,off)
        lr493Observe(f,off,n)
        return n,e''')
a='func (f *packFile) Read(p []byte) (int, error) {\n\tif f.body == nil {\n\t\treturn f.File.Read(p)'
assert s.count(a)==1
s=s.replace(a,'''func (f *packFile) Read(p []byte) (int, error) {
    if f.body == nil {
        if lr493Phase.Load() == 0 { return f.File.Read(p) }
        off,e:=f.File.Seek(0,io.SeekCurrent)
        n,err:=f.File.Read(p)
        if e==nil {lr493Observe(f,off,n)} else {lr493Missing.Store(true)}
        return n,err''')
code='var lr493Phase atomic.Int32\nvar lr493Missing atomic.Bool\nvar lr493Enabled atomic.Bool\nvar lr493mu sync.Mutex\ntype lr493Event struct{\n phase int32\n device,inode uint64\n off int64\n n int\n}\nvar lr493Events []lr493Event\n\nfunc lr493Observe(f *packFile,off int64,n int) {\n phase:=lr493Phase.Load()\n if phase==0||n==0{return}\n if f.lr493ID[1]==0{lr493Missing.Store(true);return}\n lr493mu.Lock()\n defer lr493mu.Unlock()\n if len(lr493Events)>=200000{lr493Missing.Store(true);return}\n lr493Events=append(lr493Events,lr493Event{phase,f.lr493ID[0],f.lr493ID[1],off,n})\n}\n\n'
# Keep read validation and result/error order. Only dispatch groups in reverse
# publication order when staged rows map exactly to the original need slice.
i=s.index('needErr := make([]error, len(need))',s.index('func (s *Store) carryLivePacksOnce'))
j=s.index('for i, c := range need {',i)
part=s[i:j]
left="""parallelForState(len(need), maintWorkers(), 32, func() *packHandles { return &packHandles{} }, (*packHandles).close,
		func(h *packHandles, i int) {"""
assert part.count(left)==1
part=part.replace(left,'check := func(h *packHandles, i int) {')
assert part.endswith('})\n\t')
part=part[:-4]+"""}
	valid := lr493Reverse.Load() && dest==nil && !enc.verifiedRaw && len(staged)>1
	var bounds []int
	pos:=0
	if valid {
		bounds=make([]int,0,len(staged)+1)
		bounds=append(bounds,0)
		for _,sp:=range staged{
			for _,e:=range sp.entries{
				if pos>=len(need)||e.sha!=need[pos].sum||sp.t!=need[pos].t{valid=false;break}
				pos++
			}
			if !valid{break}
			bounds=append(bounds,pos)
		}
		valid=valid && pos==len(need)
	}
	if valid {
		lr493Reordered.Add(1)
		for k:=len(bounds)-2;k>=0;k--{
			start,end:=bounds[k],bounds[k+1]
			parallelForState(end-start, maintWorkers(),32,func()*packHandles{return &packHandles{}},(*packHandles).close,func(h *packHandles,i int){check(h,start+i)})
		}
	}else{
		parallelForState(len(need), maintWorkers(),32,func()*packHandles{return &packHandles{}},(*packHandles).close,check)
	}
	"""
s=s[:i]+part+s[j:]
code+='\nvar lr493Reverse atomic.Bool\nvar lr493Reordered atomic.Int64\n'
# Inspect the actual Linux page-cache residency of the freshly published
# fixture files. No eviction, page touching, or timing.
s=s.replace('"time"','"time"\n "unsafe"',1)
a='needErr := make([]error, len(need))'
i=s.index(a,s.index('func (s *Store) carryLivePacksOnce'))
s=s[:i]+"""if lr493Enabled.Load() {
		for _,sp:=range staged{
			p:=filepath.Join(tierPackDir(s.root,sp.t),hex.EncodeToString(sp.hash[:])+packFileSuffix)
			r,n,err:=lr493Residency(p)
			if err!=nil {lr493MinCoreErrors.Add(1);continue}
			lr493Present.Add(r);lr493Pages.Add(n)
		}
	}
	"""+s[i:]
code+="""
var lr493Present,lr493Pages,lr493MinCoreErrors atomic.Int64
func lr493Residency(path string) (int64,int64,error) {
	f,e:=os.Open(path)
	if e!=nil{return 0,0,e}
	defer f.Close()
	st,e:=f.Stat()
	if e!=nil{return 0,0,e}
	if !st.Mode().IsRegular()||st.Size()<=0||st.Size()>512<<20{return 0,0,errors.New("wrong fixture mapping size")}
	m,e:=syscall.Mmap(int(f.Fd()),0,int(st.Size()),syscall.PROT_NONE,syscall.MAP_SHARED)
	if e!=nil{return 0,0,e}
	defer syscall.Munmap(m)
	z:=os.Getpagesize()
	v:=make([]byte,(len(m)+z-1)/z)
	_,_,en:=syscall.Syscall(syscall.SYS_MINCORE,uintptr(unsafe.Pointer(&m[0])),uintptr(len(m)),uintptr(unsafe.Pointer(&v[0])))
	runtime.KeepAlive(m)
	runtime.KeepAlive(v)
	if en!=0{return 0,0,en}
	r:=int64(0)
	for _,b:=range v{if b&1!=0{r++}}
	return r,int64(len(v)),nil
}
"""
(p/'src/zeros3.go').write_text(s+'\n'+code)
