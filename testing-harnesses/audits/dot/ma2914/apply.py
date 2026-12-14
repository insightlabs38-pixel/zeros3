from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('// agRefresh brings')
b=s.index('// agTailLocked indexes',a)
x=s[a:b]
k='} else if fi, err := g.f.Stat(); err != nil || fi.Size() != g.size {'
assert x.count(k)==1
x=x.replace(k,'} else if ma2914SizeChanged(g.f,g.size) {',1)
add='''var ma2914Mode atomic.Uint32
var ma2914Stats atomic.Uint64

// This private experiment is called only while the group's read handle is protected
// by the authority index RLock. It never caches or suppresses filesystem checks.
func ma2914SizeChanged(f *os.File, size int64) bool {
    ma2914Stats.Add(1)
    switch ma2914Mode.Load() {
    case 1:
        var stat syscall.Stat_t
        r,e:=f.SyscallConn()
        if e!=nil{return true}
        var statErr error
        e=r.Control(func(fd uintptr){ statErr=syscall.Fstat(int(fd),&stat) })
        return e!=nil||statErr!=nil||stat.Size!=size
    case 2:
        var stat syscall.Stat_t
        e:=syscall.Fstat(int(f.Fd()),&stat)
        runtime.KeepAlive(f)
        return e!=nil||stat.Size!=size
    default:
        info,e:=f.Stat()
        return e!=nil||info.Size()!=size
    }
}

'''
Path(sys.argv[2]).write_text(s[:a]+add+x+s[b:])
