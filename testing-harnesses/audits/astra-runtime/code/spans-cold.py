"""Linux/amd64 TestAstraLab diagnostic on DO. One pack layout per
process. Cross the first and second burst with three policies in all
six orders. Advise only the signed test fixture's own ordinary pack
files. Verify realized cold/warm separation from /proc/self/io.
0 CF dispatch, 1 DL, 2 DO. All modes have the same diagnostic counters."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
keys='pipes excess spans segmented expanded'.split()
sub('type pipeReader struct {','''var burstMode atomic.Int32
var burstCounts struct {'''+','.join(keys)+''' atomic.Int64}
type pipeReader struct {''')
sub('p.interest = &s.pipeInterest[id]', 'burstCounts.pipes.Add(1); p.interest = &s.pipeInterest[id]')
sub('return &countedReader{objectReader: r, n: &s.pipeStreams}', '''if r.overflow {
    burstCounts.excess.Add(1)
    r.overflow=burstMode.Load()!=0
}
return &countedReader{objectReader: r, n: &s.pipeStreams}''')
sub('together := !prefix','together := burstMode.Load()!=0 && !prefix')
sub('span := together','span := burstMode.Load()==2 && together')
sub('if i == 0 || pipeInflightBytes < int64(packRunMaxLogical) {','if burstMode.Load()!=2 || i == 0 || pipeInflightBytes < int64(packRunMaxLogical) {')
sub('got, err := r.fetchSpan(f, buf, start, rh, locs)','burstCounts.spans.Add(1); got, err := r.fetchSpan(f, buf, start, rh, locs)')
sub('got, err := f.ReadAt(buf[pos:end], start+int64(pos))','burstCounts.segmented.Add(1); got, err := f.ReadAt(buf[pos:end], start+int64(pos))')
sub('if r.decoded += int(l.logical);','if l.codec!=packCodecRaw{burstCounts.expanded.Add(int64(l.logical))}; if r.decoded += int(l.logical);')
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
a='for _, spec := range strings.Fields(os.Getenv("CASES")) {'
sub(a,'''if runtime.GOOS!="linux" || runtime.GOARCH!="amd64"{t.Fatal("requires Linux amd64")}
    root,e:=filepath.EvalSymlinks(l.dir)
    mustOK(t,e)
    packs:=l.s.packSnap().packs
    if len(packs)==0{t.Fatal("empty pack set")}
    var total int64
    for _,p:=range packs{
        path,e:=filepath.EvalSymlinks(p.path);mustOK(t,e)
        rel,e:=filepath.Rel(root,path);mustOK(t,e)
        if !filepath.IsLocal(rel){t.Fatal("outside fixture")}
        fi,e:=os.Stat(path);mustOK(t,e)
        if !fi.Mode().IsRegular() || fi.Size()!=p.size || fi.Size()==0 {t.Fatal("unexpected pack",rel)}
        total+=fi.Size()
    }
    fmt.Printf("targets=%d length=%d\\n",len(packs),total)
    '''+a+'''
    for turn,policy:=range "012012120201210102021"{
        burstMode.Store(int32(policy-'0'))
        for _,phase:=range []string{"evict","repeat"}{
            if phase=="evict"{
                for _,p:=range packs{
                    f,err:=os.Open(p.path);mustOK(t,err)
                    mustOK(t,f.Sync())
                    _,_,errno:=syscall.Syscall6(syscall.SYS_FADVISE64,f.Fd(),0,0,4,0,0)
                    mustOK(t,f.Close())
                    if errno!=0{t.Fatal("FADV_DONTNEED",errno)}
                }
            }
            fmt.Printf("turn=%d mode=%c spec=%s burst=%s\\n",turn,policy,spec,phase)
            '''+';'.join('burstCounts.'+k+'.Store(0)' for k in keys))
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.pipeInterest {
        if l.s.pipeInterest[i].Load()!=0 || l.s.runInterest[i].Load()!=0 {t.Fatal("outstanding interest",i)}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in keys)+'''\\n",'''+','.join('burstCounts.'+k+'.Load()' for k in keys)+')')
(out/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
