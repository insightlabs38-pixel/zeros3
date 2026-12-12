from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *remoteDiskCache) file(');z=s.index('func (c *remoteDiskCache) slot(',a);q=s[a:z]
sig='func (c *remoteDiskCache) file(name string, create bool) (*remoteDiskFile, *os.File) {'
assert q.count(sig)==1
q=q.replace(sig,'''func (c *remoteDiskCache) file(name string, create bool) (*remoteDiskFile, *os.File) {
 return c.ma2202File(name,create,nil)
}

func (c *remoteDiskCache) ma2202File(name string, create bool, absent *bool) (*remoteDiskFile, *os.File) {''')
old='fh, err := os.OpenFile(path, flags, 0o644)\n\tif err != nil {'
assert q.count(old)==1
q=q.replace(old,'''ma2202OpenAttempts.Add(1)
 fh, err := os.OpenFile(path, flags, 0o644)
 if err != nil {
  if !create && errors.Is(err,os.ErrNotExist) {
   ma2202NotFound.Add(1)
   if absent!=nil {*absent=true}
  }''')
s=s[:a]+q+s[z:]
a=s.index('func (c *remoteDiskCache) get(');z=s.index('// put stores page',a);q=s[a:z]
old='''func (c *remoteDiskCache) get(name string, idx int64, n int) ([]byte, bool) {
	f, fh := c.file(name, false)'''
assert q.count(old)==1
q=q.replace(old,'''func (c *remoteDiskCache) get(name string, idx int64, n int) ([]byte, bool) {
 return c.ma2202Get(name,idx,n,nil)
}

func (c *remoteDiskCache) ma2202Get(name string, idx int64, n int, absent *bool) ([]byte,bool) {
 f,fh:=c.ma2202File(name,false,absent)''')
s=s[:a]+'''var ma2202Fast atomic.Bool
var ma2202OpenAttempts,ma2202NotFound,ma2202Skipped atomic.Int64

'''+q+s[z:]
a=s.index('func (r *remoteStore) fill(');z=s.index('// readAt reads p',a);q=s[a:z]
old='''kept := owned[:0]
		for _, idx := range owned {
			p := pages[idx-first]
			if data, ok := r.disk.get(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes))); ok {'''
assert q.count(old)==1
q=q.replace(old,'''kept := owned[:0]
  absent:=false
  for _,idx:=range owned {
   p:=pages[idx-first]
   var data []byte
   var ok bool
   n:=int(min(remotePageBytes,size-idx*remotePageBytes))
   if !ma2202Fast.Load() {
    data,ok=r.disk.get(name,idx,n)
   }else if absent {
    ma2202Skipped.Add(1)
    r.stats.DiskMisses.Add(1)
   }else{data,ok=r.disk.ma2202Get(name,idx,n,&absent)}
   if ok {''')
p.write_text(s[:a]+q+s[z:])
