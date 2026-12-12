from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
for shape,field,fn in [('listPartsResult','Part','appendPartsHeader'),('listMultipartUploadsResult','Upload','appendUploadsHeader')]:
    prefix=f'func (r {shape}) appendXML(b []byte) []byte {{'
    a=s.index(prefix)
    b=s.index(f'\n\tfor _, ',a)
    assert ('range r.'+field) in s[b:s.index('\n',b+1)]
    s=s[:a]+s[a:b].replace('appendXML',fn)+'\n\treturn b\n}\n\n'+prefix+f'\n\tb = r.{fn}(b)'+s[b:]
if len(sys.argv)>2 and sys.argv[2]=='--clean':
    flag=False
else:
    flag=True
i=s.index('func (srv *Server) handleListParts(')
j=s.index('func (srv *Server) handleAbortMultipartUpload',i)
k=s.index('\tfor _, p := range page.parts {',i,j)
head='\twriteXMLBody(w, http.StatusOK, result.appendCapturedParts(page))\n'
if flag:
    s=s[:k]+'\tif ma2430Modern.Load() {\n'+head+'\t\treturn\n\t}\n'+s[k:]
else:
    s=s[:k]+head+'}\n\n'+s[j:]
i=s.index('func (srv *Server) handleListMultipartUploads(')
j=s.index('// handleCompleteMultipartUpload',i)
k=s.index('\tfor _, up := range page.uploads {',i,j)
head='\twriteXMLBody(w, http.StatusOK, result.appendCapturedUploads(page))\n'
if flag:
    s=s[:k]+'\tif ma2430Modern.Load() {\n'+head+'\t\treturn\n\t}\n'+s[k:]
else:
    s=s[:k]+head+'}\n\n'+s[j:]
i=s.index('func (r listPartsResult) appendPartsHeader(')
helper='''func (r listPartsResult) appendCapturedParts(page listPartsPage) []byte {
	// One ordinary row is under 184 bytes; escaped tags can grow normally.
	b := r.appendPartsHeader(make([]byte, 0, 512+len(page.parts)*184))
	for _, p := range page.parts {
		b = append(b, "<Part>"...)
		b = xmlAppendInt(b, "PartNumber", int64(p.partNumber))
		b = append(b, "<LastModified>"...)
		b = appendISO8601(b, p.uploadedAt)
		b = append(b, "</LastModified>"...)
		b = xmlAppendETag(b, p.etag)
		b = xmlAppendInt(b, "Size", p.size)
		b = append(b, "</Part>"...)
	}
	return append(b, "</ListPartsResult>"...)
}

func (r listMultipartUploadsResult) appendCapturedUploads(page listMultipartUploadsPage) []byte {
	// A byte-length hint is cheap; the existing escaping code remains the
	// authority for plain and escaped variable-width fields and grows as needed.
	size := 512
	for _, u := range page.uploads { size += 96+len(u.key)+len(u.uploadID) }
	for _, prefix := range page.commonPrefixes { size += 45+len(prefix) }
	b := r.appendUploadsHeader(make([]byte, 0, size))
	for _, u := range page.uploads {
		b = append(b, "<Upload>"...)
		b = xmlAppendElem(b, "Key", u.key)
		b = xmlAppendElem(b, "UploadId", u.uploadID)
		b = append(b, "<Initiated>"...)
		b = appendISO8601(b, u.createdAt)
		b = append(b, "</Initiated></Upload>"...)
	}
	for _, prefix := range page.commonPrefixes {
		b = append(b, "<CommonPrefixes>"...)
		b = xmlAppendElem(b, "Prefix", prefix)
		b = append(b, "</CommonPrefixes>"...)
	}
	return append(b, "</ListMultipartUploadsResult>"...)
}

'''
if flag: helper='var ma2430Modern atomic.Bool\n\n'+helper
p.write_text(s[:i]+helper+s[i:])
