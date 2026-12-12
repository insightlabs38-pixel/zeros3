from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index("func (c *remoteDiskCache) put(")
j=s.index("// drop clears page",i)
v=s[i:j]
assert v.count("cacheSpare(c.dir, c.slot())")==2
v=v.replace("cacheSpare(c.dir, c.slot())","ma2030CacheSpare(c.dir,fh,c.slot())")
h="""
var ma2030FD atomic.Bool

func ma2030CacheSpare(dir string, fh *os.File,n int64)bool{
 if !ma2030FD.Load(){return cacheSpare(dir,n)}
 raw,e:=fh.SyscallConn()
 if e!=nil{return cacheSpare(dir,n)}
 var st syscall.Statfs_t
 var ferr error
 e=raw.Control(func(fd uintptr){ferr=syscall.Fstatfs(int(fd),&st)})
 if e!=nil||ferr!=nil{return cacheSpare(dir,n)}
 return int64(st.Bavail)*st.Bsize-n>=2*spaceFloorAuto(int64(st.Blocks)*st.Bsize)
}

"""
p.write_text(s[:i]+h+v+s[j:])
