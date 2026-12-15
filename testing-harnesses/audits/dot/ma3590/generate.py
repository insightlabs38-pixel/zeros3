from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) completeMultipartUpload(')
j=s.index('// Without independently established SHA and CDC evidence',i)
v=s[i:j]
k=v.index('\ts.mu.Lock()')
old=v[k:]
assert old.count('up.parts[rp.PartNumber]')==1
assert old.count('s.mu.Unlock()')==5
call='''	parts, contentType, metadata, err := s.ma3590CompletionSnapshot(bucket, key, uploadID, requested)
	if err != nil {return nil, manifestV1{}, err}

	'''
s=s[:i]+v[:k]+call+s[j:]
impl='''var ma3590Detach atomic.Bool
var ma3590Minimum atomic.Uint32
var ma3590LockNS atomic.Int64

func (s *Store) ma3590CompletionSnapshot(bucket,key,uploadID string,requested []completedPart)(parts []*multipartPart,contentType string,metadata map[string]string,err error) {
	s.mu.Lock()
	start:=time.Now()
	locked:=true
	release:=func(){
		if locked {
			ma3590LockNS.Add(time.Since(start).Nanoseconds())
			locked=false
			s.mu.Unlock()
		}
	}
	defer release()
	up, err := s.lookupUploadLocked(bucket, key, uploadID)
	if err != nil {return nil,"",nil,err}
	contentType,metadata=up.contentType,up.metadata
	parts=make([]*multipartPart,len(requested))
	threshold:=int(ma3590Minimum.Load())
	if threshold==0 {threshold=512}
	detached:=ma3590Detach.Load() && len(parts)>=threshold
	if detached {
		for i,rp:=range requested {parts[i]=up.parts[rp.PartNumber]}
		release()
	}
	for i,rp:=range requested {
		mp:=parts[i]
		if !detached {mp=up.parts[rp.PartNumber]}
		if mp==nil {return nil,"",nil,fmt.Errorf("%w: part %d was never uploaded", errInvalidPart, rp.PartNumber)}
		wantETag:=strings.Trim(rp.ETag,`"`)
		if wantETag=="" || !strings.EqualFold(wantETag,mp.etag) {
			return nil,"",nil,fmt.Errorf("%w: part %d etag does not match the uploaded part",errInvalidPart,rp.PartNumber)
		}
		parts[i]=mp
	}
	for i,p:=range parts{
		if i < len(parts)-1 && p.size < minMultipartPartSize {
			return nil,"",nil,fmt.Errorf("%w: part %d (%d bytes) is smaller than the %d-byte minimum for a non-final part",errEntityTooSmall,p.partNumber,p.size,minMultipartPartSize)
		}
	}
	return
}

'''
p='// CompleteMultipartUpload validates'
assert s.count(p)==1
b.write_text(s.replace(p,impl+p,1))
