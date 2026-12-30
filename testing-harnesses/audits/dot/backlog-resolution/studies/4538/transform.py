def transform(s):
 a='func ReadHDF5VLenRaggedRows(ctx context.Context,r io.ReaderAt,d *HDF5VLenDirectory,start,count,maxRows,maxBytes int64)(*HDF5RaggedBuffers,error){'
 b='''func ReadHDF5VLenRaggedRows(ctx context.Context,r io.ReaderAt,d *HDF5VLenDirectory,start,count,maxRows,maxBytes int64)(*HDF5RaggedBuffers,error){return readHDF5VLenRaggedRows(ctx,r,d,start,count,maxRows,maxBytes,-1)}
// ReadHDF5VLenRaggedRowsCoalesced has a separate physical input budget;
// exact output geometry stays identical to ordinary raw-value projection.
func ReadHDF5VLenRaggedRowsCoalesced(ctx context.Context,r io.ReaderAt,d *HDF5VLenDirectory,start,count,maxRows,maxBytes,maxRead int64)(*HDF5RaggedBuffers,error){if maxRead<0{return nil,fmt.Errorf("HDF5 ragged: physical budget")};return readHDF5VLenRaggedRows(ctx,r,d,start,count,maxRows,maxBytes,maxRead)}
func readHDF5VLenRaggedRows(ctx context.Context,r io.ReaderAt,d *HDF5VLenDirectory,start,count,maxRows,maxBytes,maxRead int64)(*HDF5RaggedBuffers,error){'''
 assert s.count(a)==1;s=s.replace(a,b)
 a='''for i:=int64(0);i<count;i++{if e:=ctx.Err();e!=nil{return nil,e};v:=d.Values[start+i];b,e:=ReadHDF5VLenValue(ctx,r,d,start+i,v.Bytes);if e!=nil{return nil,e};if int64(len(b))!=v.Bytes{return fail("value size")};if d.Kind==1'''
 b='''if maxRead>=0{if e:=hdf5VLenFillRagged(ctx,r,d,start,count,maxRead,out.Values);e!=nil{return nil,e}}
 for i:=int64(0);i<count;i++{if e:=ctx.Err();e!=nil{return nil,e};v:=d.Values[start+i];b:=out.Values[at:at+v.Bytes];if maxRead<0{raw,e:=ReadHDF5VLenValue(ctx,r,d,start+i,v.Bytes);if e!=nil{return nil,e};if int64(len(raw))!=v.Bytes{return fail("value size")};copy(b,raw)};if d.Kind==1'''
 assert s.count(a)==1;s=s.replace(a,b)
 a='copy(out.Values[at:at+v.Bytes],b);at+=v.Bytes;'
 b='at+=v.Bytes;'
 assert s.count(a)==1;s=s.replace(a,b)
 return s
