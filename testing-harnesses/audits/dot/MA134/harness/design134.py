from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type remoteDiskCache struct {')
a=s.index('\n',a)+1
s=s[:a]+'\tregionPages int64 // nonzero only in the segmented-cache lab\n'+s[a:]
i=s.index('func (c *remoteDiskCache) slot()')
s=s[:i]+'''// region returns a local cache file and slot, not a remote object key.
func (c *remoteDiskCache) region(name string, idx int64)(string,int64) {
 if c.regionPages<=0 || idx<0{return name,idx}
 region,slot:=idx/c.regionPages,idx%c.regionPages
 return strings.TrimSuffix(name,".rpc")+"-r"+strconv.FormatInt(c.regionPages,36)+"-"+strconv.FormatInt(region,36)+".rpc",slot
}
'''+s[i:]
a=s.index('func (c *remoteDiskCache) get(')
b=s.index('\n// Scratch stays',a)
x=s[a:b].replace('f, fh := c.file(name, false)','cacheName,slot:=c.region(name,idx)\n f, fh := c.file(cacheName,false)').replace('idx*c.slot()', 'slot*c.slot()')
s=s[:a]+x+s[b:]
a=s.index('func (c *remoteDiskCache) put(')
b=s.index('\n// drop clears',a)
x=s[a:b].replace('f, fh := c.file(name, true)','cacheName,slot:=c.region(name,idx)\n f, fh:=c.file(cacheName,true)').replace('idx*c.slot()', 'slot*c.slot()').replace('c.evict(name)','c.evict(cacheName)').replace('c.evictTo(name,','c.evictTo(cacheName,')
s=s[:a]+x+s[b:]
a=s.index('func (c *remoteDiskCache) drop(')
b=s.index('\n// evict removes',a)
x=s[a:b].replace('if f, fh := c.file(name, false);','cacheName,slot:=c.region(name,idx)\n if f,fh:=c.file(cacheName,false);').replace('idx*c.slot()', 'slot*c.slot()')
s=s[:a]+x+s[b:]
a=s.index('func (c *remoteDiskCache) forget(')
b=s.index('// ---- remote bodies',a)
s=s[:a]+'''func (c *remoteDiskCache) forget(name string) {
 if c==nil{return}
 c.mu.Lock()
 defer c.mu.Unlock()
 c.forgetOne(name)
 if c.regionPages<=0{return}
 prefix:=strings.TrimSuffix(name,".rpc")+"-r"
 entries,_:=os.ReadDir(c.dir)
 for _,e:=range entries{
  k:=e.Name()
  if strings.HasPrefix(k,prefix)&&strings.HasSuffix(k,".rpc"){c.forgetOne(k)}
 }
}
func(c *remoteDiskCache) forgetOne(name string){
 path:=filepath.Join(c.dir,name)
 if f:=c.files[name];f!=nil{
  c.closeHandle(f)
  c.used-=f.base+int64(len(f.slots))*c.slot()
  delete(c.files,name)
 }else{
  c.used-=allocatedBytes(path)
 }
 os.Remove(path)
}

'''+s[b:]
if len(sys.argv)>3 and sys.argv[3]=="append":
 old='return strings.TrimSuffix(name,".rpc")+"-r"+strconv.FormatInt(c.regionPages,36)+"-"+strconv.FormatInt(region,36)+".rpc",slot'
 assert s.count(old)==1
 s=s.replace(old,'''var tmp [72]byte
   b:=append(tmp[:0],strings.TrimSuffix(name,".rpc")...)
   b=strconv.AppendInt(append(b,"-r"...),c.regionPages,36)
   b=strconv.AppendInt(append(b,'-'),region,36)
   return string(append(b,".rpc"...)),slot''')
Path(sys.argv[2]).write_text(s)
