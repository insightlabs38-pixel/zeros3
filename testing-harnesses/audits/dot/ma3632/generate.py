from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) completeMultipartUpload(')
j=s.index('// Without independently established SHA and CDC evidence',i)
v=s[i:j]
k=v.index('\ts.mu.Lock()')
old=v[k:]
for key,new in [('parts := make','parts = make'),('contentType := up.contentType','contentType = up.contentType'),('metadata := up.metadata','metadata = up.metadata')]:
    assert old.count(key)==1
    old=old.replace(key,new,1)
v=v[:k]+'''	var parts []*multipartPart
	var contentType string
	var metadata map[string]string
	var err error
	if len(requested)>=512 {
		parts,contentType,metadata,err=s.wideMultipartCompletionSnapshot(bucket,key,uploadID,requested)
		if err!=nil {return nil,manifestV1{},err}
	}else {
'''+old+'\t}\n\n\t'
s=s[:i]+v+s[j:]
place='// CompleteMultipartUpload validates'
assert s.count(place)==1
helper='''// wideMultipartCompletionSnapshot keeps the same immutable part
// capture as the small path and performs non-mutating checks outside mu.
func (s *Store) wideMultipartCompletionSnapshot(bucket,key,uploadID string,requested []completedPart)([]*multipartPart,string,map[string]string,error){
	s.mu.Lock()
	up,err:=s.lookupUploadLocked(bucket,key,uploadID)
	if err!=nil {s.mu.Unlock();return nil,"",nil,err}
	var prefix [32]*multipartPart
	check:=func(rp completedPart,mp *multipartPart)error{
		if mp==nil {return fmt.Errorf("%w: part %d was never uploaded",errInvalidPart,rp.PartNumber)}
		want:=strings.Trim(rp.ETag,`"`)
		if want=="" || !strings.EqualFold(want,mp.etag){return fmt.Errorf("%w: part %d etag does not match the uploaded part",errInvalidPart,rp.PartNumber)}
		return nil
	}
	for i,rp:=range requested[:len(prefix)]{
		mp:=up.parts[rp.PartNumber]
		if err:=check(rp,mp);err!=nil{s.mu.Unlock();return nil,"",nil,err}
		prefix[i]=mp
	}
	parts:=make([]*multipartPart,len(requested))
	copy(parts,prefix[:])
	for i:=len(prefix);i<len(parts);i++ {parts[i]=up.parts[requested[i].PartNumber]}
	contentType,metadata:=up.contentType,up.metadata
	s.mu.Unlock()
	for i:=len(prefix);i<len(parts);i++{
		if err:=check(requested[i],parts[i]);err!=nil{return nil,"",nil,err}
	}
	for i,p:=range parts{
		if i<len(parts)-1 && p.size<minMultipartPartSize {
			return nil,"",nil,fmt.Errorf("%w: part %d (%d bytes) is smaller than the %d-byte minimum for a non-final part",errEntityTooSmall,p.partNumber,p.size,minMultipartPartSize)
		}
	}
	return parts,contentType,metadata,nil
}

'''
b.write_text(s.replace(place,helper+place,1))
