from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('TestLR82AuthenticTrace','TestMA134Native')
s=s.replace('"sort"','"sort"\n "strconv"\n "path/filepath"')
pos=s.index('\n\tg1CDCSpecific')
s=s[:pos]+'''\n mib,err:=strconv.Atoi(os.Getenv("MA134_DISK_MIB"));if err!=nil||mib<1{t.Fatal("set MA134_DISK_MIB")}
 region,err:=strconv.Atoi(os.Getenv("MA134_REGION_PAGES"));if err!=nil||region<0{t.Fatal("set MA134_REGION_PAGES")}
'''+s[pos:]
s=s.replace('smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = false, 64<<20, 1<<20','smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = false, int64(mib)<<20, 1<<20')
s=s.replace('remoteDiskCacheBytes = 64 << 20','remoteDiskCacheBytes = int64(mib) << 20')
old='\tdefer s.Close()'
assert s.count(old)==1
s=s.replace(old,old+'''\n rs0,e:=remoteStoreFor(s.root);if e!=nil||rs0.disk==nil{t.Fatal("disk fixture unavailable",e)}
 rs0.disk.regionPages=int64(region)
 snapshot:=rs0.snapshot()
''')
i=s.rfind('\n}')
s=s[:i]+'''\n final:=remoteStatsDelta(rs0.snapshot(),snapshot)
 dirEntries,e:=os.ReadDir(rs0.disk.dir);if e!=nil{t.Fatal(e)}
 allocated:=int64(0);files:=0
 for _,entry:=range dirEntries{if strings.HasSuffix(entry.Name(),".rpc"){allocated+=allocatedBytes(filepath.Join(rs0.disk.dir,entry.Name()));files++}}
 rs0.disk.mu.Lock(); open:=rs0.disk.open;rs0.disk.mu.Unlock()
 fmt.Printf("NATIVE134\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\n",mib,region,q,final.Gets,final.GetBytes,final.DiskHits,final.DiskWrites,final.DiskEvictions,files,open,allocated)
'''+s[i:]
Path(sys.argv[2]).write_text(s)
