from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=(p.parent.parent.parent/'ma1257/src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a='func buildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {'
one(a,'''// offloadSnapshot is owned and immutable throughout one eligible offload.
// The body digest excludes the pack footer; the upload digest includes it.
type offloadSnapshot struct {
 data []byte
 body [32]byte
 upload [32]byte
}

func readOffloadSnapshot(r io.Reader, size int64) (*offloadSnapshot, error) {
 if size < packHeaderSize+packFooterSize || size > remotePartBytes {
   return nil,errors.New("remote: out-of-range offload snapshot")
 }
 snapshot := &offloadSnapshot{data:make([]byte,size)}
 if _, err:=io.ReadFull(r,snapshot.data);err!=nil{return nil,err}
 cut:=len(snapshot.data)-packFooterSize
 h:=sha256.New()
 h.Write(snapshot.data[:cut])
 h.Sum(snapshot.body[:0])
 h.Write(snapshot.data[cut:])
 h.Sum(snapshot.upload[:0])
 return snapshot,nil
}

'''+a+'''
 return buildRemoteReadIndexSource(f,size,id,objectOffset,nil)
}

func (snapshot *offloadSnapshot) readIndex(id string, objectOffset int64) ([]byte,error) {
 return buildRemoteReadIndexSource(bytes.NewReader(snapshot.data),int64(len(snapshot.data)),id,objectOffset,snapshot)
}

func buildRemoteReadIndexSource(f io.ReaderAt, size int64, id string, objectOffset int64, snapshot *offloadSnapshot) ([]byte,error) {''')
a='''h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, 0, size-packFooterSize)); err != nil {
		return nil, err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != hex.EncodeToString(bodySHA[:]) || got != id {'''
one(a,'''var got [32]byte
 if snapshot!=nil{
   got=snapshot.body
 }else{
   h:=sha256.New()
   if _,err:=io.Copy(h,io.NewSectionReader(f,0,size-packFooterSize));err!=nil{return nil,err}
   h.Sum(got[:0])
 }
 if got!=bodySHA || hex.EncodeToString(got[:])!=id {''')
a='''buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
			if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
				return nil, err
			}'''
one(a,'''if snapshot!=nil {
    end:=uint64(size-packFooterSize)
    length:=uint64(e.logical)
    if e.off>end || length>end-e.off{return nil,fmt.Errorf("remote: pack %s raw record outside body",id)}
    buf=snapshot.data[e.off:e.off+length:e.off+length]
   }else{
    buf=slices.Grow(buf[:0],int(e.logical))[:e.logical]
    if _,err:=f.ReadAt(buf,int64(e.off));err!=nil{return nil,err}
   }''')
a='''var prepared []byte
	var sum string
	if len(g) == 1 && size > 0 && size <= remotePartBytes {
		prepared = make([]byte, size)
		if _, e := io.ReadFull(readers[0], prepared); e != nil {
			return size, 0, 0, e
		}
		digest := sha256.Sum256(prepared)
		sum = hex.EncodeToString(digest[:])
	} else {'''
one(a,'''var prepared *offloadSnapshot
 var sum string
 if len(g)==1 && size>=packHeaderSize+packFooterSize && size<=remotePartBytes{
   var e error
   prepared,e=readOffloadSnapshot(readers[0],size)
   if e!=nil{return size,0,0,e}
   sum=hex.EncodeToString(prepared.upload[:])
 }else{''')
one('rs.putProved(ctx, key, "", prepared, sum)','rs.putProved(ctx,key,"",prepared.data,sum)')
one('ri, err := buildRemoteReadIndex(files[i], m.info.size, m.info.id, members[i].Offset)', '''var ri []byte
  if prepared!=nil {
    if id.bodySHA!=prepared.body{return size,size,stubs,fmt.Errorf("remote: original pack %s identity differs from the upload snapshot",m.info.id)}
    ri,err=prepared.readIndex(m.info.id,members[i].Offset)
  }else{
    ri,err=buildRemoteReadIndex(files[i],m.info.size,m.info.id,members[i].Offset)
  }''')
# Release the only private slice once the single sidecar has been derived.
a='ri,err=prepared.readIndex(m.info.id,members[i].Offset)'
one(a,a+'\n    prepared=nil')
p.write_text(s)
