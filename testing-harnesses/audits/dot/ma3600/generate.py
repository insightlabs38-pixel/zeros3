from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'ma3558/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
for typ,rx in [('listPartsResult','for _, p := range r.Part'),('listMultipartUploadsResult','for _, u := range r.Upload')]:
    old=f'func (r {typ}) appendXML(b []byte) []byte {{'
    i=s.index(old);j=s.index(rx,i);oldhead=s[i:j];assert oldhead.endswith('\t')
    newhead=oldhead.replace('appendXML(', 'appendXMLHeader(',1).rstrip()+'\n\treturn b\n}\n\n'+old+'\n\tb=r.appendXMLHeader(b)\n\t'
    s=s[:i]+newhead+s[j:]
for method,body in [
    ('handleListParts','''if mode:=ma3600Mode.Load();mode!=0 {
		b:=result.appendXMLHeader(make([]byte,0,ma3600Capacity(mode,len(page.parts))))
		for _,p:=range page.parts {
			b=append(b,"<Part>"...)
			b=xmlAppendInt(b,"PartNumber",int64(p.partNumber))
			b=append(b,"<LastModified>"...)
			b=appendISO8601(b,p.uploadedAt)
			b=append(b,"</LastModified><ETag>&#34;"...)
			b=xmlAppendText(b,p.etag)
			b=append(b,"&#34;</ETag>"...)
			b=xmlAppendInt(b,"Size",p.size)
			b=append(b,"</Part>"...)
		}
		writeXMLBody(w,http.StatusOK,append(b,"</ListPartsResult>"...))
		return
	}
	'''),
    ('handleListMultipartUploads','''if mode:=ma3600Mode.Load();mode!=0 {
		b:=result.appendXMLHeader(make([]byte,0,ma3600Capacity(mode,len(page.uploads)+len(page.commonPrefixes))))
		for _,up:=range page.uploads {
			b=append(b,"<Upload>"...)
			b=xmlAppendElem(b,"Key",up.key)
			b=xmlAppendElem(b,"UploadId",up.uploadID)
			b=append(b,"<Initiated>"...)
			b=appendISO8601(b,up.createdAt)
			b=append(b,"</Initiated></Upload>"...)
		}
		for _,cp:=range page.commonPrefixes {
			b=append(b,"<CommonPrefixes>"...)
			b=xmlAppendElem(b,"Prefix",cp)
			b=append(b,"</CommonPrefixes>"...)
		}
		writeXMLBody(w,http.StatusOK,append(b,"</ListMultipartUploadsResult>"...))
		return
	}
	''')]:
    i=s.index(f'func (srv *Server) {method}(');j=s.index('\nfunc ',i+6);v=s[i:j]
    p='for _, p := range page.parts' if method=='handleListParts' else 'for _, up := range page.uploads'
    assert v.count(p)==1
    s=s[:i]+v.replace(p,body+p,1)+s[j:]
where='func (srv *Server) handleListParts('
s=s.replace(where,'''var ma3600Mode atomic.Uint32

func ma3600Capacity(mode uint32,units int)int {
	if mode==2 && units>=32 {return min(256<<10,max(512,units*128))}
	return 512
}

'''+where,1)
b.write_text(s)
