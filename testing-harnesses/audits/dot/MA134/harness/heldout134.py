from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a=src.index('func TestDF23BenchDiskCache(')
b=src.index('\n}\n',a)+2
s=src[a:b].replace('TestDF23BenchDiskCache','TestMA134HeldOut')
i=s.index('\n')
s=s[:i]+'''\n mib,e:=strconv.Atoi(os.Getenv("MA134_DISK_MIB"));if e!=nil||mib<1{t.Fatal("set MA134_DISK_MIB")}
 region,e:=strconv.Atoi(os.Getenv("MA134_REGION_PAGES"));if e!=nil||region<0{t.Fatal("set MA134_REGION_PAGES")}'''+s[i:]
s=s.replace('remoteCacheBytes, remoteDiskCacheBytes = 64<<20, 0','remoteCacheBytes, remoteDiskCacheBytes = 1<<20, 0')
s=s.replace('remoteDiskCacheBytes = 1 << 30','remoteDiskCacheBytes = int64(mib)<<20')
old='rs, _ := remoteStoreFor(dir)'
assert s.count(old)==1
s=s.replace(old,old+'''\n                if rs.disk!=nil {rs.disk.regionPages=int64(region)}''')
Path(sys.argv[2]).write_text('package main\nimport("os";"fmt";"strconv";"path/filepath";"testing";"time";mrand "math/rand")\n'+s+'\n')
