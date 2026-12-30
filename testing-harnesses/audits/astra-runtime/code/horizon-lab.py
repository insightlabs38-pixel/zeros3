"""Same native binary. Freeze the new one-time policy only in controls.
A fresh local descriptor is preopened before every odd/even pair. All
arms retain descriptor reuse for the immediate second burst. The first
case in each pair asks to evict only the experiment's own pack data."""
from pathlib import Path
import sys
f=Path(sys.argv[1])
s=f.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
a='for _, spec := range strings.Fields(os.Getenv("CASES")) {'
sub(a,'''measure:=os.Getenv("BURSTS")=="1"
    order:="2"
    phases:=[]string{"native"}
    var path string
    if measure{
        order="012012120201210102021"
        phases=[]string{"evict","repeat"}
        if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Fatal("requires Linux amd64")}
        packs:=l.s.packSnap().packs
        if len(packs)!=1{t.Fatal("need one local pack")}
        path=packs[0].path
        root,e:=filepath.EvalSymlinks(l.dir);mustOK(t,e)
        actual,e:=filepath.EvalSymlinks(path);mustOK(t,e)
        rel,e:=filepath.Rel(root,actual);mustOK(t,e)
        fi,e:=os.Stat(actual);mustOK(t,e)
        if !filepath.IsLocal(rel)||!fi.Mode().IsRegular()||fi.Size()!=packs[0].size||fi.Size()<=0{t.Fatal("unexpected fixture")}
    }
    '''+a+'''
    for turn,mode:=range order{
    var target *packFD
    for _,phase:=range phases{
        if phase=="evict"{
            l.s.fds.purge()
            ref,e:=l.s.fds.get(path);mustOK(t,e)
            if ref.f.body!=nil {t.Fatal("remote")}
            mustOK(t,ref.f.Sync())
            _,_,errno:=syscall.Syscall6(syscall.SYS_FADVISE64,ref.f.File.Fd(),0,0,4,0,0)
            if errno!=0{t.Fatal("evict",errno)}
            if mode!='2'{
                ref.runAdvice.Do(func(){})
                _,_,errno=syscall.Syscall6(syscall.SYS_FADVISE64,ref.f.File.Fd(),0,0,uintptr(mode-'0'),0,0)
                if errno!=0{t.Fatal("advice",errno)}
            }
            target=ref
            l.s.fds.put(ref)
        }
        if measure{fmt.Printf("turn=%d mode=%c spec=%s burst=%s\\n",turn,mode,spec,phase)}
    ''')
sub('active.Wait()', '''active.Wait()
    if measure{
        ref,e:=l.s.fds.get(path);mustOK(t,e)
        if ref!=target{t.Fatal("descriptor changed")}
        fmt.Printf("explicit=%t\\n",ref.explicitRuns)
        l.s.fds.put(ref)
    }''')
f.write_text(s.rstrip()+'\n}\n}\n')
