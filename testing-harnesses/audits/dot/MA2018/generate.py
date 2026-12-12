from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a='func (c *remoteDiskCache) put(name string, idx int64, data []byte) {'
b='// drop clears page'
i,j=s.index(a),s.index(b,s.index(a))
v=s[i:j]
prefix="""
 mode := ma2018Admission.Load()
 if mode == 2 { return }
 keep := mode == 3
 if keep {
  if !cacheSpare(c.dir,c.slot()) { return }
  c.mu.Lock()
  room := c.used+c.slot() <= c.limit
  c.mu.Unlock()
  if !room { return }
 }
"""
v=v.replace(a,a+prefix,1)
assert v.count("c.evictTo(name,")==2
v=v.replace("c.evictTo(name, c.limit*9/10)","if !keep { c.evictTo(name, c.limit*9/10) }")
v=v.replace("if !cacheSpare(c.dir, c.slot()) {","if !cacheSpare(c.dir, c.slot()) {\n if keep { return }",1)
s=s[:i]+"var ma2018Admission atomic.Int64\n\n"+v+s[j:]
p.write_text(s)
t=Path("ma2013/ma2013_test.go").read_text().replace("ma2013","ma2018").replace("MA2013","MA2018")
t=t.replace('"time"','"time"\n"os"\n"path/filepath"\n"syscall"')
t=t.replace('{"whole-set-fits",3,4<<20},{"overflow",14,2<<20}', '{"whole-set-fits",3,4<<20},{"near-cap",5,4<<20},{"overflow",14,2<<20}')
t=t.replace('remote:=newDF22Remote(t)','t.Setenv("TMPDIR",os.Getenv("MA2018_EXT4"))\n remote:=newDF22Remote(t)')
t=t.replace('mode:=(rep+step)%3','mode:=[]int{0,2,3}[(rep+step)%3]')
t=t.replace('s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}','var diskFS syscall.Statfs_t\n   if e:=syscall.Statfs(dir,&diskFS);e!=nil||diskFS.Type!=0xef53{t.Fatalf("ext4 required: %#x %v",diskFS.Type,e)}\n   s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}',1)
t=t.replace('ma2018Admission.Store(int64(mode))','oldDisk:=ma2018Blocks(t,dir)\n   ma2018Admission.Store(int64(mode))')
t=t.replace('ma2018Admission.Store(0)\n   if e!=nil','verifyDisk:=ma2018Blocks(t,dir)\n   ma2018Admission.Store(0)\n   if e!=nil',1)
t=t.replace('verify_disk_writes=%d verify_ns=', 'verify_disk_writes=%d verify_evictions=%d ext4_before=%d ext4_after=%d verify_ns=')
t=t.replace('after.DiskWrites-warm.DiskWrites,ns','after.DiskWrites-warm.DiskWrites,after.DiskEvictions-warm.DiskEvictions,oldDisk,verifyDisk,ns')
t+="""
func ma2018Blocks(t *testing.T,dir string)int64{
 t.Helper()
 files,e:=os.ReadDir(filepath.Join(dir,remoteDiskCacheDir));if e!=nil{t.Fatal(e)}
 var size int64
 for _,f:=range files{if !f.Type().IsRegular(){continue}; i,e:=f.Info();if e!=nil{t.Fatal(e)}; size+=i.Sys().(*syscall.Stat_t).Blocks*512}
 return size
}
"""
t=t.replace('df38Setup(t,remote,label,lane.n,0)','auditExt4Setup(t,remote,label,lane.n,0,os.Getenv("MA2018_EXT4"))')
Path("ma2018/ma2018_test.go").write_text(t)
