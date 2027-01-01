"""Controlled residency. Modes 1 and 3 take the identical first-miss
path. Mode 2 keeps run geometry and uses cached expansions. Mode 0 bypasses scanReader. Restore
each layout from verified reads, freeze admission, compare the actual
resident record bitmap before and after every signed request group."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
names='scans streams hits hitB keptGap decoded'.split()
sub('type scanReader struct {','''var islandMode atomic.Int32
var islandGroup int
var islandStats struct {'''+','.join(names)+''' atomic.Int64}
type scanReader struct {''')
sub('if r := s.openScan(sm, rng); r != nil {','if islandMode.Load()!=0 {if r := s.openScan(sm,rng);r!=nil{ islandStats.scans.Add(1)')
sub('return r\n\t\t\t}\n\t\t}\n\t}\n\trd := s.openFallbackReaderFor(sm, rng, bg)','return r}\n   }\n  }\n }\n rd := s.openFallbackReaderFor(sm,rng,bg)')
sub('r.tail = r.s.newStreamReaderFor', 'islandStats.streams.Add(1);r.tail = r.s.newStreamReaderFor')
sub('if repeated && (!r.producer', 'if islandMode.Load()==2 && repeated && (!r.producer')
sub('copy(dst, p)\n\t\t\t\treturn dst, nil', 'islandStats.hits.Add(1);islandStats.hitB.Add(int64(len(p)));copy(dst,p);return dst,nil')
sub('r.off += hi - lo','islandStats.hits.Add(1);islandStats.hitB.Add(hi-lo);r.off+=hi-lo')
sub('if r.producer && r.st != nil && !r.keep(p) {\n\t\tr.st = nil\n\t}','''if islandMode.Load()==4 && r.producer && r.idx%islandGroup!=0 {
    r.keep(p)
 }
''')
i=s.index('data := stored',s.index('func decodePackPayloadD('))
s=s[:i]+'islandStats.decoded.Add(int64(logical))\n'+s[i:]
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
sub('"syscall"', '"syscall";"unsafe"')
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {',r'''
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Fatal("requires Linux amd64")}
 islandGroup,err=strconv.Atoi(os.Getenv("ISLAND_GROUP"))
 mustOK(t,err)
 if islandGroup<2{t.Fatal("bad spacing")}
 packs:=l.s.packSnap().packs
 if len(packs)!=1{t.Fatal("need one local pack")}
 path:=packs[0].path
 root,e:=filepath.EvalSymlinks(l.dir);mustOK(t,e)
 actual,e:=filepath.EvalSymlinks(path);mustOK(t,e)
 rel,e:=filepath.Rel(root,actual);mustOK(t,e)
 fi,e:=os.Stat(actual);mustOK(t,e)
 if !filepath.IsLocal(rel)||!fi.Mode().IsRegular()||fi.Size()!=packs[0].size||fi.Size()<=0{t.Fatal("unexpected fixture")}
 _,sm,e:=l.s.headServed("b","exe");mustOK(t,e)
 cc:=l.s.ccache
 bitmap:=func()string{
    b:=make([]byte,sm.chunkCount())
    for i:=range b{
        sum:=sm.sum(i)
        sh:=cc.shard(&sum)
        sh.mu.RLock()
        if ent:=sh.m[sum];ent!=nil&&!ent.expired()&&int64(len(ent.val))==sm.length(i){b[i]='1'}else{b[i]='0'}
        sh.mu.RUnlock()
    }
    return string(b)
 }
 var expectedLayout string
 for order,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
  for turn,mode:=range perm{
    active.Wait()
    cc.purge()
    for i:=range cc.scans{cc.scans[i].Store(0)}
    for i:=range cc.shards{
        sh:=&cc.shards[i]
        sh.sightings.Store(0)
        sh.snapLooks.Store(sh.hits.Load()+sh.misses.Load())
        sh.snapHits.Store(sh.hits.Load());sh.snapAdmits.Store(sh.admits.Load())
    }
    if cc.stats().Bytes!=0{t.Fatal("cache contents")}
    islandMode.Store(4)
    for range 2{
        rd:=l.s.openScan(sm,byteRange{0,int64(len(large))-1})
        if rd==nil{t.Fatal("no scan")}
        data,e:=df134All(rd)
        if e!=nil||!bytes.Equal(data,large){t.Fatal("wrong prime",e)}
    }
    layout:=bitmap()
    if expectedLayout==""{expectedLayout=layout}
    if layout!=expectedLayout||layout[0]!='0'||!strings.Contains(layout,"1"){t.Fatal("layout mismatch",layout,expectedLayout)}
    islandMode.Store(int32(mode-'0'))
    l.s.fds.purge()
    ref,e:=l.s.fds.get(path);mustOK(t,e)
    if ref.f.body!=nil{t.Fatal("remote")}
    mustOK(t,ref.f.Sync())
    _,_,errno:=syscall.Syscall6(syscall.SYS_FADVISE64,ref.f.File.Fd(),0,0,4,0,0)
    if errno!=0{t.Fatal("evict",errno)}
    // Observe mapped pages of our disposable pack without touching them.
    // Eviction advice can succeed yet leave most of the file resident.
    observePages:=func(when string){
        size:=int(fi.Size())
        mm,e:=syscall.Mmap(int(ref.f.File.Fd()),0,size,syscall.PROT_READ,syscall.MAP_SHARED)
        mustOK(t,e)
        vec:=make([]byte,(size+os.Getpagesize()-1)/os.Getpagesize())
        _,_,errno:=syscall.Syscall(syscall.SYS_MINCORE,uintptr(unsafe.Pointer(&mm[0])),uintptr(size),uintptr(unsafe.Pointer(&vec[0])))
        runtime.KeepAlive(mm)
        mustOK(t,syscall.Munmap(mm))
        if errno!=0{t.Fatal("mincore",errno)}
        count:=0
        for _,v:=range vec{count+=int(v&1)}
        fmt.Printf("pages=%s order=%d mode=%c present=%d total=%d\n",when,order,mode,count,len(vec))
    }
    observePages("before")
    l.s.fds.put(ref)
    for step,spec:=range strings.Fields(os.Getenv("CASES")){
        fmt.Printf("order=%d turn=%d mode=%c step=%d spec=%s resident=%s charged=%d\n",order,turn,mode,step,spec,layout,cc.stats().Bytes)
'''+'\n'.join('islandStats.'+n+'.Store(0)' for n in names))
i=s.rindex('active.Wait()')+len('active.Wait()')
s=s[:i]+'''
        if step==0{ref,e=l.s.fds.get(path);mustOK(t,e);observePages("after");l.s.fds.put(ref)}
        if bitmap()!=layout{t.Fatal("residency changed")}
        fmt.Printf("mechanism '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('islandStats.'+n+'.Load()' for n in names)+')\n'+s[i:]
(out/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
