from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3].split('-')
if 'name' in mode:
 a=s.index('func remoteDiskName(')
 b=s.index('\n// noteObject',a)
 s=s[:a]+'''func remoteDiskName(root, key, objectSHA string) string {
  var encoded [256]byte
  b:=append(encoded[:0], root...)
  b=append(b,0)
  b=append(b,key...)
  b=append(b,0)
  b=append(b,objectSHA...)
  b=strconv.AppendInt(append(b,0), remotePageBytes,10)
  h:=sha256.Sum256(b)
  var name [36]byte
  hex.Encode(name[:32],h[:16])
  copy(name[32:],".rpc")
  return string(name[:])
}
'''+s[b:]
if 'split' in mode:
 a=s.index('func (c *remoteDiskCache) get(')
 b=s.index('\n// put stores',a)
 x=s[a:b]
 old='''\tbuf := make([]byte, n+8)
\tif _, err := fh.ReadAt(buf, idx*c.slot()); err != nil {
\t\tc.stats.DiskMisses.Add(1)
\t\treturn nil, false
\t}
\tt := buf[n:]'''
 assert x.count(old)==1
 x=x.replace(old,'''\tbuf := make([]byte,n)
  var trailer [8]byte
  off:=idx*c.slot()
  if _,err:=fh.ReadAt(buf,off);err!=nil{
   c.stats.DiskMisses.Add(1)
   return nil,false
  }
  if _,err:=fh.ReadAt(trailer[:],off+int64(n));err!=nil{
   c.stats.DiskMisses.Add(1)
   return nil,false
  }
  t:=trailer[:]''')
 s=s[:a]+x+s[b:]
if 'pool' in mode:
 a=s.index('// put stores page idx')
 b=s.index('func (c *remoteDiskCache) drop(',a)
 x=s[a:b]
 old='\tbuf := make([]byte, len(data)+8)'
 assert x.count(old)==1
 x=x.replace(old,'''\tvar buf []byte
  size:=len(data)+8
  if int64(size)<=c.slot(){
   owned:=remoteDiskWriteScratch.Get().(*[]byte)
   if cap(*owned)<size{*owned=make([]byte,c.slot())}
   buf=(*owned)[:size]
   defer remoteDiskWriteScratch.Put(owned)
  } else {
   buf=make([]byte,size)
  }''')
 s=s[:a]+'''// Scratch stays private to one page write and is returned after WriteAt.
var remoteDiskWriteScratch = sync.Pool{New:func()any{b:=make([]byte,remotePageBytes+8);return &b}}

'''+x+s[b:]
Path(sys.argv[2]).write_text(s)
