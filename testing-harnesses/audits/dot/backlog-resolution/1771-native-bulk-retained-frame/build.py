from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
needle='''	if b.data {
		rec.payload = scratch[:rec.length]'''
assert s.count(needle)==1
s=s.replace(needle,'''	if b.data {
        if rec.length>len(scratch){return bulkRecord{},bulkFramingError("insufficient bounded chunk scratch")}
		rec.payload = scratch[:rec.length]''',1)
a=s.index('func fetchBulkChunks(');b=s.index('// uploadBulkFrame',a)
old=s[a:b]
t=old
needle='''	var body io.Reader = resp.Body
	if keep != nil {
		body = io.TeeReader(io.LimitReader(body, bulkFrameSize(bulkKindData, descs)+1), keep)
	}
	return readBulkData(body, descs, emit)'''
assert needle in t
t=t.replace(needle,'''	return readBulkDataInto(resp.Body,descs,emit,keep)''',1)
needle='''func readBulkData(body io.Reader, descs []syncChunkDescriptor, emit func(i int, data []byte) error) error {
	br, err := newBulkReader(io.LimitReader(body, bulkFrameSize(bulkKindData, descs)+1), bulkKindData, bulkBatchLimits)'''
assert needle in t
t=t.replace(needle,'''func readBulkData(body io.Reader, descs []syncChunkDescriptor, emit func(i int, data []byte) error) error {
 return readBulkDataInto(body,descs,emit,nil)
}
func readBulkDataInto(body io.Reader,descs []syncChunkDescriptor,emit func(i int,data []byte)error,keep *bytes.Buffer)error{
 size:=bulkFrameSize(bulkKindData,descs)+1
 // Only keep-only callers borrow the retained frame's payload positions.
 // Reserve the exact frame before any reader can alias it. A trailing
 // byte is an error and may grow only the discarded malformed frame.
 borrowed:=keep!=nil&&emit==nil&&size>0&&size<=int64(bulkFrameCap())+1
 if borrowed{keep.Grow(int(size-1))}
 body=io.LimitReader(body,size)
 if keep!=nil{body=io.TeeReader(body,keep)}
 br, err := newBulkReader(body, bulkKindData, bulkBatchLimits)''',1)
needle='''	scratch := make([]byte, maxSyncChunkBytes)
	for i, d := range descs {
		rec, err := br.next(scratch)'''
assert needle in t
t=t.replace(needle,'''	var scratch []byte
    if !borrowed{scratch=make([]byte,maxSyncChunkBytes)}
	for i, d := range descs {
        if borrowed{
           // The parser first consumes its descriptor into keep. The next
           // payload is read directly into the following reserved bytes;
           // TeeReader then extends keep over those very same addresses.
           available:=keep.AvailableBuffer()
           if cap(available)<bulkDescLen{return bulkFramingError("retained frame exceeds bound")}
           scratch=available[:cap(available)][bulkDescLen:]
        }
		rec, err := br.next(scratch)''',1)
s=s[:a]+t+s[b:]
Path('/tmp/zs-resume/studies/1771/modified.go.txt').write_text(s)
Path('/tmp/zs-resume/studies/1771/stock-helper.txt').write_text(old.replace('fetchBulkChunks(', 'fetchBulkChunksStock1771(',1).replace('readBulkData(', 'readBulkDataStock1771('))
