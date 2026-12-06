from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
if mode!='base':
 a=s.index('func (r *remoteStore) invalidate(')
 b=s.index('\n// prefetch starts',a)
 x=s[a:b]
 old='func (r *remoteStore) invalidate(key string, off, n int64) {'
 assert x.count(old)==1
 x=x.replace(old,old+'''\n r.invalidateSized(key,-1,off,n)
}
func (r *remoteStore) invalidateSized(key string,size,off,n int64){''')
 old='\tr.mu.Lock()'
 assert x.count(old)==1
 x=x.replace(old,'''\tif size>=0 {
   if off<0||off>=size{return}
   n=min(n,size-off)
  }
'''+old)
 old='\t\tif name := r.diskName(key); name != "" {\n\t\t\tr.disk.drop(name, i)\n\t\t}'
 assert x.count(old)==1
 new='''\t\tif name := r.diskName(key); name != "" {
   width:=remotePageBytes
   if size>=0{width=min(width,size-i*remotePageBytes)}
   r.disk.dropSized(name,i,width)
  }'''
 if mode=='length-once':
  new=new.replace('if name := r.diskName(key); name != ""','if name != ""')
  x=x.replace('\tr.mu.Lock()', '\tname:=r.diskName(key)\n\tr.mu.Lock()')
 x=x.replace(old,new)
 s=s[:a]+x+s[b:]
 a=s.index('func (c *remoteDiskCache) get(')
 b=s.index('\n// Scratch stays',a)
 x=s[a:b];assert x.count('c.drop(name, idx)')==1
 s=s[:a]+x.replace('c.drop(name, idx)','c.dropSized(name,idx,int64(n))')+s[b:]
 a=s.index('func (c *remoteDiskCache) drop(')
 b=s.index('\n// evict removes',a)
 x=s[a:b]
 old='func (c *remoteDiskCache) drop(name string, idx int64) {'
 assert x.count(old)==1
 x=x.replace(old,old+'''\n c.dropSized(name,idx,remotePageBytes)
}
func (c *remoteDiskCache) dropSized(name string,idx,width int64){
 if width<=0||width>remotePageBytes{return}''')
 x=x.replace('fh.WriteAt(make([]byte, 8), idx*c.slot()+remotePageBytes)','var zero [8]byte\n\t\tfh.WriteAt(zero[:],idx*c.slot()+width)')
 s=s[:a]+x+s[b:]
 old='st.invalidate(f.body.side.Key, f.body.side.Offset+off, n)'
 assert s.count(old)==1
 s=s.replace(old,'st.invalidateSized(f.body.side.Key, f.body.side.ObjectSize, f.body.side.Offset+off,n)')
else:
 s+='\n// Compatibility shim for benchmark lanes; the incumbent has no size hint.\nfunc(r *remoteStore) invalidateSized(key string,size,off,n int64){r.invalidate(key,off,n)}\n'
Path(sys.argv[2]).write_text(s)
