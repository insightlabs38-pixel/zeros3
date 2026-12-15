from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3600/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('var ma3600Mode atomic.Uint32')
j=s.index('func (srv *Server) handleListParts(',i)
s=s[:i]+'''func multipartPageCapacity(units int) int {
	if units >= 32 {
		return min(256<<10, max(512, units*128))
	}
	return 512
}

'''+s[j:]
for name,closeTag in (('handleListParts','ListPartsResult'),('handleListMultipartUploads','ListMultipartUploadsResult')):
    i=s.index(f'func (srv *Server) {name}(')
    j=s.index('\nfunc ',i+6)
    v=s[i:j]
    start=v.index('\tif mode:=ma3600Mode.Load();mode!=0 {')
    body=v.index('\n',start)+1
    last='\t\twriteXMLBody(w,http.StatusOK,append(b,"</'+closeTag+'>" ...))'
    endLine=v.index('\t\twriteXMLBody(w,http.StatusOK,append(b,"</'+closeTag+'>"',body)
    end=v.index('\n',endLine)
    x=v[body:end].replace('ma3600Capacity(mode,','multipartPageCapacity(')
    x='\n'.join(line[1:] if line.startswith('\t') else line for line in x.split('\n'))
    v=v[:start]+x+'\n}\n'
    s=s[:i]+v+s[j:]
assert 'ma3600Mode' not in s and 'ma3600Capacity' not in s
b.write_text(s)
