from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2341'/'generate.py'),str(p)],check=True)
s=p.read_text()
a=s.index('func buildRemoteReadIndex(')
z=s.index('// parseRemoteReadIndex validates',a)
q=s[a:z]
old='func buildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {'
assert q.count(old)==1
q=q.replace(old,old+'''
 if ma2338Direct.Load()==4 {return buildRemoteReadIndexPlanned(f,size,id,objectOffset)}
 return buildRemoteReadIndexGrowing(f,size,id,objectOffset)
}
func buildRemoteReadIndexGrowing(f io.ReaderAt,size int64,id string,objectOffset int64)([]byte,error){''')
planned=r'''
func buildRemoteReadIndexPlanned(f io.ReaderAt,size int64,id string,objectOffset int64)([]byte,error){
 entries,bodySHA,err:=readPackLayout(f,size)
 if err!=nil{return nil,err}
 h:=sha256.New()
 if _,err:=io.Copy(h,io.NewSectionReader(f,0,size-packFooterSize));err!=nil{return nil,err}
 if got:=hex.EncodeToString(h.Sum(nil));got!=hex.EncodeToString(bodySHA[:])||got!=id{return nil,fmt.Errorf("remote: pack %s does not hash to its id; nothing was published",id)}

 rawLog:=remoteRawBlockLog
 bs:=uint32(1)<<rawLog
 align:=(-objectOffset)&int64(bs-1)
 cited:=map[[32]byte]bool{}
 var counts []uint16
 var bh [packBlockHeader]byte
 readFull:=func(p []byte,at int64)error{
  n,err:=f.ReadAt(p,at)
  if err==nil&&n!=len(p){err=io.ErrUnexpectedEOF}
  return err
 }
 for i,e:=range entries{
  if !isBlockedCodec(e.codec){continue}
  if err:=readFull(bh[:],int64(e.off));err!=nil{return nil,err}
  if e.stored<packBlockHeader{return nil,fmt.Errorf("remote: pack %s record %x has a truncated block table",id,e.sha[:6])}
  if counts==nil{counts=make([]uint16,len(entries))}
  counts[i]=binary.LittleEndian.Uint16(bh[2:4])
  cited[[32]byte(bh[4:36])]=true
 }
 kindWidth:=func(i int,e packEntry)(byte,int64){
  switch{
  case e.codec==packCodecRaw&&e.logical>bs:
   _,n:=rawGrid(int64(e.off),int64(e.logical),align,rawLog)
   return remoteReadRaw,n*sha256.Size
  case isBlockedCodec(e.codec):
   return remoteReadTable,int64(packBlockHeader)+int64(counts[i])*packBlockEntry
  case(e.codec==packCodecDict||e.codec==packCodecNativeDict)&&cited[e.sha]:
   return remoteReadRecord,int64(e.stored)
  }
  return 0xff,0
 }
 count:=int64(0); dataBytes:=int64(0)
 for i,e:=range entries{
  kind,n:=kindWidth(i,e)
  if kind==0xff{continue}
  if n<0||n>int64(^uint32(0))||dataBytes>math.MaxInt64-n{return nil,errors.New("remote: read index length overflow")}
  if kind==remoteReadTable&&n>int64(e.stored){return nil,fmt.Errorf("remote: pack %s record %x has a truncated block table",id,e.sha[:6])}
  count++;dataBytes+=n
 }
 if count==0{return nil,nil}
 maxInt:=int64(int(^uint(0)>>1))
 if count>int64(^uint32(0))||maxInt-dataBytes<remoteReadIndexHeader+count*remoteReadIndexEntry{return nil,errors.New("remote: read index too large")}
 head:=int64(remoteReadIndexHeader)+count*remoteReadIndexEntry
 out:=make([]byte,head+dataBytes)
 copy(out,remoteReadIndexMagic)
 out[4],out[5]=remoteReadIndexVersion,rawLog
 binary.LittleEndian.PutUint32(out[8:12],uint32(count))
 binary.LittleEndian.PutUint32(out[12:16],uint32(align))
 var buf []byte
 j:=remoteReadIndexHeader
 at:=head
 for i,e:=range entries{
  kind,n:=kindWidth(i,e)
  if kind==0xff{continue}
  row:=out[j:j+remoteReadIndexEntry]
  binary.LittleEndian.PutUint64(row,e.off)
  row[8]=kind
  binary.LittleEndian.PutUint32(row[12:16],uint32(n))
  dst:=out[at:at+n:at+n]
  switch kind{
  case remoteReadRaw:
   buf=slices.Grow(buf[:0],int(e.logical))[:e.logical]
   if err:=readFull(buf,int64(e.off));err!=nil{return nil,err}
   if sha256.Sum256(buf)!=e.sha{return nil,fmt.Errorf("remote: pack %s record %x is corrupt",id,e.sha[:6])}
   g1,blocks:=rawGrid(int64(e.off),int64(e.logical),align,rawLog)
   for k:=range blocks{
    lo,hi:=int64(0),g1-int64(e.off)
    if k>0{lo,hi=hi+(k-1)<<rawLog,hi+k<<rawLog}
    sum:=sha256.Sum256(buf[lo:min(int64(e.logical),hi)])
    copy(dst[k*sha256.Size:(k+1)*sha256.Size],sum[:])
   }
  case remoteReadTable:
   if err:=readFull(dst,int64(e.off));err!=nil{return nil,err}
   if binary.LittleEndian.Uint16(dst[2:4])!=counts[i]{return nil,fmt.Errorf("remote: pack %s record %x changed its block count while building the read index",id,e.sha[:6])}
   if _,err:=parsePackBlocksCodec(e.codec,dst,int(e.stored),e.logical);err!=nil{return nil,fmt.Errorf("remote: pack %s record %x: %w",id,e.sha[:6],err)}
  case remoteReadRecord:
   if err:=readFull(dst,int64(e.off));err!=nil{return nil,err}
  }
  j+=remoteReadIndexEntry;at+=n
 }
 return out,nil
}

'''
# Reserve 0xff only in planning; it is never emitted.
p.write_text(s[:a]+q+planned+s[z:])
