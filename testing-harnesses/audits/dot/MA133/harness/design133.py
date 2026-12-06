from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
if mode!='base':
 a=s.index('type remoteDiskFile struct {')
 b=s.index('\nfunc openRemoteDiskCache',a)
 x=s[a:b]
 s=s[:a]+x.replace('type remoteDiskFile struct {','type remoteDiskFile struct {\n end atomic.Int64 // monotonic observed end; -1 means unknown')+'''\nfunc (f *remoteDiskFile) extend(n int64) {
   for old:=f.end.Load(); n>old; old=f.end.Load(){
      if f.end.CompareAndSwap(old,n){return}
   }
}
'''+s[b:]
 a=s.index('func (c *remoteDiskCache) file(')
 b=s.index('\nfunc (c *remoteDiskCache) slot()',a)
 x=s[a:b]
 old='\t\tf = &remoteDiskFile{slots: map[int64]bool{}, base: allocatedBytes(path), last: c.clock}'
 assert x.count(old)==1
 if mode=='extent':
  repl=old+'''\n\t\tf.end.Store(-1)
  if info,err:=fh.Stat();err==nil{f.extend(info.Size())}'''
 else:
  repl='''\t\tf = &remoteDiskFile{slots: map[int64]bool{}, last: c.clock}
  f.end.Store(-1)
  if info, err := fh.Stat(); err == nil {
   f.extend(info.Size())
   if st, ok := info.Sys().(*syscall.Stat_t); ok { f.base=st.Blocks*512 }
  } else { f.base=allocatedBytes(path) }'''
 s=s[:a]+x.replace(old,repl)+s[b:]
 a=s.index('func (c *remoteDiskCache) get(')
 b=s.index('\n// Scratch stays',a)
 x=s[a:b]
 old='\tbuf := make([]byte, n+8)\n\tif _, err := fh.ReadAt(buf, idx*c.slot()); err != nil {'
 assert x.count(old)==1
 x=x.replace(old,'''\toff:=idx*c.slot()
  // A known extent only rejects misses; it never proves a slot valid.
  if end:=f.end.Load();end>=0&&off>=0&&(off>=end||int64(n)+8>end-off){
   c.stats.DiskMisses.Add(1)
   return nil,false
  }
  buf:=make([]byte,n+8)
  if _,err:=fh.ReadAt(buf,off);err!=nil{''')
 s=s[:a]+x+s[b:]
 a=s.index('func (c *remoteDiskCache) put(')
 b=s.index('\n// drop clears',a)
 x=s[a:b]
 old='\tc.stats.DiskWrites.Add(1)'
 assert x.count(old)==1
 s=s[:a]+x.replace(old,'\tf.extend(idx*c.slot()+int64(len(buf)))\n'+old)+s[b:]
Path(sys.argv[2]).write_text(s)
