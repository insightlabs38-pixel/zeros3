#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in ('test','projection','render','reuse','handles','all','selected')
test=mode=='test'
proj=test or mode in ('projection','all','selected')
handle=test or mode in ('handles','all','selected')
reuse=test or mode in ('reuse','all')
render=test or mode in ('render','all','selected')
def replacement(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
if proj:
 replacement('func decodeBinaryManifest(data []byte) (manifestV1, error) {','''func decodeBinaryManifest(data []byte) (manifestV1, error) {
	return decodeBinaryManifestFields162(data, true)
}

// LIST needs the timestamp, but it must still validate the entire binary record.
func decodeBinaryManifestFields162(data []byte, materializeChunks bool) (manifestV1, error) {''')
 replacement('if flags&1 == 0 {\n\t\tm.Chunks = make([]chunkRef, n)','if materializeChunks && flags&1 == 0 {\n\t\tm.Chunks = make([]chunkRef, n)')
 replacement('for i := range m.Chunks {\n\t\trow := rows[i*manifestBinChunk:]','for i := 0; i < n; i++ {\n\t\trow := rows[i*manifestBinChunk:]')
 replacement('m.Chunks[i] = chunkRef{SHA256: hex.EncodeToString(row[:32]), Length: length}','if materializeChunks {m.Chunks[i] = chunkRef{SHA256: hex.EncodeToString(row[:32]), Length: length}}')
if proj or handle:
 flags=('mode162.Load()&1!=0' if test else ('true' if proj else 'false'))
 parser='''
	if project && bytes.HasPrefix(data, []byte(manifestBinMagic)) {
		man, err = decodeBinaryManifestFields162(data, false)
	} else { err = unmarshalManifest(data,&man) }''' if proj else '\n\terr=unmarshalManifest(data,&man)'
 sig='obj *objectEntry, h *packHandles'
 prior='''	man, err := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
	return man.CreatedAt, err
}'''
 next='''	return s.manifestCreatedAtMiss162(obj,nil)
}
func (s *Store) manifestCreatedAtMiss162('''+sig+''') (time.Time, error) {
	data,err:=s.loadManifestBytesH(obj.manifestUUID,obj.manifestSHA256,h)
	if err!=nil{return time.Time{},fmt.Errorf("%w: %v",errManifestUnavailable,err)}
	var man manifestV1'''+(('\n\tproject:='+flags+parser) if proj else parser)+'''
	if err!=nil{return time.Time{},fmt.Errorf("%w: manifest %s is corrupt: %v",errManifestUnavailable,obj.manifestUUID,err)}
	if sha256.Sum256(data)!=obj.manifestSHA256{return time.Time{},fmt.Errorf("%w: manifest %s hash mismatch",errManifestUnavailable,obj.manifestUUID)}
	return man.CreatedAt,nil
}'''
 if handle:
  replacement(prior,next+'''
func(s *Store) manifestCreatedAtHandle162(obj *objectEntry,h *packHandles)(time.Time,error){
 if sm:=s.mcache.peek(obj.manifestSHA256,obj.manifestUUID);sm!=nil{return sm.man.CreatedAt,nil}
 return s.manifestCreatedAtMiss162(obj,h)
}''')
 else:
  replacement(prior,next)
 if handle:
  replacement('for _, obj := range page.contents {\n\t\tcreatedAt, merr := srv.store.manifestCreatedAt(obj.entry)','''var h162 packHandles
	defer h162.close()
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAtHandle162(obj.entry,&h162)''' if not test else '''var h162 packHandles
	defer h162.close()
	for _, obj := range page.contents {
		var h *packHandles
		if mode162.Load()&8!=0{h=&h162}
		createdAt, merr := srv.store.manifestCreatedAtHandle162(obj.entry,h)''')
if render:
 a='if page.truncated {\n\t\tresult.NextContinuationToken = encodeContinuationToken(page.lastConsumedKey)\n\t}'
 b='if len(page.contents)>0 {result.Contents=make([]xmlContent,0,len(page.contents))}\nif len(page.commonPrefixes)>0 {result.CommonPrefixes=make([]xmlCommonPrefix,0,len(page.commonPrefixes))}'
 replacement(a,a+'\n'+('if mode162.Load()&2!=0{'+b+'}' if test else b))
if reuse:
 i=s.index('func (s *Store) ListObjectsV2(')
 j=s.index('\n// =============================================================================',i)
 f=s[i:j]
 v='useReuse162:=mode162.Load()&4!=0' if test else 'const useReuse162=true'
 f=f.replace('var lastGroup, last []byte','var lastGroup, last []byte\n\tvar lastOwned, lastGroupOwned string\n\t'+v)
 f=f.replace('if haveGroup && bytes.Equal(cp, lastGroup) {','if haveGroup && ((useReuse162 && string(cp)==lastGroupOwned)||(!useReuse162 && bytes.Equal(cp,lastGroup))) {')
 f=f.replace('page.commonPrefixes = append(page.commonPrefixes, string(cp))\n\t\t\t\tlastGroup = append(lastGroup[:0], cp...)','cpOwned:=string(cp)\n\t\t\t\tpage.commonPrefixes = append(page.commonPrefixes,cpOwned)\n\t\t\t\tif useReuse162{lastGroupOwned=cpOwned}else{lastGroup=append(lastGroup[:0],cp...)}')
 f=f.replace('last = append(last[:0], cp...)','if useReuse162{lastOwned=cpOwned}else{last=append(last[:0],cp...)}')
 f=f.replace('last = append(last[:0], key...)','if useReuse162{lastOwned=k}else{last=append(last[:0],key...)}')
 f=f.replace('page.lastConsumedKey = string(last)','if useReuse162{page.lastConsumedKey=lastOwned}else{page.lastConsumedKey=string(last)}')
 s=s[:i]+f+s[j:]
if mode=='selected':
 replacement('var h162 packHandles\n\tdefer h162.close()\n\tfor _, obj := range page.contents {\n\t\tcreatedAt, merr := srv.store.manifestCreatedAtHandle162(obj.entry,&h162)','var handle packHandles\n\tvar h *packHandles\n\tif len(page.contents) >= 16 {\n\t\th = &handle\n\t\tdefer handle.close()\n\t}\n\tfor _, obj := range page.contents {\n\t\tcreatedAt, merr := srv.store.manifestCreatedAtHandle162(obj.entry, h)')
if mode=='selected':
 a=s.index('func (s *Store) manifestCreatedAt(')
 b=s.index('// HeadObject resolves',a)
 mid=s.index('\n\tdata,err:=s.loadManifestBytesH',a)
 end=s.index('\nfunc(s *Store) manifestCreatedAtHandle162',mid)
 head="""func (s *Store) manifestCreatedAt(obj *objectEntry, h *packHandles) (time.Time, error) {
	if sm := s.mcache.peek(obj.manifestSHA256, obj.manifestUUID); sm != nil {
		return sm.man.CreatedAt, nil
	}"""
 body=s[mid:end].replace('project:=true\n\tif project && ', 'if ')
 s=s[:a]+head+body+'\n\n'+s[b:]
 s=s.replace('srv.store.manifestCreatedAtHandle162(obj.entry, h)','srv.store.manifestCreatedAt(obj.entry,h)')
if test:
 replacement('func (srv *Server) handleListObjectsV2(', 'var mode162 atomic.Uint32\n\nfunc (srv *Server) handleListObjectsV2(')
sys.stdout.write(s)
