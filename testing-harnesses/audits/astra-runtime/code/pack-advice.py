"""Test-only Linux amd64 overlay on a verified DOI setup.
Before each pair, reset only this store's private descriptor cache and
open its single local pack. Hold no extra descriptor through requests.
Record every observed ReadAt against this descriptor, including repeated
calls, then measure its page union outside the timed region. Compare
normal with random file advice in alternating orders. No device inference."""
from pathlib import Path
import sys
d=Path(sys.argv[1])
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
s=(d/'zeros3.go').read_text()
a='func (f *packFile) ReadAt(p []byte, off int64) (int, error) {'
sub(a,'''var fileProbe struct{
    sync.Mutex
    target *packFile
    misses int
    calls [][2]int64
}
'''+a+'''
    fileProbe.Lock()
    if fileProbe.target!=nil && len(p)>0{
        if f!=fileProbe.target{fileProbe.misses++}else{
            fileProbe.calls=append(fileProbe.calls,[2]int64{off,off+int64(len(p))})
        }
    }
    fileProbe.Unlock()''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for turn, policy := range "012012120201210102021" {','''if len(packs)!=1 {t.Fatal("want exactly one pack")}
    execMode:=os.Getenv("POLICY")
    if execMode!="0" && execMode!="2" {t.Fatal("execution policy")}
    for turn, policy := range "01011010010110" {''')
sub("burstMode.Store(int32(policy - '0'))","burstMode.Store(int32(execMode[0]-'0'))")
sub('if phase == "evict" {','''if phase=="evict"{
        l.s.fds.purge()''')
a='fmt.Printf("turn=%d mode=%c spec=%s burst=%s\\n", turn, policy, spec, phase)'
sub(a,'''if phase=="evict"{
        ref,err:=l.s.fds.get(packs[0].path);mustOK(t,err)
        if ref.f.body!=nil {t.Fatal("remote")}
        _,_,errno:=syscall.Syscall6(syscall.SYS_FADVISE64,ref.f.File.Fd(),0,0,uintptr(policy-'0'),0,0)
        l.s.fds.put(ref)
        if errno!=0{t.Fatal("advice",errno)}
        fileProbe.Lock()
        fileProbe.target=ref.f
        fileProbe.Unlock()
    }
    fileProbe.Lock()
    fileProbe.calls=make([][2]int64,0,512)
    fileProbe.misses=0
    fileProbe.Unlock()
    fmt.Printf("turn=%d advice=%c policy=%s spec=%s burst=%s\\n",turn,policy,execMode,spec,phase)''')
# Mandatory placement after CPU and process I/O samples.
sub('active.Wait()', '''active.Wait()
    fileProbe.Lock()
    calls,other:=fileProbe.calls,fileProbe.misses
    if phase=="repeat"{fileProbe.target=nil}
    fileProbe.Unlock()
    page:=int64(os.Getpagesize())
    unique:=make(map[int64]bool)
    var asked int64
    lo,hi:=total,int64(0)
    for _,call:=range calls{
        if call[0]<0 || call[1]>total || call[0]>=call[1]{t.Fatal("out of file")}
        asked+=call[1]-call[0]
        lo=min(lo,call[0]);hi=max(hi,call[1])
        for i:=call[0]/page;i<=(call[1]-1)/page;i++{unique[i]=true}
    }
    fmt.Printf("ledger calls=%d other=%d requested=%d unionB=%d lo=%d hi=%d page=%d\\n",len(calls),other,asked,int64(len(unique))*page,lo,hi,page)
''')
(d/'lab.go').write_text(s)
