import pathlib,sys,difflib,subprocess
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('func (c *remoteDiskCache) load() bool {');z=s.index('\n// reclaim frees page bytes',a)
old=s[a:z]
new=old.replace('b := make([]byte, fi.Size()/remoteDiskRecord*remoteDiskRecord)','''if !c.shared && len(c.ext)==0 && len(c.at)==0 && len(c.free)==0 && c.pages==0 && fi.Size()>=256<<10 {
        return c.loadExclusiveWindows(c.index,fi.Size())
    }
    b := make([]byte, fi.Size()/remoteDiskRecord*remoteDiskRecord)''')+'''
// The exclusively locked, pristine cache loads its checked index in row-aligned
// windows. No partially read index can be published, and the concurrent shared
// reader's existing snapshot/CRC contract is unchanged.
func(c *remoteDiskCache)loadExclusiveWindows(reader io.ReaderAt,size int64)bool{
 rows:=size/remoteDiskRecord
 if rows<1||rows>int64(remoteDiskSlotMax)+1{return false}
 var buf [64<<10]byte
 read:=func(b []byte,off int64)bool{n,e:=reader.ReadAt(b,off);return n==len(b)||n<len(b)&&e==nil&&false}
 if !read(buf[:remoteDiskRecord],0){return false}
 h:=buf[:remoteDiskRecord]
 if string(h[:4])!=remoteDiskMagic||int64(binary.LittleEndian.Uint32(h[4:]))!=remotePageBytes||
  binary.LittleEndian.Uint32(h[8:])!=remoteDiskExtent||crc32.Checksum(h[:60],packCRC)!=binary.LittleEndian.Uint32(h[60:]){return false}
 clock:=binary.LittleEndian.Uint32(h[12:])
 ext:=make([]remoteDiskExt,rows-1)
 at:=map[remoteDiskKey]uint32{};var free []uint32;var pages int64
 for start:=int64(1);start<rows;{
  count:=min(int64(len(buf)/remoteDiskRecord),rows-start)
  b:=buf[:count*remoteDiskRecord]
  if !read(b,start*remoteDiskRecord){return false}
  for j:=int64(0);j<count;j++{
    i:=uint32(start+j-1)
    e,ok:=parseRemoteDiskExt(b[j*remoteDiskRecord:][:remoteDiskRecord])
    if _,dup:=at[e.remoteDiskKey];!ok||dup{free=append(free,i);continue}
    ext[i],at[e.remoteDiskKey]=e,i;pages+=int64(bits.OnesCount8(e.mask))
    if int32(e.since-clock)>0{clock=e.since}
  }
  start+=count
 }
 c.clock,c.ext,c.at,c.free,c.pages=clock,ext,at,free,pages
 return true
}
'''
# os.File.ReadAt valid full count suffices exactly as old; test ReaderAt explicitly requires full result.
new=new.replace('n,e:=reader.ReadAt(b,off);return n==len(b)||n<len(b)&&e==nil&&false','n,_:=reader.ReadAt(b,off);return n==len(b)')
new=subprocess.check_output(["gofmt"],input=("package main\n"+new).encode()).decode().split("\n\n",1)[1].rstrip()+"\n"
out=s[:a]+new+s[z:]
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/binary";"hash/crc32";"math/bits")\n'+old.replace(') load() bool',') stockLoad1901() bool'))
